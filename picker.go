package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/Marcus1337X/ChromiumAlpha/internal/element"
	"github.com/Marcus1337X/ChromiumAlpha/internal/steps"
)

type elementTask struct {
	token  string
	cancel context.CancelFunc
	done   chan struct{}
}

// Caller holds mu. Wait for Overlay cleanup before resetting or closing Chrome.
func (a *App) stopPicker() {
	if p := a.picker; p != nil {
		p.cancel()
		<-p.done
		a.picker = nil
	}
}

func (a *App) CancelElement(token string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.picker != nil && a.picker.token == token {
		a.picker.cancel()
	}
}

func (a *App) ElementTask(token, data string, probe bool) (string, error) {
	var node steps.Node
	if err := json.Unmarshal([]byte(data), &node); err != nil {
		return "", errors.New("无法读取节点")
	}
	intent := steps.Intents[node.Name]
	if intent == "" || token == "" {
		return "", errors.New("此操作不支持拾取")
	}
	a.mu.Lock()
	if a.job != nil || a.resetting || a.picker != nil {
		a.mu.Unlock()
		return "", errors.New("请先结束当前任务")
	}
	tab := a.manager.Active()
	if tab == nil || a.manager.Headless() {
		a.mu.Unlock()
		return "", errors.New("请先启动有头环境并打开目标网页")
	}
	duration := 90 * time.Second
	if probe {
		duration = 5 * time.Second
	}
	ctx, cancel := context.WithTimeout(tab, duration)
	p := &elementTask{token, cancel, make(chan struct{})}
	a.picker = p
	a.mu.Unlock()
	defer func() {
		cancel()
		close(p.done)
		a.mu.Lock()
		if a.picker == p {
			a.picker = nil
		}
		a.mu.Unlock()
	}()
	var result any
	var err error
	slog.Debug("element task", "step", node.ID, "intent", intent, "probe", probe)
	if probe {
		result, err = element.Probe(ctx, node.Element, intent)
	} else {
		phase := func(name string) func() {
			return func() { a.emit("element-phase", map[string]string{"token": token, "phase": name}) }
		}
		result, err = element.Pick(ctx, intent, phase("picking"), phase("analyzing"))
	}
	if tab.Err() != nil {
		return "", errors.New("浏览器连接已断开")
	}
	if ctx.Err() == context.DeadlineExceeded {
		return "", errors.New("等待超时，请重试")
	}
	if ctx.Err() != nil {
		return "", errors.New("已取消拾取，原目标已保留")
	}
	if err != nil {
		return "", err
	}
	raw, err := json.Marshal(result)
	return string(raw), err
}
