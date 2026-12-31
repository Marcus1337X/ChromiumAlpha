package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/url"
	"path/filepath"
	"time"

	"github.com/Marcus1337X/ChromiumAlpha/internal/browser"
	"github.com/Marcus1337X/ChromiumAlpha/internal/element"
	"github.com/Marcus1337X/ChromiumAlpha/internal/steps"
	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/cdproto/target"
	"github.com/chromedp/chromedp"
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

type PickerPage struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Host  string `json:"host"`
}

func (a *App) ResetPickerEnvironment() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.resetting || a.picker != nil || a.job != nil {
		return errors.New("请先结束当前任务")
	}
	return a.pickBrowser.ResetPicker(filepath.Join(a.dir, "picker-profile"))
}

// The picking profile is independent of the workflow's mode, reset and shutdown.
func (a *App) OpenPickerEnvironment() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.resetting || a.picker != nil || a.job != nil {
		return errors.New("请先结束当前任务")
	}
	root, err := a.pickBrowser.Ensure(a.exe, filepath.Join(a.dir, "picker-profile"), false)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(root, 5*time.Second)
	defer cancel()
	pages, err := chromedp.Targets(ctx)
	if err != nil {
		return err
	}
	for _, tab := range pages {
		if tab.Type == "page" && tab.Subtype == "" {
			_, err = chromedp.CallBrowser(ctx, target.ActivateTarget, target.ActivateTargetParams{TargetID: tab.TargetID})
			return err
		}
	}
	return errors.New("请重新打开拾取环境")
}

func pickerPages(root context.Context) ([]PickerPage, error) {
	if root == nil {
		return nil, errors.New("请先打开拾取环境")
	}
	ctx, cancel := context.WithTimeout(root, 4*time.Second)
	defer cancel()
	tabs, err := chromedp.Targets(ctx)
	if err != nil {
		return nil, err
	}
	var pages []PickerPage
	for _, tab := range tabs {
		if tab.Type != "page" || tab.Subtype != "" {
			continue
		}
		u, err := url.Parse(tab.URL)
		if err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != "" {
			pages = append(pages, PickerPage{string(tab.TargetID), tab.Title, u.Host})
		}
	}
	if len(pages) == 0 {
		return nil, errors.New("请在拾取环境中打开目标网页")
	}
	return pages, nil
}

func (a *App) PickerPages() ([]PickerPage, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return pickerPages(a.pickBrowser.Active())
}

func (a *App) ElementTask(token, data string, probe bool, pageID string) (string, error) {
	var node struct {
		steps.Node
		Endpoint bool `json:"endpoint"`
		Preview  bool `json:"preview"`
	}
	if err := json.Unmarshal([]byte(data), &node); err != nil {
		return "", errors.New("无法读取节点")
	}
	intent := steps.Intents[node.Name]
	if node.Name == steps.Drag && node.Endpoint {
		intent = "dragEnd"
	}
	if intent == "" || token == "" {
		return "", errors.New("此操作不支持拾取")
	}
	a.mu.Lock()
	if a.job != nil || a.resetting || a.picker != nil {
		a.mu.Unlock()
		return "", errors.New("请先结束当前任务")
	}
	root := a.pickBrowser.Active()
	pages, err := pickerPages(root)
	if err != nil {
		a.mu.Unlock()
		return "", err
	}
	var selected target.ID
	for _, item := range pages {
		if item.ID == pageID {
			selected = target.ID(pageID)
			break
		}
	}
	if selected == "" {
		a.mu.Unlock()
		return "", errors.New("目标标签页已关闭，请重新选择")
	}
	tab, detach := browser.AttachTab(root, selected)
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
		detach()
		close(p.done)
		a.mu.Lock()
		if a.picker == p {
			a.picker = nil
		}
		a.mu.Unlock()
	}()
	var result any
	if _, err = chromedp.Call(ctx, page.BringToFront, cdp.Empty{}); err != nil {
		return "", errors.New("无法切换到目标标签页，请重新选择")
	}
	slog.Debug("element task", "step", node.ID, "intent", intent, "probe", probe)
	if probe {
		report, failure := element.TestTarget(ctx, node.Element, intent, node.Preview)
		result, err = report, failure
		// Return the structured failure to the panel so it can offer manual re-picking.
		if (report.Code == "NOT_FOUND" || report.Code == "IDENTITY_CONFLICT") && len(report.Suggestions) > 0 {
			err = nil
		}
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
