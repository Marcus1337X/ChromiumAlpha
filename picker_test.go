package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/Marcus1337X/ChromiumAlpha/internal/browser"
	"github.com/chromedp/cdproto/target"
	"github.com/chromedp/chromedp"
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
	must(a.OpenPickerEnvironment())
	first := a.pickBrowser.Active()
	must(a.OpenPickerEnvironment())
	if first != a.pickBrowser.Active() || a.manager.Active() != nil {
		t.Fatal("unexpected browser reuse")
	}
	must(chromedp.Do(first, chromedp.Navigate(site.URL)))
	check(first, `(localStorage.fixture="picker",document.cookie="fixture=picker; Max-Age=3600; Path=/",true)`)
	must(a.pickBrowser.Close())
	must(a.OpenPickerEnvironment())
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
	must(a.ResetPickerEnvironment())
	if root != a.pickBrowser.Active() {
		t.Fatal("reset replaced browser")
	}
	check(root, `!!document.querySelector('form[role=search]')`)
	check(tab, `!!document.querySelector('form[role=search]')`)
	must(chromedp.Do(root, chromedp.Navigate(site.URL)))
	check(root, `!localStorage.fixture && !document.cookie`)
	check(workflow, `localStorage.fixture==="workflow"`)
}
