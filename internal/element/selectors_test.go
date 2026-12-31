package element

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image/png"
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
	check(t, ctx, `(query.value="Preview",query.style.background="repeating-linear-gradient(90deg,red 0 3px,lime 3px 6px)",true)`)
	report, err = TestTarget(ctx, input, "appear", true)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := base64.StdEncoding.DecodeString(report.Preview)
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	var red, green, outline int
	for y := range img.Bounds().Dy() {
		for x := range img.Bounds().Dx() {
			r, g, b, _ := img.At(x, y).RGBA()
			switch {
			case r > 60000 && g < 5000 && b < 5000:
				red++
			case g > 60000 && r < 5000 && b < 5000:
				green++
			case r == 0 && g == 120*257 && b == 212*257:
				outline++
			}
		}
	}
	if red < 100 || green < 100 || outline < 100 {
		t.Fatal("missing fine stripes or highlight", red, green, outline)
	}
	check(t, ctx, `query.value==="Preview" && document.activeElement!==query && counts.click===0`)
}
