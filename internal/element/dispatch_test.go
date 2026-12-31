package element

import (
	"context"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

func TestLostAcknowledgement(t *testing.T) {
	ctx := session(t)
	button := pick(t, ctx, "circle", "click")
	p, err := prepare(ctx, button)
	if err != nil {
		t.Fatal(err)
	}
	pt := p.point
	p.route.close()
	attempts := 0
	// Deliver the real click, then close the CDP session before returning to the caller.
	err = dispatch(ctx, func() error {
		attempts++
		if err := chromedp.Do(ctx, chromedp.MouseClickXY(pt.X, pt.Y)); err != nil {
			t.Fatal(err)
		}
		check(t, ctx, "counts.submit===1 && counts.click===1")
		if err := chromedp.Cancel(ctx); err != nil {
			t.Fatal(err)
		}
		return context.Canceled
	})
	if err != uncertain || attempts != 1 {
		t.Fatal("lost acknowledgement", attempts, err)
	}
}

func TestPointerModes(t *testing.T) {
	ctx := session(t)
	check(t, ctx, `(()=>{window.hit={doubleClick:0,rightClick:0,hover:0};const n=document.querySelector('tr button');for(const [kind,key] of [['dblclick','doubleClick'],['contextmenu','rightClick'],['mousemove','hover']])n.addEventListener(kind,e=>{e.preventDefault();hit[key]++});return true})()`)
	for _, kind := range []string{"hover", "doubleClick", "rightClick"} {
		s := pick(t, ctx, "tr button", kind)
		check(t, ctx, "(hit."+kind+"=0,true)")
		if err := Execute(ctx, s, ""); err != nil {
			t.Fatal(kind, err)
		}
		if kind == "hover" {
			check(t, ctx, `hit.hover>0 && document.querySelector('tr button').matches(':hover') && counts.A102===0`)
		} else {
			check(t, ctx, "hit."+kind+"===1 && counts.A102===0")
		}
	}
}

func TestMovingTargetAndWheel(t *testing.T) {
	ctx := session(t)
	check(t, ctx, `(()=>{
 const b=document.createElement("button");b.id="moving";b.textContent="Moving"
 b.style.cssText="position:fixed;right:20px;bottom:24px;z-index:99"
 document.body.append(b)
 return true})()`)
	button := pick(t, ctx, "#moving", "click")
	check(t, ctx, `(()=>{
 window.moves=[];window.taps=0;window.deltas=[]
 moving.onclick=()=>taps++
 addEventListener("mousemove",e=>{moves.push([e.clientX,e.clientY]);if(moves.length===1)moving.style.right="180px"})
 addEventListener("wheel",e=>{deltas.push(e.deltaY);e.preventDefault()},{passive:false})
 return true})()`)
	if err := Execute(ctx, button, ""); err != nil {
		t.Fatal(err)
	}
	check(t, ctx, `taps===1 && new Set(moves.map(p=>p.join())).size>3 && moving.matches(":hover")`)
	for _, d := range []float64{243, -86} {
		if err := Wheel(ctx, d); err != nil {
			t.Fatal(err)
		}
	}
	for until := time.Now().Add(time.Second); time.Now().Before(until) && eval[int](t, ctx, "deltas.length") < 2; {
		time.Sleep(10 * time.Millisecond)
	}
	check(t, ctx, `deltas.join()==="243,-86"`)
}
