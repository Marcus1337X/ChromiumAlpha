package browser

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
)

// Active returns the current automation target without launching Chrome.
func (m *Manager) Active() context.Context {
	if m.targetCtx == nil || m.targetCtx.Err() != nil || connectionLost(m.browser) {
		return nil
	}
	return m.targetCtx
}

// Reset operates only on the managed Chrome for Testing profile. Stop Chrome
// before touching its databases so it cannot write old data back on exit.
func (m *Manager) Reset(profile string) error {
	restart := m.Active() != nil
	exe, headless := m.executable, m.headless
	if err := m.Close(); err != nil {
		return err
	}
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
	if restart {
		_, err := m.Ensure(exe, profile, headless)
		return err
	}
	return nil
}
