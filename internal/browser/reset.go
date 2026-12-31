package browser

import (
	"context"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"time"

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

// The manifest public key gives this private extension a stable ID.
const resetURL = "chrome-extension://fpfmeijcddgidpkmgpjoihkbckjdnjgm/reset.html"

//go:embed reset-manifest.json
var resetManifest []byte

func prepareResetExtension(profile string) (string, error) {
	dir := filepath.Join(profile, "reset-extension")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), resetManifest, 0600); err != nil {
		return "", err
	}
	return dir, os.WriteFile(filepath.Join(dir, "reset.html"), []byte("<!doctype html><title>ChromiumAlpha</title>"), 0600)
}

// Use Chrome's profile-wide API without navigating or closing any user tab.
func clearRunning(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	yes := true
	tab, err := chromedp.CallBrowser(ctx, target.CreateTarget, target.CreateTargetParams{URL: "about:blank", Background: &yes, Hidden: &yes})
	if err != nil {
		return err
	}
	helper, closeHelper := chromedp.NewContext(ctx, chromedp.WithTargetID(tab.TargetID))
	defer closeHelper()
	if _, err = chromedp.Run(helper, chromedp.Navigate(resetURL)); err != nil {
		return err
	}
	_, err = chromedp.Run(helper, chromedp.Evaluate[bool](`chrome.browsingData.remove({since:0}, {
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
