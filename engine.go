package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"path/filepath"
	"time"

	"github.com/Marcus1337X/ChromiumAlpha/internal/element"
	"github.com/Marcus1337X/ChromiumAlpha/internal/steps"
	"github.com/chromedp/chromedp"
)

func (a *App) connect(headless bool) (context.Context, error) {
	return a.manager.Ensure(a.exe, filepath.Join(a.dir, "profile"), headless)
}

func (a *App) execute(t *task) error {
	for len(t.pending) > 0 {
		if err := t.ctx.Err(); err != nil {
			return err
		}
		select {
		case cmd := <-t.commands:
			if cmd == "pause" {
				if err := a.pause(t); err != nil {
					return err
				}
				continue
			}
		default:
		}
		node := t.pending[0]
		a.report(t, "running", "执行 "+node.DisplayName())
		var err error
		switch node.Name {
		case steps.Launch:
			_, err = a.connect(t.headless)
		case steps.Pause:
			err = a.pause(t)
		case steps.Stop:
			return a.manager.Close()
		case steps.Reset:
			err = a.manager.Reset(filepath.Join(a.dir, "profile"))
		case steps.Open, steps.Reload, steps.Back, steps.Forward:
			err = steps.Navigate(t.ctx, a.manager.Active(), node)
		case steps.Click, steps.Input, steps.Clear, steps.Appear, steps.Gone:
			var note string
			note, err = element.Execute(t.ctx, a.manager.Active(), node.Element, steps.Intents[node.Name], node.Text)
			if note != "" {
				a.report(t, "running", note)
			}
		}
		if err != nil {
			return fmt.Errorf("%s：%w", node.DisplayName(), err)
		}
		t.pending = t.pending[1:]
		if page := a.manager.Active(); page != nil && t.headless && t.ctx.Err() == nil {
			a.capture(t, page)
		}
	}
	return nil
}

func (a *App) pause(t *task) error {
	page := a.manager.Active()
	var lost <-chan struct{}
	if page != nil {
		lost = page.Done()
	}
	for {
		if page != nil && page.Err() != nil {
			lost = nil
			a.report(t, "disconnected", "浏览器连接中断，请通过有头接管核对页面")
		} else {
			a.report(t, "paused", "已暂停，点击继续运行")
		}
		select {
		case <-lost:
		case <-t.ctx.Done():
			return t.ctx.Err()
		case cmd := <-t.commands:
			switch cmd {
			case "inspect":
				a.report(t, "connecting", "正在连接有头浏览器")
				next, err := a.connect(false)
				if err != nil {
					return err
				}
				page, lost = next, next.Done()
				t.headless = false
			case "resume":
				if page == nil || page.Err() == nil {
					return nil
				}
			}
		}
	}
}

func (a *App) capture(t *task, page context.Context) {
	ctx, cancel := context.WithTimeout(page, 3*time.Second)
	defer cancel()
	stop := context.AfterFunc(t.ctx, cancel)
	defer stop()
	png, err := chromedp.Run(ctx, chromedp.CaptureScreenshot())
	if err != nil {
		a.report(t, "running", "截图失败："+err.Error())
		return
	}
	a.emit("snapshot", base64.StdEncoding.EncodeToString(png))
}
