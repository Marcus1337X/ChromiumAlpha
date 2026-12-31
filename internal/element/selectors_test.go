package element

import (
	"encoding/base64"
	"testing"

	"github.com/chromedp/chromedp"
)

func TestIndependentRules(t *testing.T) {
	ctx := session(t)
	spec := pick(t, ctx, "a", "appear")
	w, err := open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var rules []Rule
	if err := w.load(ctx, bundle); err != nil {
		t.Fatal(err)
	}
	if err := w.call(ctx, "", "function(){return recorder.generate(document.querySelector('a'))}", nil, &rules); err != nil {
		t.Fatal(err)
	}
	w.release(ctx)
	if err := chromedp.Do(ctx, chromedp.Reload()); err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, rule := range rules {
		if seen[rule.Kind] {
			continue
		}
		only := *spec
		only.Primary = rule
		only.Fallbacks = []Rule{}
		if _, err := Wait(ctx, ctx, &only, "appear"); err != nil {
			t.Fatalf("replaying %s: %v", rule.Kind, err)
		}
		seen[rule.Kind] = true
	}
	for _, kind := range []string{"css", "xpath", "aria", "text", "pierce"} {
		if !seen[kind] {
			t.Error("missing generated rule", kind)
		}
	}
	t.Log("independently replayed", seen)
	bad := *spec
	bad.Primary = Rule{Kind: "css", Segments: []string{"#no-such-link"}}
	bad.Fallbacks = []Rule{}
	report, err := Probe(ctx, &bad, "appear")
	if err == nil || len(report.Suggestions) != 1 {
		t.Fatal("expected a suggestion only", report, err)
	}
	if _, err := Wait(ctx, ctx, &bad, "appear"); err == nil {
		t.Fatal("auto accepted suggestion")
	}
	input := pick(t, ctx, "input", "appear")
	check(t, ctx, `(query.value="DO_NOT_CAPTURE",true)`)
	report, err = TestTarget(ctx, input, "appear", true)
	if err != nil {
		t.Fatal(err)
	}
	png, err := base64.StdEncoding.DecodeString(report.Preview)
	if err != nil || len(png) < 8 || string(png[1:4]) != "PNG" {
		t.Fatal("preview", err)
	}
	check(t, ctx, `query.value==="DO_NOT_CAPTURE" && document.activeElement!==query && counts.click===0`)
}
