package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"path/filepath"
	"time"

	"github.com/Marcus1337X/ChromiumAlpha/internal/element"
	"github.com/Marcus1337X/ChromiumAlpha/internal/element/keyboard"
	"github.com/Marcus1337X/ChromiumAlpha/internal/steps"
	"github.com/Marcus1337X/ChromiumAlpha/internal/timeout"
	"github.com/chromedp/chromedp"
)

func (a *App) connect(headless bool) (context.Context, error) {
	return a.manager.Ensure(a.exe, filepath.Join(a.dir, "profile"), headless)
}

func (a *App) execute(t *task) error {
	err := a.sequence(t, t.nodes)
	if err == errEnd {
		return nil
	}
	return err
}

func (a *App) sequence(t *task, nodes []steps.Node) error {
	for i := 0; i < len(nodes); i++ {
		node := nodes[i]
		t.current = node.ID
		if err := a.checkpoint(t); err != nil {
			return err
		}
		if err := t.consume(); err != nil {
			return err
		}
		a.report(t, "running", "执行 "+node.DisplayName())
		var err error
		inputs := steps.Inputs{Variables: t.variables, Script: a.scriptResolver(t)}
		switch node.Name {
		case steps.Break:
			return errBreak
		case steps.Continue:
			return errContinue
		case steps.IfElement, steps.IfText, steps.IfURL, steps.IfTitle, steps.IfVariable:
			err = a.branch(t, node, inputs)
		case steps.Repeat, steps.While, steps.Each:
			err = a.loop(t, node, inputs)

		default:
			err = a.operation(t, node, inputs)
		}
		if target, ok := err.(joinStep); ok {
			for i+1 < len(nodes) && nodes[i+1].ID != int(target) {
				i++
			}
			if i+1 == len(nodes) {
				return target
			}
			a.report(t, "running", "汇入「"+nodes[i+1].DisplayName()+"」")
			continue
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (a *App) perform(t *task, node steps.Node, inputs steps.Inputs) error {
	var err error
	switch node.Name {
	case steps.Open:
		node.URL, err = inputs.Expand(node.URL)
	case steps.TypeText:
		node.Text, err = inputs.Expand(node.Text)
		if err == nil && node.Text == "" {
			err = fmt.Errorf("输入内容为空")
		}
	}
	if err != nil {
		return fmt.Errorf("%s：%w", node.DisplayName(), err)
	}
	switch node.Name {
	case steps.AppendVariable, steps.ReplaceVariable, steps.ClearVariable, steps.DeleteVariable:
		err = inputs.Apply(node)
	case steps.ReadText, steps.ReadURL, steps.ReadTitle:
		var value string
		value, err = steps.Read(t.ctx, a.manager.Active(), node)
		if err == nil {
			t.variables[node.Variable] = &value
		}
	case steps.Launch:
		_, err = a.connect(t.headless)
	case steps.Pause:
		err = a.pause(t)
	case steps.Stop:
		if err = a.manager.Close(); err == nil {
			return errEnd
		}
	case steps.Reset:
		err = a.manager.Reset(filepath.Join(a.dir, "profile"))
	case steps.Open, steps.Reload, steps.Back, steps.Forward:
		err = steps.Navigate(t.ctx, a.manager.Active(), node)
	case steps.Delay:
		var delay time.Duration
		delay, err = node.Duration()
		if err == nil {
			err = a.delay(t, delay)
		}
	case steps.Loaded:
		err = steps.WaitLoaded(t.ctx, a.manager.Active())
	case steps.Click, steps.DoubleClick, steps.RightClick, steps.Hover, steps.Scroll, steps.Drag:
		err = steps.Mouse(t.ctx, a.manager.Active(), node)
	case steps.TypeText, steps.ClearText, steps.SingleKey, steps.KeyCombo:
		t.progress = ""
		unit := "字素簇"
		if node.Name == steps.SingleKey || node.Name == steps.KeyCombo {
			unit = "按键"
		}
		if node.Name == steps.ClearText {
			unit = "清空操作"
		}
		last := time.Now()
		err = steps.Keyboard(t.ctx, a.manager.Active(), node, keyboard.Request{
			Commands: t.commands,
			Pause: func() error {
				if t.progress != "" {
					a.report(t, "running", t.progress)
				}
				if err := a.pause(t); err != nil {
					return err
				}
				a.report(t, "running", "继续前核验输入目标")
				return nil
			},
			Progress: func(done, total int) {
				t.progress = fmt.Sprintf("%s %d/%d", unit, done, total)
				if time.Since(last) >= 2*time.Second && done < total {
					a.report(t, "running", t.progress)
					last = time.Now()
				}
			},
		})
		if err == nil && t.progress != "" {
			a.report(t, "running", t.progress)
			t.progress = ""
		}
	case steps.Appear, steps.Gone:
		var note string
		note, err = element.Wait(t.ctx, a.manager.Active(), node.Element, steps.Intents[node.Name])
		if note != "" {
			a.report(t, "running", note)
		}
	}
	if err == context.DeadlineExceeded {
		return fmt.Errorf("%s：操作超时（%d 秒）", node.DisplayName(), timeout.Default/time.Second)
	}
	if err != nil {
		return fmt.Errorf("%s：%w", node.DisplayName(), err)
	}

	if page := a.manager.Active(); page != nil && t.headless && t.ctx.Err() == nil {
		a.capture(t, page)
	}
	return nil
}

// Draw a random duration once. Paused time never consumes the remaining delay.
func (a *App) delay(t *task, remaining time.Duration) error {
	for remaining > 0 {
		start := time.Now()
		timer := time.NewTimer(remaining)
		select {
		case <-timer.C:
			return nil
		case <-t.ctx.Done():
			timer.Stop()
			return t.ctx.Err()
		case cmd := <-t.commands:
			timer.Stop()
			remaining -= time.Since(start)
			if cmd == "pause" {
				if err := a.pause(t); err != nil {
					return err
				}
				a.report(t, "running", "继续等待")
			}
		}
	}
	return nil
}

func (a *App) pause(t *task) error {
	start := time.Now()
	defer func() { t.paused += time.Since(start) }()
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
