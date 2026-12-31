package browser

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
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
	if err := os.MkdirAll(filepath.Join(profile, "Default"), 0700); err != nil {
		t.Fatal(err)
	}
	old := []byte(`{"intl":{"selected_languages":"zh-CN,zh"}}`)
	if err := os.WriteFile(filepath.Join(profile, "Default", "Preferences"), old, 0600); err != nil {
		t.Fatal(err)
	}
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
	checkStartPage(t, ctx)
	checkUSLocale(t, ctx)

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

	next, err := m.Ensure(executable, profile, false)
	if err != nil {
		t.Fatal(err)
	}
	if next == ctx {
		t.Fatal("mode change reused the previous target")
	}
	select {
	case <-ctx.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("previous target remained active after profile change")
	}
	ui, cancel := context.WithTimeout(next, 15*time.Second)
	defer cancel()
	if _, err := chromedp.Run(ui, chromedp.Navigate("chrome://settings/")); err != nil {
		t.Fatal(err)
	}
	title, err = chromedp.Run(ui, chromedp.Title())
	if err != nil || title != "Settings" {
		t.Fatalf("Chrome settings title = %q, error = %v", title, err)
	}
	checkUSLocale(t, next)
	if _, err := chromedp.Run(next, chromedp.Evaluate[bool](`window.beforeReset = true; localStorage.marker = 'saved'; true`)); err != nil {
		t.Fatal(err)
	}
	if err := m.Reset(profile); err != nil {
		t.Fatal(err)
	}
	if next != m.Active() {
		t.Fatal("reset replaced the visible browser target")
	}
	kept, err := chromedp.Run(next, chromedp.Evaluate[bool](`!window.beforeReset && document.visibilityState === 'visible' && document.querySelector('input[name=q]').value === ''`))
	if err != nil || !kept {
		t.Fatalf("expected the original window to show the start page: %v, %v", kept, err)
	}

	// Browser exit outside Manager.Close leaves a disconnected session.
	if err := chromedp.Cancel(ui); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(profile, "Default", "Preferences"))
	if err != nil {
		t.Fatal(err)
	}
	var saved struct{ Omnibox map[string]json.RawMessage }
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	if string(saved.Omnibox["ai_mode_settings"]) != "1" || string(saved.Omnibox["show_ai_mode_omnibox_button"]) != "false" {
		t.Fatal("Chrome did not retain the AI Mode settings")
	}
	if err := m.Reset(profile); err != nil {
		t.Fatalf("reset after browser exit: %v", err)
	}
	if m.targetCtx != nil || m.browser != nil {
		t.Fatal("reset retained or relaunched a closed browser")
	}
}

func checkStartPage(t *testing.T, target context.Context) {
	t.Helper()
	ctx, cancel := context.WithTimeout(target, 10*time.Second)
	defer cancel()
	// Observe both submit paths without sending a query to Google.
	ready, err := chromedp.Run(ctx, chromedp.Evaluate[bool](`(()=>{
 const form=document.querySelector('form')
 window.queries=[]
 form.addEventListener('submit',event=>{
   event.preventDefault()
   window.queries.push(new FormData(form).get('q'))
 })
 return form.action==='https://www.google.com/search' && form.method==='get' &&
   document.images[0].naturalWidth>0 && !document.querySelector('input').value
 })()`))
	if err != nil || !ready {
		t.Fatalf("start page: %v %v", ready, err)
	}
	if _, err = chromedp.Run(ctx, chromedp.SendKeys(chromedp.CSS("input"), "alpha"+kb.Enter)); err != nil {
		t.Fatal(err)
	}
	if _, err = chromedp.Run(ctx, chromedp.Click(chromedp.CSS("button"))); err != nil {
		t.Fatal(err)
	}
	sent, err := chromedp.Run(ctx, chromedp.Evaluate[bool](`window.queries.join(',')==='alpha,alpha'`))
	if err != nil || !sent {
		t.Fatalf("search submissions: %v %v", sent, err)
	}
}

func checkUSLocale(t *testing.T, target context.Context) {
	t.Helper()
	ctx, cancel := context.WithTimeout(target, 15*time.Second)
	defer cancel()
	if err := chromedp.Listen(ctx, func(event any) {
		switch e := event.(type) {
		case *network.EventLoadingFailed:
			t.Logf("Network error: %+v", e)
		case *network.EventRequestWillBeSent:
			t.Log("Request:", e.Request.URL)
		case *page.EventFrameNavigated:
			t.Log("Frame:", e.Frame.URL)
		}
	}); err != nil {
		t.Fatal(err)
	}
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Log("Locale request", r.Host, r.URL.Path, r.Header.Get("Accept-Language"))
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprint(w, r.Header.Get("Accept-Language"))
	}))
	defer site.Close()
	url := strings.Replace(site.URL, "127.0.0.1", "localhost", 1)
	if _, err := chromedp.Run(ctx, chromedp.Navigate(url)); err != nil {
		info, infoErr := chromedp.Run(ctx, chromedp.Evaluate[string](`[location.href,document.title,document.body?.innerText.slice(0,250)].join(' ')`))
		t.Fatalf("navigate %s: %v; page: %q (%v)", url, err, info, infoErr)
	}
	result, err := chromedp.Run(ctx, chromedp.Evaluate[[]string](`[
		document.body.innerText.trim(), navigator.language, navigator.languages.join(','),
		Intl.DateTimeFormat().resolvedOptions().timeZone,
		new Intl.DateTimeFormat().format(new Date(2026, 6, 4)),
		new Intl.NumberFormat().format(1234.56),
		String(new Date(2026, 0, 1).getTimezoneOffset()),
		String(new Date(2026, 6, 1).getTimezoneOffset())
	]`))
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Browser locale: %q", result)
	if len(result) != 8 || !strings.HasPrefix(result[0], "en-US") || result[1] != "en-US" ||
		(result[2] != "en-US,en" && result[2] != "en-US") || result[3] != "America/New_York" ||
		result[4] != "7/4/2026" || result[5] != "1,234.56" || result[6] != "300" || result[7] != "240" {
		t.Fatal("unexpected browser locale")
	}
}
