package browser

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/chromedp/chromedp"
)

// Active returns the current automation target without launching Chrome.
func (m *Manager) Active() context.Context {
	if m.targetCtx == nil || m.targetCtx.Err() != nil || connectionLost(m.browser) {
		return nil
	}
	return m.targetCtx
}

// Unload the old document before clearing site data so it cannot write data back.
func clearRunning(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	if err := showStartPage(ctx); err != nil {
		return err
	}
	_, err := chromedp.Run(ctx, chromedp.Evaluate[bool](`chrome.browsingData.remove({since:0}, {
  cache:true,cacheStorage:true,cookies:true,localStorage:true
 }).then(()=>true)`, chromedp.EvalAwaitPromise))
	return err
}

func (m *Manager) Reset(profile string) error {
	if m.targetCtx != nil {
		if m.Active() == nil {
			return fmt.Errorf("浏览器连接已中断，无法在线重置")
		}
		return clearRunning(m.targetCtx)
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
