package browser

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/Marcus1337X/ChromiumAlpha/internal/timeout"
	"github.com/chromedp/cdproto/target"
	"github.com/chromedp/chromedp"
)

// Active returns the current automation target without launching Chrome.
func (m *Manager) Active() context.Context {
	if m.targetCtx == nil || m.targetCtx.Err() != nil || connectionLost(m.browser) {
		return nil
	}
	return m.targetCtx
}

// AttachTab leaves the user's tab open when the temporary session ends.
func AttachTab(root context.Context, id target.ID) (context.Context, context.CancelFunc) {
	if id == chromedp.FromContext(root).Target.TargetID {
		return context.WithCancel(root)
	}
	return chromedp.NewContext(root, chromedp.WithTargetID(id), chromedp.WithDetachOnCancel())
}

// ResetPicker unloads every picking page before clearing the shared profile.
func (m *Manager) ResetPicker(profile string) error {
	root := m.Active()
	if root == nil {
		if err := m.Reset(profile); err != nil {
			return err
		}
		// Explicitly resetting a closed picker also discards its saved tabs.
		return os.RemoveAll(filepath.Join(profile, "Default", "Sessions"))
	}
	ctx, cancel := context.WithTimeout(root, timeout.Default)
	defer cancel()
	tabs, err := chromedp.Targets(ctx)
	if err != nil {
		return err
	}
	var pages []target.ID
	for _, tab := range tabs {
		if tab.Type == "page" && tab.Subtype == "" {
			pages = append(pages, tab.TargetID)
		}
	}
	if len(pages) == 0 {
		return fmt.Errorf("没有可重置的拾取页面")
	}
	for _, id := range pages[1:] {
		tab, detach := AttachTab(ctx, id)
		err = showStartPage(tab)
		detach()
		if err != nil {
			return err
		}
	}
	tab, detach := AttachTab(ctx, pages[0])
	defer detach()
	return clearRunning(tab)
}

// Unload the old document before clearing site data so it cannot write data back.
func clearRunning(ctx context.Context) error {
	if err := showStartPage(ctx); err != nil {
		return err
	}
	_, err := chromedp.Run(ctx, chromedp.Evaluate[bool](`chrome.browsingData.remove({since:0}, {
  cache:true,cacheStorage:true,cookies:true,localStorage:true
 }).then(()=>true)`, chromedp.EvalAwaitPromise))
	return err
}

func (m *Manager) Reset(profile string) error {
	return m.ResetWithin(profile, timeout.Default)
}

func (m *Manager) ResetWithin(profile string, limit time.Duration) error {
	if ctx := m.Active(); ctx != nil {
		ctx, cancel := context.WithTimeout(ctx, limit)
		defer cancel()
		return clearRunning(ctx)
	}
	if m.targetCtx != nil {
		// Closing the last window disconnects CDP before Chrome has finished
		// writing the profile. Only release the stale session after process exit.
		ctx, cancel := context.WithTimeout(context.WithoutCancel(m.targetCtx), min(closeTimeout, limit))
		defer cancel()
		if err := chromedp.WaitClosed(ctx); err != nil {
			return fmt.Errorf("尚未确认浏览器已退出，请稍后重试：%w", err)
		}
		if err := m.Close(); err != nil {
			return err
		}
	}
	// Only touch files when no managed instance exists.
	dir := filepath.Join(profile, "Default")
	for _, cache := range []string{"Cache", "Code Cache", "GPUCache", "Service Worker/CacheStorage"} {
		if err := os.RemoveAll(filepath.Join(dir, cache)); err != nil {
			return fmt.Errorf("清除缓存：%w", err)
		}
	}
	for _, db := range []string{"Network/Cookies", "LocalStorage"} {
		for _, suffix := range []string{"", "-journal", "-wal", "-shm"} {
			if err := os.Remove(filepath.Join(dir, db+suffix)); err != nil && !os.IsNotExist(err) {
				return fmt.Errorf("清除 %s：%w", db, err)
			}
		}
	}
	return nil
}
