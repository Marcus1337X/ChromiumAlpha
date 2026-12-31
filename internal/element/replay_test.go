package element

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
)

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

func run(t *testing.T, ctx context.Context, s *Spec, text string) {
	t.Helper()
	if s.Intent == "click" && testing.Verbose() {
		w, err := open(ctx)
		if err != nil {
			t.Fatal(err)
		}
		r, err := w.resolve(ctx, s, "probe")
		w.release(ctx)
		t.Log("fixture click", r.X, r.Y, r.Readiness, err)
	}
	if _, err := Execute(ctx, ctx, s, s.Intent, text); err != nil {
		t.Fatalf("run %s: %v", s.Intent, err)
	}
	if s.Intent == "click" && testing.Verbose() {
		t.Log(eval[string](t, ctx, "JSON.stringify(counts)"))
	}
}
func assertPage(t *testing.T, ctx context.Context, js string) {
	t.Helper()
	if !eval[bool](t, ctx, js) {
		t.Fatal(js)
	}
}
func reload(t *testing.T, ctx context.Context) {
	t.Helper()
	if err := chromedp.Do(ctx, chromedp.Reload()); err != nil {
		t.Fatal(err)
	}
}

func TestSearch(t *testing.T) {
	ctx := session(t)
	assertPage(t, ctx, `(query.value="DO_NOT_CAPTURE",true)`)
	field := pick(t, ctx, "label", "input")
	clear := pick(t, ctx, "input", "clear")
	button := pick(t, ctx, "circle", "click")
	caption := pick(t, ctx, "button span", "click")
	if button.Name != caption.Name || button.Primary.Segments[0] != caption.Primary.Segments[0] {
		t.Fatal("different targets")
	}
	pick(t, ctx, "a", "click")
	if r, err := Probe(ctx, field, "input"); err != nil || r.Count != 1 || r.Readiness != "OK" {
		t.Fatal(r, err)
	}
	assertPage(t, ctx, `!location.hash && document.activeElement!==query && query.value==="DO_NOT_CAPTURE" && Object.values(counts).every(n=>n===0)`)
	run(t, ctx, clear, "")
	assertPage(t, ctx, `query.value===""`)
	run(t, ctx, button, "")
	result := pick(t, ctx, "output", "appear")
	gone := pick(t, ctx, "output", "gone")
	assertPage(t, ctx, `(document.querySelector("output").hidden=true,true)`)
	run(t, ctx, result, "")
	assertPage(t, ctx, `(setTimeout(()=>document.querySelector("output").remove(),300),true)`)
	start := time.Now()
	run(t, ctx, gone, "")
	if time.Since(start) < 150*time.Millisecond {
		t.Fatal("hidden counted as gone")
	}
	text := "中文 [a] ' \" \\"
	literal, _ := json.Marshal(text)
	for i := 0; i < 20; i++ {
		reload(t, ctx)
		assertPage(t, ctx, `(query.className="fresh",query.id="newId",document.querySelector('label').htmlFor="newId",true)`)
		run(t, ctx, field, text)
		rule := *button
		if i%2 == 1 {
			rule.Primary = button.Fallbacks[0]
		}
		rule.Fallbacks = []Rule{}
		run(t, ctx, &rule, "")
		run(t, ctx, result, "")
		assertPage(t, ctx, "newId.value==="+string(literal)+" && counts.submit===1 && counts.click===1 && !counts.A101 && !counts.A102")
	}
	t.Log("20 reloads, alternating CSS/XPath, one submission per iteration")
}

func TestScopeAndConflicts(t *testing.T) {
	ctx := session(t)
	row := pick(t, ctx, "tr:last-child button", "click")
	assertPage(t, ctx, `(document.querySelector('tbody').append(document.querySelector('tr')),true)`)
	run(t, ctx, row, "")
	assertPage(t, ctx, `counts.A102===1 && counts.A101===0`)
	assertPage(t, ctx, `(document.querySelector('tr').remove(),true)`)
	if r, err := Probe(ctx, row, "click"); err == nil || r.Code != "SCOPE_MISSING" {
		t.Fatal(r, err)
	}
	assertPage(t, ctx, `(document.querySelector('form').insertAdjacentHTML("afterend","<button>重复</button><button>重复</button>"),true)`)
	if _, err := Pick(ctx, "click", selectAt(t, ctx, "body>button"), func() {}); err == nil || err.Error() != reason("AMBIGUOUS").Error() {
		t.Fatal(err)
	}
	button := pick(t, ctx, "circle", "click")
	assertPage(t, ctx, `(document.querySelector('form button').removeAttribute("data-testid"),true)`)
	run(t, ctx, button, "")
	assertPage(t, ctx, `(document.querySelector('form').insertAdjacentHTML("beforeend","<button data-testid=search>其他</button>"),true)`)
	if _, err := Execute(ctx, ctx, button, "click", ""); err == nil || err.Error() != reason("IDENTITY_CONFLICT").Error() {
		t.Fatal(err)
	}
	assertPage(t, ctx, `counts.A101===0 && counts.click===2 && counts.submit===1`)
}

func TestCancel(t *testing.T) {
	ctx := session(t)
	for i := 0; i < 50; i++ {
		c, cancel := context.WithTimeout(ctx, 3*time.Second)
		_, err := Pick(c, "click", cancel, func() {})
		cancel()
		if err == nil {
			t.Fatal("cancel saved target")
		}
	}
	c, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	_, err := Pick(c, "click", func() {
		if _, err := chromedp.Call(ctx, input.DispatchKeyEvent, input.DispatchKeyEventParams{Type: "rawKeyDown", Key: "Escape", Code: "Escape", WindowsVirtualKeyCode: 27}); err != nil {
			t.Fatal(err)
		}
	}, func() {})
	if err == nil || c.Err() != nil {
		t.Fatal("escape", err)
	}
	run(t, ctx, pick(t, ctx, "circle", "click"), "")
	assertPage(t, ctx, "counts.click===1 && counts.submit===1")
}
