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
	"github.com/Marcus1337X/ChromiumAlpha/internal/timeout"
	protocol "github.com/chromedp/cdproto/browser"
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

func (a *App) PickerOpen() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.pickBrowser.Active() != nil
}

// An explicit desired state prevents a stale toggle from reopening a manually closed browser.
func (a *App) SetPickerOpen(open bool) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.resetting || a.picker != nil || a.job != nil {
		return errors.New("请先结束当前任务")
	}
	if !open {
		return a.pickBrowser.Close()
	}
	if a.pickBrowser.Active() != nil {
		return nil
	}
	root, err := a.pickBrowser.EnsurePicker(a.exe, filepath.Join(a.dir, "picker-profile"))
	if err != nil {
		return err
	}
	if emit := a.emit; emit != nil {
		chrome := chromedp.FromContext(root).Browser
		go func() {
			select {
			case <-chrome.LostConnection:
			case <-root.Done():
			}
			emit("picker-state", false)
		}()
	}
	return nil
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

func (a *App) ElementTask(token, data string, probe bool, pageID string) (reply string, err error) {
	var node struct {
		steps.Node
		Endpoint bool `json:"endpoint"`
	}
	if err := json.Unmarshal([]byte(data), &node); err != nil {
		return "", errors.New("无法读取节点")
	}
	intent := steps.Intents[node.Name]
	if node.Name == steps.IfElement || node.Name == steps.IfText || node.Name == steps.While {
		intent = "read"
	}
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
		duration = timeout.Default
	}
	ctx, cancel := context.WithTimeout(tab, duration)
	p := &elementTask{token, cancel, make(chan struct{})}
	a.picker = p
	a.mu.Unlock()
	var result any
	var chrome uintptr
	var stop func()
	var restore func() error
	defer func() {
		cancel()
		detach()
		if restore != nil {
			err = errors.Join(err, restore())
		}
		if stop != nil {
			stop()
		}
		close(p.done)
		a.mu.Lock()
		if a.picker == p {
			a.picker = nil
		}
		a.mu.Unlock()
	}()
	if a.showClient != nil {
		if !probe && a.clientHandle != nil {
			state, e := captureClient(a.clientHandle())
			if e != nil {
				return "", e
			}
			restore = func() error { return state.restore(a.showClient, chrome) }
		} else {
			restore = func() error { a.showClient(true); return nil }
		}
		a.showClient(false)
	}
	info, err := chromedp.CallBrowser(ctx, protocol.GetWindowForTarget, protocol.GetWindowForTargetParams{TargetID: selected})
	if err != nil {
		return "", errors.New("无法获取拾取窗口")
	}
	if info.Bounds.WindowState == "minimized" {
		if _, err = chromedp.CallBrowser(ctx, protocol.SetWindowBounds, protocol.SetWindowBoundsParams{WindowID: info.WindowID, Bounds: &protocol.Bounds{WindowState: "normal"}}); err != nil {
			return "", errors.New("无法还原拾取窗口")
		}
	}
	if _, err = chromedp.Call(ctx, page.BringToFront, cdp.Empty{}); err != nil {
		return "", errors.New("无法切换到目标标签页，请重新选择")
	}
	// An occluded Chrome window can remain hidden to its renderer briefly
	// after Windows uncovers it. Start inspection only once it is visible.
	// Restored tabs can finish navigation before chromedp subscribes to
	// frame events. Evaluate directly without waiting on its frame cache.
	for until := time.Now().Add(2 * time.Second); ; {
		visible, e := chromedp.Run(ctx, chromedp.Evaluate[bool]("!document.hidden"))
		if e == nil && visible {
			break
		}
		if time.Now().After(until) {
			return "", errors.New("拾取页面尚未显示，请检查浏览器窗口")
		}
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(40 * time.Millisecond):
		}
	}
	if a.showClient != nil {
		pid := chromedp.FromContext(root).Browser.Process().Pid
		chrome = visibleWindow(uint32(pid), "Chrome_WidgetWin_1")
		stop, err = listenRightClick(chrome, cancel)
		if err != nil {
			return "", err
		}
	}
	slog.Debug("element task", "step", node.ID, "intent", intent, "probe", probe)
	if probe {
		report, failure := element.Probe(ctx, node.Element, intent)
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
		if probe {
			return "", errors.New("已取消测试定位")
		}
		return "", errors.New("已取消拾取")
	}
	if err != nil {
		return "", err
	}
	raw, err := json.Marshal(result)
	return string(raw), err
}
