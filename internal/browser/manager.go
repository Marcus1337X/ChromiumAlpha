package browser

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/Marcus1337X/ChromiumAlpha/internal/timeout"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/target"
	"github.com/chromedp/chromedp"
)

const closeTimeout = 5 * time.Second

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
	return m.EnsureWithin(executable, profile, headless, timeout.Default)
}

func (m *Manager) EnsureWithin(executable, profile string, headless bool, limit time.Duration) (context.Context, error) {
	return m.ensure(executable, profile, headless, false, limit)
}

// EnsurePicker lets Chrome restore its own session, including navigation
// history, active tab, window placement and document scroll offsets.
func (m *Manager) EnsurePicker(executable, profile string) (context.Context, error) {
	return m.ensure(executable, profile, false, true, timeout.Default)
}

func (m *Manager) ensure(executable, profile string, headless, picker bool, limit time.Duration) (context.Context, error) {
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
	if err := configureProfile(profile, picker); err != nil {
		return nil, fmt.Errorf("configure Chrome profile: %w", err)
	}

	extension, err := prepareStartPage(profile, picker)
	if err != nil {
		return nil, fmt.Errorf("prepare start page: %w", err)
	}
	restore := false
	if picker {
		files, err := os.ReadDir(filepath.Join(profile, "Default", "Sessions"))
		if err != nil && !os.IsNotExist(err) {
			return nil, err
		}
		for _, file := range files {
			if strings.HasPrefix(file.Name(), "Session_") {
				restore = true
				break
			}
		}
	}
	options := []chromedp.ExecAllocatorOption{
		chromedp.Flag("load-extension", extension),
		chromedp.ExecPath(executable),
		chromedp.UserDataDir(profile),
		chromedp.StartTimeout(limit),
		chromedp.Flag("no-first-run", true),
		// Chrome for Testing omits its test banner in this launch mode.
		chromedp.Flag("test-type", "gpu"),
		chromedp.Flag("hide-crash-restore-bubble", true),
		// On manual window close CDP can disconnect before Chrome finishes
		// flushing its profile. Allow it to exit before forcing cancellation.
		chromedp.ModifyCmdFunc(func(cmd *exec.Cmd) {
			// chromedp appends a URL which would otherwise add a blank tab
			// and take focus away from the previously selected page.
			if restore && cmd.Args[len(cmd.Args)-1] == "about:blank" {
				cmd.Args = cmd.Args[:len(cmd.Args)-1]
			}
			cmd.Cancel = nil
			cmd.WaitDelay = closeTimeout
		}),
		chromedp.Flag("disable-background-networking", true),
		chromedp.Flag("disable-default-apps", true),
		chromedp.Flag("no-default-browser-check", true),
		chromedp.Flag("lang", "en-US"),
		chromedp.Flag("accept-lang", preferredLanguages),
	}
	if restore {
		options = append(options, chromedp.Flag("restore-last-session", true))
	}
	if headless {
		options = append(options, chromedp.Flag("headless", true))
	}

	allocatorCtx, allocatorCancel := chromedp.NewExecAllocator(context.Background(), options...)
	targetCtx, targetCancel := chromedp.NewContext(allocatorCtx)
	// The first allocation must live as long as the browser, not the startup deadline.
	deadline := time.Now().Add(limit)
	err = chromedp.Do(targetCtx)
	startup, stop := context.WithDeadline(targetCtx, deadline)
	defer stop()
	if err == nil {
		_, err = chromedp.Call(startup, emulation.SetLocaleOverride, emulation.SetLocaleOverrideParams{Locale: "en_US"})
	}
	if err == nil {
		_, err = chromedp.Call(startup, emulation.SetTimezoneOverride, emulation.SetTimezoneOverrideParams{TimezoneID: "America/New_York"})
	}
	if err == nil && !restore {
		err = openStartPage(startup)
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

func openStartPage(ctx context.Context) error {
	if err := showStartPage(ctx); err != nil {
		return err
	}
	// Chrome may cancel the first HTTP navigation. Probe in a hidden CDP
	// target so the user's tab never navigates to the ephemeral address.
	yes := true
	tab, err := chromedp.CallBrowser(ctx, target.CreateTarget, target.CreateTargetParams{
		URL: "about:blank", Background: &yes, Hidden: &yes,
	})
	if err != nil {
		return err
	}
	probe, closeProbe := chromedp.NewContext(ctx, chromedp.WithTargetID(tab.TargetID))
	defer closeProbe()
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		fmt.Fprint(w, "<!doctype html><title>ChromiumAlpha</title>")
	})}
	go server.Serve(listener)
	defer server.Close()
	for {
		_, err := chromedp.Run(probe, chromedp.Navigate("http://"+listener.Addr().String()+"/"))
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
	return m.CloseWithin(closeTimeout)
}

func (m *Manager) CloseWithin(limit time.Duration) error {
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
		closeCtx, cancel := context.WithTimeout(targetCtx, limit)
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
