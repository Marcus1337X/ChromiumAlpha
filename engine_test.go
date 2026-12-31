package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

func TestBrowserFlow(t *testing.T) {
	exe := os.Getenv("CHROME_TEST_EXE")
	if exe == "" {
		t.Skip("set CHROME_TEST_EXE to run real-browser tests")
	}
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, "<!doctype html><title>Environment</title>")
	}))
	defer site.Close()
	events := make(chan status, 32)
	a := &App{dir: t.TempDir(), exe: exe, emit: func(name string, v any) {
		if name == "execution" {
			events <- v.(status)
		}
	}}
	defer a.shutdown()
	await := func(state string) {
		t.Helper()
		timeout := time.After(40 * time.Second)
		for {
			select {
			case s := <-events:
				t.Log(s.State, s.Logs[len(s.Logs)-1])
				if s.State == "failed" {
					t.Fatal(s.Logs)
				}
				if s.State == state {
					return
				}
			case <-timeout:
				t.Fatal("timeout", state)
			}
		}
	}
	start := func(nodes string) {
		t.Helper()
		if err := a.Start("test", nodes, true); err != nil {
			t.Fatal(err)
		}
	}
	control := func(cmd string) {
		t.Helper()
		if err := a.Control("test", cmd); err != nil {
			t.Fatal(err)
		}
	}
	check := func(ctx context.Context, js string) {
		t.Helper()
		if ctx == nil {
			t.Fatal("Chrome is not active")
		}
		ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		if ok, err := chromedp.Run(ctx, chromedp.Evaluate[bool](js, chromedp.EvalAwaitPromise)); err != nil || !ok {
			t.Fatalf("page check %s: %v, %v", js, ok, err)
		}
	}
	start(`[{"name":"重置环境"},{"name":"暂停环境"}]`)
	await("paused")
	if a.manager.Active() != nil {
		t.Fatal("reset launched Chrome")
	}
	control("resume")
	await("completed")

	start(`[{"name":"启动环境"},{"name":"暂停环境"},{"name":"重置环境"},{"name":"暂停环境"},{"name":"停止环境"},{"name":"启动环境"}]`)
	await("paused")
	page := a.manager.Active()
	if _, err := chromedp.Run(page, chromedp.Navigate(site.URL)); err != nil {
		t.Fatal(err)
	}
	check(page, `(async()=>{window.pageMarker=42;await caches.open("probe");localStorage.test="saved";document.cookie="test=1; Max-Age=3600";return localStorage.test==="saved" && document.cookie==="test=1"})()`)
	if a.Start("other", `[{"name":"启动环境"}]`, false) == nil {
		t.Fatal("second task accepted while paused")
	}
	control("resume")
	await("paused")
	if page != a.manager.Active() || page.Err() != nil {
		t.Fatal("reset replaced Chrome or its automation target")
	}
	check(page, `document.querySelector("form").action==="https://www.google.com/search" && !window.pageMarker && history.length===1`)
	if _, err := chromedp.Run(page, chromedp.Navigate(site.URL)); err != nil {
		t.Fatal(err)
	}
	check(page, `(async()=>localStorage.test===undefined && document.cookie==="" && !(await caches.has("probe")))()`)
	control("resume")
	await("completed")
	if a.manager.Active() != nil {
		t.Fatal("environment termination left Chrome running")
	}

	start(`[{"name":"启动环境"},{"name":"暂停环境"}]`)
	await("paused")
	page = a.manager.Active()
	control("stop")
	await("stopped")
	if page == nil || a.manager.Active() != page {
		t.Fatal("stopping the flow closed the environment")
	}
	check(page, `window.completedMarker=42; true`)
	start(`[{"name":"启动环境"}]`)
	await("completed")
	if a.manager.Active() != page {
		t.Fatal("normal completion replaced the browser target")
	}
	check(page, `window.completedMarker===42`)
	start(fmt.Sprintf(`[{"name":"打开网页","url":"%s/first"},{"name":"打开网页","label":"打开订单页","url":"%s/second"}]`, site.URL, site.URL))
	await("completed")
	check(page, `location.pathname === "/second" && (window.reloadMarker = true)`)
	start(`[{"name":"刷新网页"},{"name":"页面加载"}]`)
	await("completed")
	check(page, `location.pathname === "/second" && !window.reloadMarker`)
	start(`[{"name":"页面后退"}]`)
	await("completed")
	check(page, `location.pathname === "/first"`)
	start(`[{"name":"页面前进"}]`)
	await("completed")
	check(page, `location.pathname === "/second"`)
	start(`[{"name":"停止环境"}]`)
	await("completed")
	if page.Err() == nil {
		t.Fatal("Chrome target is still active")
	}
}

func TestResetState(t *testing.T) {
	paused := make(chan struct{})
	a := &App{dir: t.TempDir(), emit: func(_ string, v any) {
		if v.(status).State == "paused" {
			close(paused)
		}
	}}
	defer a.shutdown()
	if err := a.Save(`[{"name":"流程 01"}]`); err != nil {
		t.Fatal(err)
	}
	if err := a.Start("test", `[{"name":"暂停环境"}]`, false); err != nil {
		t.Fatal(err)
	}
	select {
	case <-paused:
	case <-time.After(5 * time.Second):
		t.Fatal("flow did not pause")
	}
	if err := a.ResetState(); err != nil {
		t.Fatal(err)
	}
	if data, err := a.Load(); err != nil || data != "[]" || a.Current() != nil || a.job != nil {
		t.Fatalf("reset left state behind: %s %v", data, err)
	}
	if _, err := os.Stat(filepath.Join(a.dir, "run.json")); !os.IsNotExist(err) {
		t.Fatal("run log was not cleared")
	}
}

func TestOfflineResetScope(t *testing.T) {
	a := &App{dir: t.TempDir(), emit: func(string, any) {}}
	dir := filepath.Join(a.dir, "profile", "Default")
	for _, path := range []string{"Cache/data", "Code Cache/data", "Network/Cookies", "LocalStorage", "Bookmarks", "Preferences", "Network/TransportSecurity"} {
		file := filepath.Join(dir, path)
		if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte("saved"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := a.manager.Reset(filepath.Dir(dir)); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"Cache/data", "Code Cache/data", "Network/Cookies", "LocalStorage"} {
		if _, err := os.Stat(filepath.Join(dir, path)); !os.IsNotExist(err) {
			t.Fatalf("not cleared: %s", path)
		}
	}
	for _, path := range []string{"Bookmarks", "Preferences", "Network/TransportSecurity"} {
		if data, err := os.ReadFile(filepath.Join(dir, path)); err != nil || string(data) != "saved" {
			t.Fatalf("unexpected change: %s", path)
		}
	}
}
