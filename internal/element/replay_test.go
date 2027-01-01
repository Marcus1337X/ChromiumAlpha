package element

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/cdproto/performance"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
)

func TestSensitiveValues(t *testing.T) {
	ctx := session(t)
	var logs bytes.Buffer
	previous := slog.Default()
	defer slog.SetDefault(previous)
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	check(t, ctx, `(document.cookie='private=DO_NOT_CAPTURE',query.type='password',query.value='DO_NOT_CAPTURE',true)`)
	field, err := Pick(ctx, "input", selectAt(t, ctx, "label"), func() {})
	if err != nil {
		t.Fatal(err)
	}
	if err := Execute(ctx, field, "SENSITIVE_TYPED_VALUE"); err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(field)
	if err != nil {
		t.Fatal(err)
	}
	for _, marker := range []string{"DO_NOT_CAPTURE", "SENSITIVE_TYPED_VALUE", "<form", "outerHTML", "backendNodeId", "objectId", "sessionId"} {
		if bytes.Contains(raw, []byte(marker)) || strings.Contains(logs.String(), marker) {
			t.Fatal("unexpected private data in diagnostics or spec")
		}
	}
}

func pick(t *testing.T, ctx context.Context, selector, intent string) *Spec {
	t.Helper()
	c, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	spec, err := Pick(c, intent, selectAt(t, ctx, selector), func() {})
	if err != nil {
		t.Fatalf("pick %s: %v", selector, err)
	}
	data, err := json.Marshal(spec)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"nodeId", "objectId", "sessionId", "backendNodeId", "Cookie", "DO_NOT_CAPTURE", "outerHTML", "password"} {
		if strings.Contains(string(data), secret) {
			t.Fatal("sensitive data", secret)
		}
	}
	var saved Spec
	if err = json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	return &saved
}

func check(t *testing.T, ctx context.Context, expr string) {
	t.Helper()
	if !eval[bool](t, ctx, expr) {
		t.Fatal(expr)
	}
}

func TestWait(t *testing.T) {
	ctx := session(t)
	check(t, ctx, `(query.value="DO_NOT_CAPTURE",true)`)
	field := pick(t, ctx, "input", "appear")
	link := pick(t, ctx, "a", "gone")
	if r, err := Probe(ctx, field, "appear"); err != nil || r.Count != 1 || !r.Visible {
		t.Fatal(r, err)
	}
	check(t, ctx, `!location.hash && document.activeElement!==query && query.value==="DO_NOT_CAPTURE" && Object.values(counts).every(n=>n===0)`)
	check(t, ctx, `(document.querySelector('a').hidden=true,true)`)
	if r, err := Probe(ctx, link, "gone"); err != nil || r.Count != 1 || r.Visible {
		t.Fatal(r, err)
	}
	missing := bundle
	bundle = ""
	t.Cleanup(func() { bundle = missing })
	if _, err := Pick(ctx, "appear", func() { t.Fatal("entered inspect without Recorder") }, func() {}); err != unavailable {
		t.Fatal(err)
	}
	if _, err := Wait(ctx, ctx, field, "appear"); err != nil {
		t.Fatal("replay without Recorder", err)
	}
	bundle = missing
	check(t, ctx, `(setTimeout(()=>document.querySelector('a').remove(),350),true)`)
	start := time.Now()
	if note, err := Wait(ctx, ctx, link, "gone"); err != nil || note != "" || time.Since(start) < 150*time.Millisecond {
		t.Fatal("removal", note, err)
	}
	if note, err := Wait(ctx, ctx, link, "gone"); err != nil || note != "初始未出现" {
		t.Fatal("first absence", note, err)
	}
	check(t, ctx, `(query.className="fresh",query.id="newId",document.querySelector('label').htmlFor="newId",true)`)
	if _, err := Wait(ctx, ctx, field, "appear"); err != nil {
		t.Fatal(err)
	}
	check(t, ctx, `(document.querySelector('form button').style.paddingRight="105px",true)`)
	button := pick(t, ctx, "form button", "appear")
	if button.Primary.Kind != "css" || len(button.Fallbacks) == 0 || button.Fallbacks[0].Kind != "xpath" {
		t.Fatal("missing recorder rules")
	}
	for i := 0; i < 20; i++ {
		if err := chromedp.Do(ctx, chromedp.Reload()); err != nil {
			t.Fatal(err)
		}
		check(t, ctx, `(()=>{const b=document.querySelector("form button");b.remove();setTimeout(()=>document.querySelector('form').append(b),80);return true})()`)
		rule := *button
		if i%2 == 1 {
			rule.Primary = button.Fallbacks[0]
		}
		rule.Fallbacks = []Rule{}
		if _, err := Wait(ctx, ctx, &rule, "appear"); err != nil {
			t.Fatal(i, err)
		}
		check(t, ctx, "Object.values(counts).every(n=>n===0)")
	}
	t.Log("20 reloads with delayed insertion, alternating CSS/XPath, no business events")
}

func TestScope(t *testing.T) {
	ctx := session(t)
	row := pick(t, ctx, "tr:last-child button", "appear")
	check(t, ctx, `(document.querySelector('tbody').append(document.querySelector('tr')),true)`)
	if _, err := Wait(ctx, ctx, row, "appear"); err != nil {
		t.Fatal(err)
	}
	if len(row.Scope) != 1 || row.Scope[0].Value != "A102" {
		t.Fatal("wrong scope")
	}
	check(t, ctx, `(document.querySelector('tr').remove(),true)`)
	if r, err := Probe(ctx, row, "appear"); err == nil || r.Code != "SCOPE_MISSING" {
		t.Fatal(r, err)
	}
	check(t, ctx, `(document.querySelector('form').insertAdjacentHTML("afterend","<button>重复</button><button>重复</button>"),true)`)
	draft := pick(t, ctx, "body>button+button", "click")
	if draft.Confidence != "pending" || draft.Validate("click") == nil || Execute(ctx, draft, "") == nil {
		t.Fatal("ambiguous draft became actionable")
	}
	if draft.Position == nil || draft.Position.Index != 2 || draft.Position.Count != 2 {
		t.Fatal("missing ordinal", draft.Position)
	}
	draft.Confidence = "weak"
	if r, err := Probe(ctx, draft, "click"); err != nil || r.Count != 1 {
		t.Fatal(r.Code, err)
	}
	check(t, ctx, `(document.querySelector("body>button").remove(),true)`)
	if r, err := Probe(ctx, draft, "click"); err == nil || r.Code != "COUNT_CHANGED" {
		t.Fatal(r.Code, err)
	}
	check(t, ctx, `(document.querySelector('form button').style.paddingRight="105px",true)`)
	button := pick(t, ctx, "form button", "appear")
	check(t, ctx, `(document.querySelector('form button').removeAttribute("data-testid"),true)`)
	if _, err := Wait(ctx, ctx, button, "appear"); err != nil {
		t.Fatal(err)
	}
	check(t, ctx, `(document.querySelector('form').insertAdjacentHTML("beforeend","<button data-testid=search>其他</button>"),true)`)
	if r, err := Probe(ctx, button, "appear"); err == nil || r.Code != "IDENTITY_CONFLICT" {
		t.Fatal(r, err)
	}
	check(t, ctx, "Object.values(counts).every(n=>n===0)")
}

func TestCancel(t *testing.T) {
	ctx := session(t)
	if _, err := chromedp.Call(ctx, performance.Enable, performance.EnableParams{}); err != nil {
		t.Fatal(err)
	}
	listeners := func() float64 {
		metrics, err := chromedp.Call(ctx, performance.GetMetrics, cdp.Empty{})
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range metrics.Metrics {
			if m.Name == "JSEventListeners" {
				return m.Value
			}
		}
		t.Fatal("missing listener metric")
		return 0
	}
	before := listeners()
	for i := 0; i < 50; i++ {
		sentinel, e := chromedp.Call(ctx, runtime.Evaluate, runtime.EvaluateParams{Expression: "({})", ObjectGroup: group})
		if e != nil || sentinel.Result == nil || sentinel.Result.ObjectID == "" {
			t.Fatal("object group", e)
		}
		c, cancel := context.WithTimeout(ctx, 3*time.Second)
		_, err := Pick(c, "appear", cancel, func() {})
		cancel()
		if err == nil {
			t.Fatal("cancel saved target")
		}
		if _, e = chromedp.Call(ctx, runtime.GetProperties, runtime.GetPropertiesParams{ObjectID: sentinel.Result.ObjectID}); e == nil {
			t.Fatal("retained inspection object", i)
		}
	}
	if after := listeners(); after > before {
		t.Fatal("listener growth", before, after)
	}
	c, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	_, err := Pick(c, "appear", func() {
		if _, err := chromedp.Call(ctx, input.DispatchKeyEvent, input.DispatchKeyEventParams{Type: "rawKeyDown", Key: "Escape", Code: "Escape", WindowsVirtualKeyCode: 27}); err != nil {
			t.Fatal(err)
		}
	}, func() {})
	if err == nil || c.Err() != nil {
		t.Fatal("escape", err)
	}
	pick(t, ctx, "a", "appear")
	// A normal test-page click after cleanup must be delivered exactly once.
	selectAt(t, ctx, "circle")()
	check(t, ctx, "counts.click===1 && counts.submit===1")
}

func TestDocument(t *testing.T) {
	ctx := session(t)
	c, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	_, err := Pick(c, "appear", func() {
		if err := chromedp.Do(ctx, chromedp.Reload()); err != nil {
			t.Fatal(err)
		}
	}, func() {})
	if err == nil || c.Err() != nil {
		t.Fatal("accepted navigation", err)
	}
	check(t, ctx, `(document.body.insertAdjacentHTML('beforeend','<iframe></iframe><div id=host></div>'),host.attachShadow({mode:'open'}).innerHTML='<button>inside</button>',true)`)
	w, err := open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer w.release(ctx)
	if err = w.load(ctx, bundle); err != nil {
		t.Fatal(err)
	}
	for expected, expr := range map[string]string{
		"FRAME_HOST":      "document.querySelector('iframe')",
		"OK":              "document.getElementById('host')",
		"PAGE_BACKGROUND": "document.body",
		"CANVAS_CONTENT":  "document.body.appendChild(document.createElement('canvas'))",
		"CLOSED_SHADOW":   `(()=>{const h=document.createElement('div');document.body.append(h);const root=h.attachShadow({mode:'closed'});root.innerHTML='<button>private</button>';return root.firstChild})()`} {
		var report Report
		if err := w.call(ctx, "", "function(){return locator.pick("+expr+",'appear')}", nil, &report); err != nil || report.Code != expected {
			t.Fatal(report, err)
		}
	}
	check(t, ctx, `typeof window.recorder==="undefined" && typeof window.locator==="undefined"`)
	check(t, ctx, `(document.querySelector("a").setAttribute("data-testid","中文['a']\\b"),true)`)
	link := pick(t, ctx, "a", "gone")
	link.Version++
	if link.Validate("gone") == nil {
		t.Fatal("unknown version")
	}
	link.Version--
	link.Primary.Segments = append(link.Primary.Segments, "button")
	if link.Validate("gone") == nil {
		t.Fatal("multi path")
	}
	link.Primary.Kind = "unknown"
	link.Primary.Segments = []string{"a"}
	if link.Validate("gone") == nil {
		t.Fatal("unknown rule")
	}
	link = pick(t, ctx, "a", "gone")
	if err := chromedp.Cancel(ctx); err != nil {
		t.Log(err)
	}
	if _, err := Wait(ctx, ctx, link, "gone"); err == nil {
		t.Fatal("disconnect counted as removal")
	}
}
