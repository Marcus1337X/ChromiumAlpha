package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Marcus1337X/ChromiumAlpha/internal/browser"
	"github.com/Marcus1337X/ChromiumAlpha/internal/element/keyboard"
	"github.com/Marcus1337X/ChromiumAlpha/internal/steps"
)

type App struct {
	emit         func(string, any)
	showClient   func(bool)
	clientHandle func() uintptr
	exe          string
	dir          string
	manager      browser.Manager
	pickBrowser  browser.Manager
	mu           sync.Mutex
	job          *task
	testing      context.CancelFunc
	testedCode   string
	picker       *elementTask
	resetting    bool
	latest       atomic.Pointer[status]
}

type task struct {
	ctx       context.Context
	cancel    context.CancelFunc
	done      chan struct{}
	commands  chan string
	flow      string
	headless  bool
	nodes     []steps.Node
	current   int
	path      []blockStatus
	executed  int
	paused    time.Duration
	logs      []string
	progress  string
	variables steps.Variables
	scripts   map[string]string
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
	if a.resetting {
		return errors.New("正在重置软件状态")
	}
	if !json.Valid([]byte(data)) {
		return errors.New("流程格式错误")
	}
	return a.save("flows.json", []byte(data))
}

// ResetState is invoked only after confirmation in the testing toolbar.
func (a *App) ResetState() error {
	a.mu.Lock()
	if a.resetting {
		a.mu.Unlock()
		return errors.New("正在重置软件状态")
	}
	a.resetting = true
	a.testedCode = ""
	if a.testing != nil {
		a.testing()
	}
	a.stopPicker()
	t := a.job
	a.mu.Unlock()
	if t != nil {
		t.cancel()
		<-t.done
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	defer func() { a.resetting = false }()
	if err := a.manager.Reset(filepath.Join(a.dir, "profile")); err != nil {
		return err
	}
	if err := os.Remove(filepath.Join(a.dir, "run.json")); err != nil && !os.IsNotExist(err) {
		return err
	}
	a.latest.Store(nil)
	return a.save("flows.json", []byte("[]"))
}

func (a *App) Start(flow, data string, headless bool, presets []steps.Preset) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.testing != nil {
		return errors.New("请先停止脚本测试")
	}
	if a.picker != nil {
		return errors.New("请先结束拾取或测试定位")
	}
	if a.resetting {
		return errors.New("正在重置软件状态")
	}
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
	variables, err := steps.NewVariables(presets, nodes)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(context.Background())
	t := &task{ctx: ctx, cancel: cancel, done: make(chan struct{}), commands: make(chan string, 1), flow: flow, headless: headless, nodes: nodes}
	t.variables = variables
	if steps.UsesScripts(nodes) {
		list, err := a.Scripts()
		if err != nil {
			cancel()
			return err
		}
		t.scripts = make(map[string]string, len(list))
		for _, s := range list {
			t.scripts[s.Name] = s.Code
		}
	}
	a.job = t
	go a.run(t)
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
	case "pause", "resume", "inspect":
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
	a.StopScript()
	a.mu.Lock()
	a.stopPicker()
	t := a.job
	a.mu.Unlock()
	if t != nil {
		t.cancel()
		<-t.done
	}
	a.manager.Close()
	a.pickBrowser.Close()
}

type status struct {
	Path      []blockStatus `json:",omitempty"`
	Flow      string
	State     string
	Headless  bool
	Node      int
	Logs      []string
	Variables steps.Variables `json:",omitempty"`
}

// Current restores the live task after Vite reloads the WebView.
func (a *App) Current() *status {
	return a.latest.Load()
}

func (a *App) report(t *task, state, message string) {
	if len(t.logs) >= 500 {
		t.logs = t.logs[1:]
	}
	t.logs = append(t.logs, time.Now().Format("15:04:05")+"  "+message)
	s := status{Flow: t.flow, State: state, Headless: t.headless, Logs: t.logs}
	if state != "completed" && state != "stopped" {
		s.Node = t.current
		s.Path = append([]blockStatus(nil), t.path...)
	}
	data, err := json.Marshal(s)
	if err == nil {
		err = a.save("run.json", data)
	}
	if err != nil {
		s.Logs = append(s.Logs, fmt.Sprintf("进度保存失败：%v", err))
	}
	// Attach a snapshot only after writing the log. Values never go to run.json.
	if state == "running" || state == "paused" || state == "disconnected" || state == "connecting" {
		s.Variables = maps.Clone(t.variables)
	}
	a.latest.Store(&s)
	a.emit("execution", s)
}

func (a *App) run(t *task) {
	defer close(t.done)
	defer t.cancel()
	err := a.execute(t)
	a.mu.Lock()
	defer a.mu.Unlock()
	switch {
	case errors.Is(err, keyboard.ErrCleanup):
		a.report(t, "failed", err.Error())
	case t.ctx.Err() != nil:
		msg := "已停止"
		if err != nil && !errors.Is(err, context.Canceled) {
			msg += "，" + err.Error()
		} else if t.progress != "" {
			msg += "，" + t.progress
		}
		a.report(t, "stopped", msg)
	case err != nil:
		a.report(t, "failed", "执行失败："+err.Error())
	default:
		a.report(t, "completed", "执行完成")
	}
	a.job = nil
}
