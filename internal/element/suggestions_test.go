package element

import (
	"strings"
	"testing"
)

// TestSuggestionsRankAndNeverReplace verifies the labeled recovery sample used
// for manual re-picking. Suggestions report evidence only. Wait must still fail
// while the saved selector is broken, and no page event may be sent.
func TestSuggestionsRankAndNeverReplace(t *testing.T) {
	ctx := session(t)
	check(t, ctx, `(document.body.insertAdjacentHTML('beforeend', '<button id="saved-target" type="button" data-testid="anchor-key" name="save" aria-label="Save record"></button>'), true)`)
	spec := pick(t, ctx, "#saved-target", "appear")
	check(t, ctx, `(document.querySelector('#saved-target').remove(),document.body.insertAdjacentHTML('beforeend', '<section id="labeled-sample"><button type="button" data-testid="anchor-key" name="save" aria-label="Save record">exact evidence</button><button type="button" name="save" aria-label="Save record">two evidence visible</button><button type="button" name="save" aria-label="Save record" hidden>two evidence hidden</button><button type="button" aria-label="Save record">one evidence</button><button type="button" data-testid="different-key" name="save" aria-label="Save record">conflicting key</button><button type="button" name="different-name" aria-label="Save record">conflicting name</button><button type="button" name="save" aria-label="Different record">conflicting label</button></section>'), window.suggestionClicks=0, document.addEventListener('click', e=>{if(e.target.closest('#labeled-sample')) window.suggestionClicks++}), true)`)
	spec.Primary = Rule{Kind: "css", Segments: []string{"#intentionally-missing"}}
	spec.Fallbacks = []Rule{}

	report, err := Probe(ctx, spec, "appear")
	if err == nil || report.Code != "IDENTITY_CONFLICT" {
		t.Fatalf("broken exact rule should remain an error, report=%+v err=%v", report, err)
	}
	if len(report.Suggestions) != 3 {
		t.Fatalf("suggestions must be capped at three: %+v", report.Suggestions)
	}
	if got := strings.Join(report.Suggestions[0].Evidence, ","); got != "标识,名称,标签" {
		t.Fatalf("three-evidence candidate should rank first, got %q", got)
	}
	if got := strings.Join(report.Suggestions[1].Evidence, ","); got != "名称,标签" {
		t.Fatalf("visible two-evidence candidate should rank second, got %q", got)
	}
	if report.Suggestions[2].Position != "已隐藏" {
		t.Fatalf("equal evidence should prefer visible candidate before hidden candidate, got %+v", report.Suggestions[2])
	}
	for _, item := range report.Suggestions {
		if len(item.Evidence) == 1 {
			t.Fatalf("lower evidence must not outrank two-evidence candidates: %+v", report.Suggestions)
		}
	}
	// Check replay while the ranked suggestions are still present. Removing
	// them first would only test the timeout for an empty result.
	if _, err := Wait(ctx, ctx, spec, "appear"); err == nil || err.Error() != reason("IDENTITY_CONFLICT").Error() {
		t.Fatalf("expected identity conflict instead of automatic replacement: %v", err)
	}
	check(t, ctx, `(document.querySelectorAll('#labeled-sample [name]').forEach(n=>n.remove()),true)`)
	labelOnly := *spec
	labelOnly.Identity.Key = ""
	labelOnly.Identity.Name = ""
	labelReport, labelErr := Probe(ctx, &labelOnly, "appear")
	if labelErr == nil || len(labelReport.Suggestions) != 1 || strings.Join(labelReport.Suggestions[0].Evidence, ",") != "标签" {
		t.Fatalf("one-evidence sample should rank below the two-evidence group, report=%+v err=%v", labelReport, labelErr)
	}

	if got := eval[int](t, ctx, "window.suggestionClicks"); got != 0 {
		t.Fatalf("suggestion handling emitted %d clicks", got)
	}
	check(t, ctx, `document.querySelector('#saved-target')===null`)
}
