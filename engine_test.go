package main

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

	"github.com/Marcus1337X/ChromiumAlpha/internal/browser"
	"github.com/Marcus1337X/ChromiumAlpha/internal/element"
	"github.com/Marcus1337X/ChromiumAlpha/internal/steps"
	"github.com/chromedp/cdproto/target"
	"github.com/chromedp/chromedp"
)

func TestBrowserFlow(t *testing.T) {
	exe := os.Getenv("CHROME_TEST_EXE")
	if exe == "" {
		t.Skip("set CHROME_TEST_EXE to run real-browser tests")
	}
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Environment</title><div data-testid="loaded" style="padding:40px">完成</div>`)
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
		if err := a.Start("test", nodes, true, nil); err != nil {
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
	if a.Start("other", `[{"name":"启动环境"}]`, false, nil) == nil {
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
	check(page, `Object.defineProperty(document, "readyState", {configurable: true, value: "loading"}); true`)
	begin := time.Now()
	start(`[{"name":"页面加载","timeout":"0.125","failure":"继续执行"}]`)
	await("completed")
	if elapsed := time.Since(begin); elapsed < 120*time.Millisecond || elapsed > 3*time.Second || !strings.Contains(strings.Join(a.Current().Logs, " "), "超时") {
		t.Fatal("page load deadline", elapsed, a.Current().Logs)
	}
	check(page, `delete document.readyState`)
	start(fmt.Sprintf(`[{"name":"打开网页","url":"%s/first"},{"name":"打开网页","label":"打开订单页","url":"%s/second"}]`, site.URL, site.URL))
	await("completed")
	check(page, `location.pathname === "/second" && (window.reloadMarker = true)`)
	pickCtx, cancel := context.WithTimeout(page, 6*time.Second)
	defer cancel()
	pickedElement, err := element.Pick(pickCtx, "appear", func() {
		if err := chromedp.Do(page, chromedp.MouseEvent(chromedp.MouseMoved, 32, 32), chromedp.MouseClickXY(32, 32)); err != nil {
			t.Fatal(err)
		}
	}, func() {})
	if err != nil {
		t.Fatal(err)
	}
	rule, err := json.Marshal(pickedElement)
	if err != nil {
		t.Fatal(err)
	}
	flow := fmt.Sprintf(`[{"id":"test","nodes":[{"name":"刷新网页"},{"name":"页面加载"},{"name":"时间等待","mode":"fixed","seconds":"0.015"},{"name":"时间等待","mode":"range","minimum":"0.001","maximum":"0.003"},{"name":"元素出现","element":%s}]}]`, rule)
	if err := a.Save(flow); err != nil {
		t.Fatal(err)
	}
	reopened, err := (&App{dir: a.dir}).Load()
	if err != nil || reopened != flow {
		t.Fatal("flow reload", err)
	}
	var saved []struct {
		Nodes json.RawMessage `json:"nodes"`
	}
	if err := json.Unmarshal([]byte(reopened), &saved); err != nil {
		t.Fatal(err)
	}
	start(string(saved[0].Nodes))
	await("completed")
	check(page, `location.pathname === "/second" && !window.reloadMarker`)
	keyboardCheck := func(expr string) {
		t.Helper()
		state, err := chromedp.Run(page, chromedp.Evaluate[string](`JSON.stringify({active:document.activeElement.id,focused:document.hasFocus(),visible:!document.hidden,value:entry.value,events})`))
		if err != nil {
			t.Fatal(err)
		}
		t.Log("keyboard fixture", state)
		check(page, expr)
	}
	check(page, `(()=>{
	  const field=document.createElement("input")
	  field.id="entry";document.body.append(field);field.focus()
	  window.events=[]
	  for(const type of ["keydown","keyup"])field.addEventListener(type,e=>events.push([e.type,e.code,e.ctrlKey,e.shiftKey,e.location]))
	  return document.activeElement===field
	})()`)
	start(`[{"name":"输入文本","text":"测试 abc"},{"name":"单个按键","keys":["KeyD"]},{"name":"组合按键","keys":["ShiftRight","KeyA"]}]`)
	await("completed")
	keyboardCheck(`entry.value==="测试 abcdA" && events.at(-4)[4]===2 && events.at(-3)[3] && events.at(-2)[1]==="KeyA" && events.at(-1)[1]==="ShiftRight"`)
	check(page, `(events.length=0,true)`)
	start(`[{"name":"组合按键","keys":["ControlLeft","KeyA"]},{"name":"输入文本","text":"替换"}]`)
	await("completed")
	keyboardCheck(`entry.value==="替换" && events[1][2] && !events[3][2]`)
	start(`[{"name":"清空文本"},{"name":"单个按键","keys":["Numpad7"]}]`)
	await("completed")
	keyboardCheck(`entry.value==="7" && events.at(-1)[4]===3`)
	check(page, `(entry.blur(), true)`)
	field, err := element.Pick(page, "input", func() {
		xy, err := chromedp.Run(page, chromedp.Evaluate[[]float64](`(()=>{const b=entry.getBoundingClientRect();return [b.x+10,b.y+8]})()`))
		if err != nil {
			t.Fatal(err)
		}
		if err = chromedp.Do(page, chromedp.MouseEvent(chromedp.MouseMoved, xy[0], xy[1]), chromedp.MouseClickXY(xy[0], xy[1])); err != nil {
			t.Fatal(err)
		}
	}, func() {})
	if err != nil {
		t.Fatal(err)
	}
	picked, err := json.Marshal(field)
	if err != nil {
		t.Fatal(err)
	}
	start(fmt.Sprintf(`[{"name":"输入文本","text":"9","element":%s}]`, picked))
	await("completed")
	check(page, `entry.value.includes("9") && document.activeElement===entry`)
	start(`[{"name":"页面后退"}]`)
	await("completed")
	check(page, `location.pathname === "/first"`)
	start(`[{"name":"页面前进"}]`)
	await("completed")
	check(page, `location.pathname === "/second"`)
	second, err := chromedp.CallBrowser(page, target.CreateTarget, target.CreateTargetParams{URL: "about:blank"})
	if err != nil {
		t.Fatal(err)
	}
	tab, detach := browser.AttachTab(page, second.TargetID)
	addr := site.URL + "/other?item=42#details"
	if err := chromedp.Do(tab, chromedp.Navigate(addr)); err != nil {
		t.Fatal(err)
	}
	check(tab, `(document.title="Active page",!document.hidden)`)
	start(`[{"name":"获取网址","variable":"网址"},{"name":"获取标题","variable":"标题"},{"name":"暂停环境"}]`)
	await("paused")
	values := a.Current().Variables
	if values["网址"] == nil || *values["网址"] != addr || values["标题"] == nil || *values["标题"] != "Active page" {
		t.Fatal("wrong tab", values)
	}
	control("resume")
	await("completed")
	detach()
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
	if err := a.Start("test", `[{"name":"暂停环境"}]`, false, nil); err != nil {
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

func TestVariableLifecycle(t *testing.T) {
	events := make(chan status, 16)
	a := &App{dir: t.TempDir(), emit: func(key string, data any) {
		if key == "execution" {
			events <- data.(status)
		}
	}}
	defer a.shutdown()
	wait := func(state string) steps.Variables {
		t.Helper()
		for {
			select {
			case s := <-events:
				if s.State == state {
					return s.Variables
				}
				if s.State != "running" {
					t.Fatal(s.Logs)
				}
			case <-time.After(3 * time.Second):
				t.Fatal(state)
			}
		}
	}
	presets := []steps.Preset{{Name: "姓", Value: "任"}, {Name: "名", Value: "意"}, {Name: "问候", Value: "您好，"}}
	nodes := `[{"name":"追加变量","mode":"append","variable":"问候","text":"${姓}先生"},{"name":"替换变量","variable":"问候","find":"先生","text":"${名}"},{"name":"暂停环境"},{"name":"清空变量","variable":"姓"},{"name":"删除变量","variable":"名"},{"name":"暂停环境"}]`
	for _, cmd := range []string{"resume", "stop"} {
		if err := a.Start("test", nodes, false, presets); err != nil {
			t.Fatal(err)
		}
		v := wait("paused")
		if v["问候"] == nil || *v["问候"] != "您好，任意" {
			t.Fatal("preset interpolation", v)
		}
		if err := a.Control("test", "resume"); err != nil {
			t.Fatal(err)
		}
		v = wait("paused")
		if _, ok := v["名"]; ok || v["姓"] == nil || *v["姓"] != "" {
			t.Fatal("clear/delete", v)
		}
		var disk status
		raw, err := os.ReadFile(filepath.Join(a.dir, "run.json"))
		if err != nil || json.Unmarshal(raw, &disk) != nil || disk.Variables != nil {
			t.Fatal("runtime data in log", err)
		}
		if err := a.Control("test", cmd); err != nil {
			t.Fatal(err)
		}
		if wait(map[string]string{"resume": "completed", "stop": "stopped"}[cmd]) != nil {
			t.Fatal("stale variables")
		}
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
