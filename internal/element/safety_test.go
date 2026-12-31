package element

import (
	"context"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

func TestReadiness(t *testing.T) {
	ctx := session(t)
	btn := pick(t, ctx, "circle", "click")
	field := pick(t, ctx, "input", "input")
	assertPage(t, ctx, `(query.readOnly=true,true)`)
	if r, err := Probe(ctx, field, "input"); err != nil || r.Readiness != "NOT_READY" {
		t.Fatal(r, err)
	}
	assertPage(t, ctx, `(query.readOnly=false,query.onfocus=()=>{const clone=query.cloneNode();query.replaceWith(clone);clone.focus()},true)`)
	if _, err := Execute(ctx, ctx, field, "input", "wrong"); err == nil {
		t.Fatal("input accepted replacement")
	}
	assertPage(t, ctx, `!query.value`)
	assertPage(t, ctx, `(()=>{
 const b=document.querySelector('form button')
 b.disabled=true
 document.body.style.zoom=1.25
 document.body.style.paddingTop='150vh'
 setTimeout(()=>{b.disabled=false;b.style.marginLeft='15px'},300)
 return true})()`)
	run(t, ctx, btn, "")
	assertPage(t, ctx, `counts.submit===1 && counts.click===1`)
	assertPage(t, ctx, `(document.body.insertAdjacentHTML("beforeend",'<div style="position:fixed;inset:0;z-index:99;background:white"></div>'),true)`)
	if r, err := Probe(ctx, btn, "click"); err != nil || r.Readiness != "BLOCKED" {
		t.Fatal(r, err)
	}
	if _, err := Execute(ctx, ctx, btn, "click", ""); err == nil {
		t.Fatal("blocked click")
	}
	assertPage(t, ctx, `counts.submit===1 && counts.click===1`)
}

func TestDocument(t *testing.T) {
	ctx := session(t)
	c, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	_, err := Pick(c, "click", func() { reload(t, ctx) }, func() {})
	if err == nil || c.Err() != nil {
		t.Fatal("accepted navigation", err)
	}
	assertPage(t, ctx, `(document.body.insertAdjacentHTML('beforeend','<iframe></iframe><div id=host></div>'),host.attachShadow({mode:'open'}).innerHTML='<button>inside</button>',true)`)
	w, err := open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer w.release(ctx)
	for _, expr := range []string{"document.querySelector('iframe')", "document.getElementById(\u0027host\u0027).shadowRoot.querySelector('button')"} {
		var report Report
		if err := w.call(ctx, "", "function(){return locator.pick("+expr+",'click')}", nil, &report); err != nil || report.Code != "CONTEXT_UNSUPPORTED" {
			t.Fatal(report, err)
		}
	}
	assertPage(t, ctx, `typeof window.recorder==="undefined" && typeof window.locator==="undefined"`)
	link := pick(t, ctx, "a", "click")
	link.Version++
	if link.Validate("click") == nil {
		t.Fatal("unknown version")
	}
	link.Version--
	link.Primary.Segments = append(link.Primary.Segments, "button")
	if link.Validate("click") == nil {
		t.Fatal("multi path")
	}
	link.Primary.Kind = "unknown"
	link.Primary.Segments = []string{"a"}
	if link.Validate("click") == nil {
		t.Fatal("unknown rule")
	}
	assertPage(t, ctx, `(document.querySelector("a").setAttribute("data-testid","中文['a']\\b"),true)`)
	saved := pick(t, ctx, "a", "click")
	run(t, ctx, saved, "")
	assertPage(t, ctx, `location.hash==="#unexpected" && counts.click===1`)
}

func TestLost(t *testing.T) {
	ctx := session(t)
	link := pick(t, ctx, "a", "gone")
	if err := chromedp.Cancel(ctx); err != nil {
		t.Log(err)
	}
	if _, err := Execute(ctx, ctx, link, "gone", ""); err == nil {
		t.Fatal("disconnect counted as removal")
	}
}
