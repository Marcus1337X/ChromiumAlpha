package element

import (
	"os/exec"
	"testing"

	"github.com/chromedp/chromedp"
)

// Uses the unmodified RecordingClient packaged with the pinned Chrome build.
// This script is never distributed with, or consulted by, the application.
func TestNativeRecorderComparison(t *testing.T) {
	ctx := session(t)
	native, err := exec.Command("node", "native-recorder.mjs").Output()
	if err != nil || len(native) == 0 {
		t.Fatal("Chrome Recorder resource", err)
	}
	check(t, ctx, `(document.body.insertAdjacentHTML("beforeend","<button>Plain</button>"),true)`)
	w, err := open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer w.release(ctx)
	if err = w.load(ctx, bundle+"\n;"+string(native)+`
 ;globalThis.recorded=[]
 globalThis.addStep=raw=>recorded.push(JSON.parse(raw))
 DevToolsRecorder.startRecording({getAccessibleName,getAccessibleRole})`); err != nil {
		t.Fatal(err)
	}
	defer w.load(ctx, "DevToolsRecorder.stopRecording()")
	for _, sel := range []string{"form button", "body>button", "label", "input", "tr:first-child button", "tr:last-child button"} {
		// Click the button padding so the native client observes the button rather than the SVG.
		xy := eval[[]float64](t, ctx, `(()=>{const b=document.querySelector('`+sel+`').getBoundingClientRect();return [b.left+6,b.top+b.height/2]})()`)
		if err = w.load(ctx, "recorded.length=0"); err != nil {
			t.Fatal(err)
		}
		if err = chromedp.Do(ctx, chromedp.MouseEvent(chromedp.MouseMoved, xy[0], xy[1]), chromedp.MouseClickXY(xy[0], xy[1])); err != nil {
			t.Fatal(err)
		}
		var result struct{ Native, Matched, Missing []string }
		err = w.call(ctx, "", `function(sel){
    const node=document.querySelector(sel)
    const generated=recorder.generate(node)
    const native=[],matched=[],missing=[]
    for(const raw of recorded.find(s=>s.type==='click')?.selectors || []){
      const parts=Array.isArray(raw)?raw:[raw]
      const kind=parts[0].match(/^(aria|text|pierce|xpath)[/]/)?.[1] || 'css'
      const segments=parts.map(p=>kind==='css'?p:p.slice(kind.length+1))
      native.push(kind)
      if(generated.some(r=>r.kind===kind && JSON.stringify(r.segments)===JSON.stringify(segments))) matched.push(kind)
      else missing.push(kind)
    }
    return {Native:native,Matched:matched,Missing:missing}
  }`, sel, &result)
		t.Logf("%s Chrome=%v identical=%v omitted=%v", sel, result.Native, result.Matched, result.Missing)
		if err != nil || len(result.Matched) == 0 {
			t.Fatal("native recording", sel, err)
		}
		for _, kind := range result.Missing {
			if sel != "input" || (kind != "aria" && kind != "text") {
				t.Errorf("unexpected difference %s %s", sel, kind)
			}
		}
	}
}
