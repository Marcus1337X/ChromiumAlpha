package element

import (
	"context"
	"testing"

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
		check(t, ctx, "hit."+kind+"===1 && counts.A102===0")
	}
}
