package element

import (
	"encoding/base64"
	"encoding/json"
	"testing"

	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
)

func TestOfflineAndLegacyReplay(t *testing.T) {
	ctx := session(t)
	if _, err := chromedp.Call(ctx, network.EmulateNetworkConditionsByRule, network.EmulateNetworkConditionsByRuleParams{
		MatchedNetworkConditions: []*network.Conditions{{Offline: true, DownloadThroughput: -1, UploadThroughput: -1}},
	}); err != nil {
		t.Fatal(err)
	}
	// Original v2 shape from 3570916, with an empty host path.
	var legacy Spec
	if err := json.Unmarshal([]byte(`{"version":2,"generator":{"source":"devtools-recorder","revision":"ce43d32f95704058b19f2a15bc27464838851d38","adapterVersion":1},"intent":"appear","page":{"path":"/"},"contextPath":[],"scope":[],"identity":{"tag":"a","role":"link","label":"详情"},"primary":{"kind":"css","segments":["a"]},"fallbacks":[]}`), &legacy); err != nil {
		t.Fatal(err)
	}
	legacy.Page.Origin = eval[string](t, ctx, "location.origin")
	if _, err := Wait(ctx, ctx, &legacy, "appear"); err != nil {
		t.Fatal(err)
	}
	fresh := pick(t, ctx, "a", "appear")
	if _, err := Wait(ctx, ctx, fresh, "appear"); err != nil {
		t.Fatal(err)
	}
}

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
	w, err = open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err = w.load(ctx, bundle+"\n;delete globalThis.recorderBindings"); err != nil {
		t.Fatal(err)
	}
	var limited bool
	if err = w.call(ctx, "", `function(){return !recorder.generate(document.querySelector('a')).some(r=>r.kind==='aria')}`, nil, &limited); err != nil || !limited {
		t.Fatal("unavailable ARIA", err)
	}
	for _, rule := range rules {
		if rule.Kind != "aria" {
			continue
		}
		only := *spec
		only.Primary = rule
		only.Fallbacks = []Rule{}
		if r, err := w.resolve(ctx, &only, "probe"); err != nil || r.Code != "ARIA_UNAVAILABLE" {
			t.Fatal(r, err)
		}
	}
	w.release(ctx)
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
