package main

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/Marcus1337X/ChromiumAlpha/internal/steps"
	"github.com/chromedp/chromedp"
)

func (a *App) connect(headless bool) (context.Context, error) {
	return a.manager.Ensure(a.exe, filepath.Join(a.dir, "profile"), headless)
}

func (a *App) execute(t *task, at time.Time) error {
	if delay := time.Until(at); delay > 0 {
		a.report(t, "scheduled", "计划执行 "+at.Local().Format("01-02 15:04:05"))
		select {
		case <-t.ctx.Done():
			return t.ctx.Err()
		case <-time.After(delay):
		}
	}
	a.report(t, "running", "正在连接 Chrome")
	page, err := a.connect(t.headless)
	if err != nil {
		return err
	}
	for len(t.pending) > 0 {
		if err = t.ctx.Err(); err != nil {
			return err
		}
		select {
		case cmd := <-t.commands:
			if cmd == "pause" {
				if err = a.pause(t, &page, false); err != nil {
					return err
				}
				continue
			}
		default:
		}
		if page.Err() != nil {
			if err = a.pause(t, &page, false); err != nil {
				return err
			}
			continue
		}
		node := t.pending[0]
		a.report(t, "running", "执行 "+node.Name)
		if node.Name == "结束流程" {
			t.pending = nil
			return nil
		}
		if node.Name == "定时等待" {
			start := time.Now()
			timer := time.NewTimer(time.Duration(node.Seconds * float64(time.Second)))
			select {
			case <-timer.C:
				t.pending = t.pending[1:]
				continue
			case <-t.ctx.Done():
				timer.Stop()
				return t.ctx.Err()
			case <-page.Done():
			case <-t.commands:
			}
			timer.Stop()
			t.pending[0].Seconds = max(0, node.Seconds-time.Since(start).Seconds())
			if err = a.pause(t, &page, false); err != nil {
				return err
			}
			continue
		}
		ctx, cancel := context.WithTimeout(page, 30*time.Second)
		stop := context.AfterFunc(t.ctx, cancel)
		matched, err := steps.Execute(ctx, node)
		if err == nil && (node.Name == "打开网页" || node.Name == "点击元素") {
			if url, e := chromedp.Run(ctx, chromedp.Location()); e == nil && (strings.HasPrefix(url, "https://") || strings.HasPrefix(url, "http://")) {
				t.lastURL = url
			}
		}
		stop()
		cancel()
		if t.ctx.Err() != nil {
			return t.ctx.Err()
		}
		if err != nil {
			if page.Err() != nil || errors.Is(err, context.Canceled) {
				if err = a.pause(t, &page, true); err != nil {
					return err
				}
				continue
			}
			return fmt.Errorf("%s：%w", node.Name, err)
		}
		t.pending = t.pending[1:]
		if node.Name == "条件判断" {
			i := 1
			if matched {
				i = 0
			}
			t.pending = append(node.Branches[i].Nodes, t.pending...)
			a.report(t, "running", []string{"条件成立", "进入否则分支"}[i])
		}
		if t.headless && t.ctx.Err() == nil {
			a.capture(t, page)
		}
	}
	return nil
}

// Never replay an interrupted click or text entry without a user decision.
func (a *App) pause(t *task, page *context.Context, uncertain bool) error {
	for {
		state, msg := "paused", "已暂停，请核对页面后继续"
		if uncertain {
			state = "uncertain"
			msg = "上一步结果未知，请核对页面后重试或跳过"
		}
		lost := (*page).Done()
		if (*page).Err() != nil {
			lost = nil
			state, msg = "disconnected", "浏览器连接中断，请通过有头接管核对页面"
		}
		a.report(t, state, msg)
		select {
		case <-lost:
			continue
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
				*page = next
				t.headless = false
			case "restore":
				if t.lastURL == "" || t.headless || (*page).Err() != nil {
					continue
				}
				a.report(t, "connecting", "正在重新打开页面")
				ctx, cancel := context.WithTimeout(*page, 30*time.Second)
				stop := context.AfterFunc(t.ctx, cancel)
				_, err := chromedp.Run(ctx, chromedp.Navigate(t.lastURL))
				stop()
				cancel()
				if err != nil {
					a.report(t, "connecting", "重新打开失败："+err.Error())
				}
			case "skip", "retry", "resume":
				if (*page).Err() != nil {
					continue
				}
				if uncertain && cmd == "resume" {
					continue
				}
				if cmd == "skip" {
					if !uncertain || t.pending[0].Name == "条件判断" {
						continue
					}
					t.pending = t.pending[1:]
				}
				return nil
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
