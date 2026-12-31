package browser

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/chromedp"
)

const (
	startTimeout = 45 * time.Second
	closeTimeout = 5 * time.Second
)

// Manager owns one Chrome process and its initial automation target.
// Calls to Ensure and Close must be serialized by the caller.
type Manager struct {
	allocatorCancel context.CancelFunc
	targetCancel    context.CancelFunc
	targetCtx       context.Context
	browser         *chromedp.Browser

	executable string
	profile    string
	headless   bool
}

// Ensure starts Chrome or returns the active target for the same executable,
// profile, and mode. The returned context is owned by Manager and can be reused
// for sequential chromedp.Run calls. Callers should derive task-specific
// cancellable contexts from it rather than canceling it directly.
func (m *Manager) Ensure(executable, profile string, headless bool) (context.Context, error) {
	if strings.TrimSpace(executable) == "" || strings.TrimSpace(profile) == "" {
		return nil, fmt.Errorf("Chrome executable and profile are required")
	}
	executable, err := filepath.Abs(executable)
	if err != nil {
		return nil, fmt.Errorf("resolve Chrome executable: %w", err)
	}
	profile, err = filepath.Abs(profile)
	if err != nil {
		return nil, fmt.Errorf("resolve Chrome profile: %w", err)
	}
	if m.matches(executable, profile, headless) {
		return m.targetCtx, nil
	}
	if m.allocatorCancel != nil {
		if err := m.Close(); err != nil {
			return nil, fmt.Errorf("close previous Chrome instance: %w", err)
		}
	}

	if info, err := os.Stat(executable); err != nil {
		return nil, fmt.Errorf("inspect Chrome executable: %w", err)
	} else if info.IsDir() {
		return nil, fmt.Errorf("Chrome executable is a directory: %s", executable)
	}
	if err := setProfileLanguage(profile); err != nil {
		return nil, fmt.Errorf("configure Chrome language: %w", err)
	}

	extension, err := prepareStartPage(profile)
	if err != nil {
		return nil, fmt.Errorf("prepare start page: %w", err)
	}
	options := []chromedp.ExecAllocatorOption{
		chromedp.Flag("load-extension", extension),
		chromedp.ExecPath(executable),
		chromedp.UserDataDir(profile),
		chromedp.StartTimeout(startTimeout),
		chromedp.Flag("no-first-run", true),
		// Chrome for Testing omits its test banner in this launch mode.
		chromedp.Flag("test-type", "gpu"),
		chromedp.Flag("hide-crash-restore-bubble", true),
		// On manual window close CDP can disconnect before Chrome finishes
		// flushing its profile. Allow it to exit before forcing cancellation.
		chromedp.ModifyCmdFunc(func(cmd *exec.Cmd) {
			cmd.Cancel = nil
			cmd.WaitDelay = closeTimeout
		}),
		chromedp.Flag("disable-background-networking", true),
		chromedp.Flag("disable-default-apps", true),
		chromedp.Flag("no-default-browser-check", true),
		chromedp.Flag("lang", "en-US"),
		chromedp.Flag("accept-lang", preferredLanguages),
	}
	if headless {
		options = append(options, chromedp.Flag("headless", true))
	}

	allocatorCtx, allocatorCancel := chromedp.NewExecAllocator(context.Background(), options...)
	targetCtx, targetCancel := chromedp.NewContext(allocatorCtx)
	_, err = chromedp.Call(targetCtx, emulation.SetLocaleOverride, emulation.SetLocaleOverrideParams{Locale: "en_US"})
	if err == nil {
		_, err = chromedp.Call(targetCtx, emulation.SetTimezoneOverride, emulation.SetTimezoneOverrideParams{TimezoneID: "America/New_York"})
	}
	if err == nil {
		err = openStartPage(targetCtx)
	}
	if err != nil {
		targetCancel()
		allocatorCancel()
		return nil, fmt.Errorf("start Chrome: %w", err)
	}

	chrome := chromedp.FromContext(targetCtx).Browser
	if chrome == nil {
		targetCancel()
		allocatorCancel()
		return nil, fmt.Errorf("Chrome started without a CDP connection")
	}

	m.allocatorCancel = allocatorCancel
	m.targetCancel = targetCancel
	m.targetCtx = targetCtx
	m.browser = chrome
	m.executable = executable
	m.profile = profile
	m.headless = headless
	return targetCtx, nil
}

// Chrome may cancel its first navigation during cold startup. Only retry
// the built-in start page, never a user URL.
func openStartPage(target context.Context) error {
	ctx, cancel := context.WithTimeout(target, 10*time.Second)
	defer cancel()
	for {
		err := showStartPage(ctx)
		var loadErr *chromedp.LoadError
		if !errors.As(err, &loadErr) || loadErr.ErrorText != "net::ERR_ABORTED" {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(150 * time.Millisecond):
		}
	}
}

// Close shuts down Chrome and waits for its process and allocator to exit.
func (m *Manager) Close() error {
	if m.allocatorCancel == nil {
		return nil
	}

	allocatorCancel := m.allocatorCancel
	targetCancel := m.targetCancel
	targetCtx := m.targetCtx
	browser := m.browser

	m.allocatorCancel = nil
	m.targetCancel = nil
	m.targetCtx = nil
	m.browser = nil
	m.executable = ""
	m.profile = ""
	m.headless = false

	if targetCtx != nil && targetCtx.Err() == nil && !connectionLost(browser) {
		closeCtx, cancel := context.WithTimeout(targetCtx, closeTimeout)
		if err := chromedp.Cancel(closeCtx); err != nil && targetCancel != nil {
			targetCancel()
		}
		cancel()
		// Cancel the allocator after the graceful close attempt so it can
		// terminate Chrome if the close command timed out.
		allocatorCancel()
		return nil
	}

	if targetCancel != nil {
		targetCancel()
	}
	allocatorCancel()
	return nil
}

func (m *Manager) matches(executable, profile string, headless bool) bool {
	return m.targetCtx != nil &&
		m.targetCtx.Err() == nil &&
		!connectionLost(m.browser) &&
		samePath(m.executable, executable) &&
		samePath(m.profile, profile) &&
		m.headless == headless
}

func samePath(a, b string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
	}
	return filepath.Clean(a) == filepath.Clean(b)
}

func connectionLost(browser *chromedp.Browser) bool {
	if browser == nil {
		return true
	}
	select {
	case <-browser.LostConnection:
		return true
	default:
		return false
	}
}
