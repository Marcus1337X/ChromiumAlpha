package element

import (
	"context"
	_ "embed"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/Marcus1337X/ChromiumAlpha/internal/browser"
	protocol "github.com/chromedp/cdproto/browser"
	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/chromedp"
)

//go:embed testdata.html
var fixture string

func session(t *testing.T) context.Context {
	t.Helper()
	exe := os.Getenv("CHROME_TEST_EXE")
	if exe == "" {
		t.Skip("requires Chrome for Testing")
	}
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(fixture))
	}))
	t.Cleanup(site.Close)
	m := new(browser.Manager)
	ctx, err := m.Ensure(exe, t.TempDir(), true)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { m.Close() })
	ctx, cancel := context.WithTimeout(ctx, 100*time.Second)
	t.Cleanup(cancel)
	version, err := chromedp.Call(ctx, protocol.GetVersion, cdp.Empty{})
	if err != nil {
		t.Fatal(err)
	}
	t.Log(version.Product, version.ProtocolVersion)
	if err := chromedp.Do(ctx, chromedp.Navigate(site.URL)); err != nil {
		t.Fatal(err)
	}
	return ctx
}

func eval[T any](t *testing.T, ctx context.Context, js string) T {
	t.Helper()
	result, err := chromedp.Run(ctx, chromedp.Evaluate[T](js))
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func selectAt(t *testing.T, ctx context.Context, sel string) func() {
	t.Helper()
	encoded, _ := json.Marshal(sel)
	xy := eval[[]float64](t, ctx, "(()=>{const r=document.querySelector("+string(encoded)+").getBoundingClientRect();return [r.x+r.width/2,r.y+r.height/2]})()")
	return func() {
		if err := chromedp.Do(ctx, chromedp.MouseEvent(chromedp.MouseMoved, xy[0], xy[1]), chromedp.MouseClickXY(xy[0], xy[1])); err != nil {
			t.Fatal(err)
		}
	}
}

func TestRecorderBridge(t *testing.T) {
	ctx, cancel := context.WithTimeout(session(t), 12*time.Second)
	defer cancel()
	w, err := enter(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer w.release(ctx)
	id, err := w.inspect(ctx, selectAt(t, ctx, "circle"))
	if err != nil {
		t.Fatal(err)
	}
	obj, err := w.object(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if err := w.load(ctx, bundle); err != nil {
		t.Fatal(err)
	}
	var rules json.RawMessage
	err = w.call(ctx, obj, `function(){const node=this.closest('button');const rules=recorder.generate(node).slice(0,2);return rules.filter(r=>r.kind==='xpath'?document.evaluate(r.segments[0],document,null,9,null).singleNodeValue===node:document.querySelector(r.segments[0])===node)}`, nil, &rules)
	if err != nil {
		t.Fatal(err)
	}
	t.Log("Recorder fixture", string(rules))
	if !eval[bool](t, ctx, "Object.values(counts).every(n=>n===0)") {
		t.Fatal("inspect leaked events")
	}
	if err := chromedp.Do(ctx, chromedp.Reload()); err != nil {
		t.Fatal(err)
	}
	next, err := enter(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer next.release(ctx)
	var ok bool
	err = next.call(ctx, "", `function(rules){const node=document.querySelector('button');return rules.length===2 && rules.every(r=>r.kind==='xpath'?document.evaluate(r.segments[0],document,null,9,null).singleNodeValue===node:document.querySelector(r.segments[0])===node)}`, rules, &ok)
	if err != nil || !ok {
		t.Fatal("reload", err, ok)
	}
}
