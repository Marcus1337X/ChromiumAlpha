package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Marcus1337X/ChromiumAlpha/internal/browser"
	"github.com/Marcus1337X/ChromiumAlpha/internal/steps"
)

type App struct {
	emit    func(string, any)
	exe     string
	dir     string
	manager browser.Manager
	mu      sync.Mutex
	job     *task
	latest  atomic.Pointer[status]
}

type task struct {
	ctx      context.Context
	cancel   context.CancelFunc
	done     chan struct{}
	commands chan string
	flow     string
	headless bool
	pending  []steps.Node
	logs     []string
	lastURL  string
}

func (a *App) save(name string, data []byte) error {
	path := filepath.Join(a.dir, name)
	if err := os.WriteFile(path+".tmp", data, 0600); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}

func (a *App) Load() (string, error) {
	data, err := os.ReadFile(filepath.Join(a.dir, "flows.json"))
	if errors.Is(err, os.ErrNotExist) {
		return "[]", nil
	}
	return string(data), err
}

func (a *App) Save(data string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !json.Valid([]byte(data)) {
		return errors.New("流程格式错误")
	}
	return a.save("flows.json", []byte(data))
}

func (a *App) Start(flow, data string, headless bool, at int64) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.job != nil {
		return errors.New("已有流程正在运行或暂停")
	}
	var nodes []steps.Node
	if err := json.Unmarshal([]byte(data), &nodes); err != nil {
		return err
	}
	if len(nodes) == 0 {
		return errors.New("请先添加节点")
	}
	if err := steps.Validate(nodes); err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(context.Background())
	t := &task{ctx: ctx, cancel: cancel, done: make(chan struct{}), commands: make(chan string, 1), flow: flow, headless: headless, pending: nodes}
	a.job = t
	go a.run(t, time.UnixMilli(at))
	return nil
}

func (a *App) Control(flow, command string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	t := a.job
	if t == nil || t.flow != flow {
		return errors.New("当前流程未运行")
	}
	switch command {
	case "stop":
		t.cancel()
	case "pause", "resume", "retry", "skip", "inspect", "restore":
		select {
		case t.commands <- command:
		default:
			return errors.New("正在处理上一条指令")
		}
	default:
		return errors.New("无效的运行指令")
	}
	return nil
}

func (a *App) shutdown() {
	a.mu.Lock()
	t := a.job
	a.mu.Unlock()
	if t != nil {
		t.cancel()
		<-t.done
	}
	a.manager.Close()
}

type status struct {
	Flow     string
	State    string
	Headless bool
	Node     int
	CanSkip  bool
	LastURL  string
	Logs     []string
}

// Current restores the live task after Vite reloads the WebView.
func (a *App) Current() *status {
	return a.latest.Load()
}

func (a *App) report(t *task, state, message string) {
	t.logs = append(t.logs, time.Now().Format("15:04:05")+"  "+message)
	s := status{Flow: t.flow, State: state, Headless: t.headless, Logs: t.logs}
	if len(t.pending) > 0 {
		s.Node = t.pending[0].ID
		s.CanSkip = state == "uncertain" && t.pending[0].Name != "条件判断"
	}
	data, err := json.Marshal(s)
	if err == nil {
		err = a.save("run.json", data)
	}
	if err != nil {
		s.Logs = append(s.Logs, fmt.Sprintf("进度保存失败：%v", err))
	}
	if state == "paused" || state == "uncertain" {
		s.LastURL = t.lastURL
	}
	a.latest.Store(&s)
	a.emit("execution", s)
}

func (a *App) run(t *task, at time.Time) {
	defer close(t.done)
	defer t.cancel()
	err := a.execute(t, at)
	a.mu.Lock()
	defer a.mu.Unlock()
	switch {
	case t.ctx.Err() != nil:
		a.report(t, "stopped", "已终止")
	case err != nil:
		a.report(t, "failed", "执行失败："+err.Error())
	default:
		a.report(t, "completed", "执行完成")
	}
	a.job = nil
}
