package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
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
	must(chromedp.Do(root, chromedp.Navigate(site.URL)))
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
	label, _ := windows.UTF16PtrFromString("取消")
	class, _ := windows.UTF16PtrFromString("BUTTON")
	findCancel := func() uintptr {
		var hwnd uintptr
		for {
			hwnd, _, _ = findWindow.Call(0, hwnd, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(label)))
			if hwnd == 0 {
				return 0
			}
			var pid uint32
			windows.GetWindowThreadProcessId(windows.HWND(hwnd), &pid)
			if pid == uint32(os.Getpid()) && windows.IsWindowVisible(windows.HWND(hwnd)) {
				return hwnd
			}
		}
	}
	a.emit = func(name string, v any) {
		if name != "element-phase" || v.(map[string]string)["phase"] != "picking" {
			return
		}
		button := findCancel()
		if button == 0 {
			a.CancelElement("cancel")
			t.Error("no visible cancel button")
			return
		}
		post := user32.NewProc("PostMessageW")
		for _, message := range []uintptr{0x201, 0x202} {
			if ok, _, err := post.Call(button, message, 0, 0x00050005); ok == 0 {
				a.CancelElement("cancel")
				t.Error(err)
			}
		}
	}
	_, err = a.ElementTask("cancel", `{"name":"元素出现"}`, false, id)
	if err == nil || err.Error() != "已取消拾取，原目标已保留" || findCancel() != 0 || !a.PickerOpen() || !slices.Equal(shown, []bool{false, true, false, true, false, true}) {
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
	owner := pickerWindow(uint32(chrome.Process().Pid))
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
