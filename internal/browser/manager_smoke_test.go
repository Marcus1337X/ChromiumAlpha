package browser

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

func TestEnsureRequiresMatchingModeAndProfile(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	m := Manager{
		targetCtx:  ctx,
		browser:    &chromedp.Browser{LostConnection: make(chan struct{})},
		executable: `C:\Chrome\chrome.exe`,
		profile:    `C:\Profiles\default`,
	}
	if !m.matches(`c:\chrome\CHROME.EXE`, `c:\profiles\DEFAULT`, false) {
		t.Fatal("matching Windows paths and mode were not reused")
	}
	if m.matches(m.executable, m.profile, true) {
		t.Fatal("headless mode change reused the active instance")
	}
	if m.matches(m.executable, m.profile+"-other", false) {
		t.Fatal("profile change reused the active instance")
	}
	close(m.browser.LostConnection)
	if m.matches(m.executable, m.profile, false) {
		t.Fatal("disconnected browser was reused")
	}
}

func TestEnsureRequiresPaths(t *testing.T) {
	if _, err := new(Manager).Ensure("", "", true); err == nil {
		t.Fatal("Ensure accepted empty executable and profile paths")
	}
}

func TestChromeLifetimeSmoke(t *testing.T) {
	executable := os.Getenv("CHROME_TEST_EXE")
	if executable == "" {
		t.Skip("CHROME_TEST_EXE is not set")
	}

	m := new(Manager)
	profile := filepath.Join(t.TempDir(), "profile")
	ctx, err := m.Ensure(executable, profile, true)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := m.Close(); err != nil {
			t.Error(err)
		}
	}()

	reused, err := m.Ensure(executable, profile, true)
	if err != nil {
		t.Fatal(err)
	}
	if reused != ctx {
		t.Fatal("same configuration did not reuse its target")
	}

	if _, err := chromedp.Run(ctx, chromedp.Navigate("data:text/html,<title>smoke</title>")); err != nil {
		t.Fatal(err)
	}
	title, err := chromedp.Run(ctx, chromedp.Title())
	if err != nil {
		t.Fatal(err)
	}
	if title != "smoke" {
		t.Fatalf("unexpected title %q", title)
	}

	next, err := m.Ensure(executable, filepath.Join(t.TempDir(), "other-profile"), true)
	if err != nil {
		t.Fatal(err)
	}
	if next == ctx {
		t.Fatal("profile change reused the previous target")
	}
	select {
	case <-ctx.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("previous target remained active after profile change")
	}
}
