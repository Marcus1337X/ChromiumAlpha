package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
	"unsafe"

	"github.com/Marcus1337X/ChromiumAlpha/internal/browser"
	"github.com/chromedp/cdproto/target"
	"github.com/chromedp/chromedp"
	"golang.org/x/sys/windows"
)

func TestPickerEnvironment(t *testing.T) {
	exe := os.Getenv("CHROME_TEST_EXE")
	if exe == "" {
		t.Skip("requires Chrome for Testing")
	}
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Fixture</title><div data-testid="status" style="padding:40px">Ready</div>`)
	}))
	defer site.Close()
	a := &App{dir: t.TempDir(), exe: exe}
	defer a.shutdown()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	check := func(ctx context.Context, js string) {
		t.Helper()
		ok, err := chromedp.Run(ctx, chromedp.Evaluate[bool](js))
		must(err)
		if !ok {
			t.Fatal(js)
		}
	}
	must(a.SetPickerOpen(true))
	first := a.pickBrowser.Active()
	must(a.SetPickerOpen(true))
	if first != a.pickBrowser.Active() || a.manager.Active() != nil {
		t.Fatal("unexpected browser reuse")
	}
	must(chromedp.Do(first, chromedp.Navigate(site.URL)))
	check(first, `(localStorage.fixture="picker",document.cookie="fixture=picker; Max-Age=3600; Path=/",true)`)
	if !a.PickerOpen() {
		t.Fatal("picker state")
	}
	must(a.SetPickerOpen(false))
	if a.PickerOpen() {
		t.Fatal("picker stayed open")
	}
	disconnected := make(chan bool, 1)
	a.emit = func(name string, payload any) {
		if name == "picker-state" {
			disconnected <- payload.(bool)
		}
	}
	must(a.SetPickerOpen(true))
	root := a.pickBrowser.Active()
	for until := time.Now().Add(8 * time.Second); ; time.Sleep(100 * time.Millisecond) {
		href, err := chromedp.Run(root, chromedp.Evaluate[string]("location.href"))
		if err == nil && href == site.URL+"/" {
			break
		}
		if time.Now().After(until) {
			t.Fatal("expected original tab", href, err)
		}
	}
	check(root, `localStorage.fixture==="picker" && document.cookie.includes("fixture=picker")`)
	workflow, err := a.connect(true)
	must(err)
	must(chromedp.Do(workflow, chromedp.Navigate(site.URL)))
	check(workflow, `!localStorage.fixture && !document.cookie && (localStorage.fixture="workflow") === "workflow"`)
	second, err := chromedp.CallBrowser(root, target.CreateTarget, target.CreateTargetParams{URL: "about:blank"})
	must(err)
	ctx, stop := context.WithTimeout(root, 15*time.Second)
	defer stop()
	tab, detach := browser.AttachTab(ctx, second.TargetID)
	defer detach()
	must(chromedp.Do(tab, chromedp.Navigate(site.URL+"/second")))
	tabs, err := a.PickerPages()
	must(err)
	if len(tabs) != 2 {
		t.Fatal("expected two picking pages", len(tabs))
	}
	var shown []bool
	a.showClient = func(show bool) { shown = append(shown, show) }
	var clickErr error
	a.emit = func(name string, v any) {
		if name == "element-phase" && v.(map[string]string)["phase"] == "picking" {
			clickErr = chromedp.Do(tab, chromedp.MouseEvent(chromedp.MouseMoved, 36, 36), chromedp.MouseClickXY(36, 36))
		}
	}
	id := string(second.TargetID)
	raw, err := a.ElementTask("test", `{"id":1,"name":"元素出现"}`, false, id)
	must(clickErr)
	must(err)
	var spec struct{ Page struct{ Path string } }
	must(json.Unmarshal([]byte(raw), &spec))
	if spec.Page.Path != "/second" {
		t.Fatal("picked wrong tab")
	}
	_, err = a.ElementTask("probe", `{"name":"元素出现","element":`+raw+`}`, true, id)
	must(err)
	if !slices.Equal(shown, []bool{false, true, false, true}) {
		t.Fatal("window visibility", shown)
	}
	a.emit = func(name string, v any) {
		if name != "element-phase" || v.(map[string]string)["phase"] != "picking" {
			return
		}
		c := currentCancel.Load()
		if c == nil || c.press(0) || !c.press(visibleWindow(uint32(chromedp.FromContext(root).Browser.Process().Pid), "Chrome_WidgetWin_1")) {
			a.CancelElement("cancel")
			t.Error("right-click window filtering")
		}
	}
	_, err = a.ElementTask("cancel", `{"name":"元素出现"}`, false, id)
	if err == nil || err.Error() != "已取消拾取" || currentCancel.Load() != nil || !a.PickerOpen() || !slices.Equal(shown, []bool{false, true, false, true, false, true}) {
		t.Fatal("cancel", err, shown)
	}
	must(a.ResetPickerEnvironment())
	if root != a.pickBrowser.Active() {
		t.Fatal("reset replaced browser")
	}
	check(root, `!!document.querySelector('form[role=search]')`)
	check(tab, `!!document.querySelector('form[role=search]')`)
	must(chromedp.Do(root, chromedp.Navigate(site.URL)))
	check(root, `!localStorage.fixture && !document.cookie`)
	check(workflow, `localStorage.fixture==="workflow"`)
	chrome := chromedp.FromContext(root).Browser
	owner := visibleWindow(uint32(chrome.Process().Pid), "Chrome_WidgetWin_1")
	if owner == 0 {
		t.Fatal("no picker window")
	}
	if ok, _, e := user32.NewProc("PostMessageW").Call(owner, 0x10, 0, 0); ok == 0 {
		t.Fatal(e)
	}
	select {
	case open := <-disconnected:
		if open {
			t.Fatal("incorrect close event")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("missing chrome close event")
	}
	if a.PickerOpen() {
		t.Fatal("stale picker state")
	}
}

func TestClientRestore(t *testing.T) {
	if os.Getenv("GITHUB_ACTIONS") != "true" {
		t.Skip("desktop test")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	class, _ := windows.UTF16PtrFromString("STATIC")
	hwnd, _, e := user32.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(class)), 0, 0x10cf0000, 45, 52, 480, 360, 0, 0, 0, 0)
	if hwnd == 0 {
		t.Fatal(e)
	}
	defer user32.NewProc("DestroyWindow").Call(hwnd)
	show := user32.NewProc("ShowWindow")
	for _, mode := range []uintptr{1, 3} {
		for _, pin := range []bool{false, true} {
			show.Call(hwnd, mode)
			band, other := ^uintptr(1), ^uintptr(0)
			if pin {
				band, other = other, band
			}
			positionWindow.Call(hwnd, band, 0, 0, 0, 0, 3)
			before, err := captureClient(hwnd)
			if err != nil || before.pinned != pin {
				t.Fatal("capture", before, err)
			}
			show.Call(hwnd, 0)
			positionWindow.Call(hwnd, other, 170, 142, 350, 240, 16)
			if err = before.restore(func(bool) { show.Call(hwnd, 5) }, 0); err != nil {
				t.Fatal(err)
			}
			after, err := captureClient(hwnd)
			if err != nil || after.pinned != pin || after.placement.normal != before.placement.normal || after.placement.show != before.placement.show || !windows.IsWindowVisible(windows.HWND(hwnd)) {
				t.Fatal("restore", before, after, err)
			}
		}
	}
}

func TestPickerSessionRestore(t *testing.T) {
	exe := os.Getenv("CHROME_TEST_EXE")
	if exe == "" {
		t.Skip("requires Chrome for Testing")
	}
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<!doctype html><title>Resume</title><body style="height:6000px"><main style="margin-top:1300px;overflow:auto;height:160px"></main><script>setTimeout(()=>document.querySelector("main").innerHTML="<div style=height:3000px>Fixture</div>",350)</script></body>`)
	}))
	defer site.Close()
	a := &App{dir: t.TempDir(), exe: exe}
	defer a.shutdown()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(a.SetPickerOpen(true))
	root := a.pickBrowser.Active()
	pickerWindow := func() uintptr {
		return visibleWindow(uint32(chromedp.FromContext(root).Browser.Process().Pid), "Chrome_WidgetWin_1")
	}
	if ok, _, err := positionWindow.Call(pickerWindow(), 0, 64, 52, 870, 610, 4); ok == 0 {
		t.Fatal(err)
	}
	before, err := captureClient(pickerWindow())
	must(err)
	must(chromedp.Do(root, chromedp.Navigate(site.URL+"/first")))
	second, err := chromedp.CallBrowser(root, target.CreateTarget, target.CreateTargetParams{URL: "about:blank"})
	must(err)
	tab, detach := browser.AttachTab(root, second.TargetID)
	must(chromedp.Do(tab, chromedp.Navigate(site.URL+"/second?q=1#details")))
	_, err = chromedp.Run(tab, chromedp.Poll[bool](`document.querySelector('main').scrollHeight>900`, chromedp.WithPollingTimeout(4*time.Second)))
	must(err)
	scrolled, err := chromedp.Run(tab, chromedp.Evaluate[bool](`(scrollTo(0,1234),document.querySelector('main').scrollTop=555,scrollY===1234 && document.querySelector('main').scrollTop===555)`))
	must(err)
	if !scrolled {
		t.Fatal("could not set scroll position")
	}
	time.Sleep(600 * time.Millisecond)
	detach()
	for _, mode := range []string{"toggle", "window"} {
		if mode == "toggle" {
			must(a.SetPickerOpen(false))
		} else {
			chrome := chromedp.FromContext(root).Browser
			owner := visibleWindow(uint32(chrome.Process().Pid), "Chrome_WidgetWin_1")
			if ok, _, e := user32.NewProc("PostMessageW").Call(owner, 0x10, 0, 0); ok == 0 {
				t.Fatal(e)
			}
			select {
			case <-chrome.LostConnection:
			case <-time.After(8 * time.Second):
				t.Fatal("manual close")
			}
		}
		must(a.SetPickerOpen(true))
		root = a.pickBrowser.Active()
		var last string
		for until := time.Now().Add(10 * time.Second); ; time.Sleep(150 * time.Millisecond) {
			tabs, err := chromedp.Targets(root)
			must(err)
			total := 0
			first, active := false, false
			last = ""
			for _, p := range tabs {
				if p.Type != "page" || p.Subtype != "" {
					continue
				}
				total++
				last += p.URL + " "
				if p.URL == site.URL+"/first" {
					first = true
				}
				if p.URL != site.URL+"/second?q=1#details" {
					continue
				}
				tab, detach := browser.AttachTab(root, p.TargetID)
				state, err := chromedp.Run(tab, chromedp.Evaluate[string](`document.visibilityState+":"+scrollY+":"+document.querySelector("main")?.scrollTop`))
				detach()
				last += fmt.Sprint(state, err)
				active = err == nil && state == "visible:1234:555"
			}
			if total == 2 && first && active {
				break
			}
			if time.Now().After(until) {
				t.Fatalf("%s expected two tabs, second active at 1234px with the pane at 555px, got %s", mode, last)
			}
		}
		after, err := captureClient(pickerWindow())
		must(err)
		if before.placement.normal != after.placement.normal {
			t.Fatalf("%s picker bounds changed from %v to %v", mode, before.placement.normal, after.placement.normal)
		}
		t.Log(mode, last, after.placement.normal)
	}
	must(a.SetPickerOpen(false))
	must(a.ResetPickerEnvironment())
	must(a.SetPickerOpen(true))
	if pages, err := a.PickerPages(); err == nil || len(pages) != 0 {
		t.Fatal("reset reopened old tabs", pages)
	}
}
