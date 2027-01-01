package element

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func TestClickIntentAndLabelInput(t *testing.T) {
	t.Run("button icon resolves to button and submits once", func(t *testing.T) {
		ctx := session(t)
		icon := pick(t, ctx, "circle", "click")
		button := pick(t, ctx, "span", "click")
		if button.Identity.Tag != "button" {
			t.Fatalf("button text was not resolved to its button: %+v", button.Identity)
		}
		if icon.Identity.Tag != "button" || eval[int](t, ctx, "counts.click") != 0 {
			t.Fatalf("button icon was not resolved without activation: %+v", icon.Identity)
		}
		if err := Execute(ctx, button, ""); err != nil {
			t.Fatal(err)
		}
		check(t, ctx, "counts.click===1 && counts.submit===1")
	})

	t.Run("label resolves to associated input", func(t *testing.T) {
		ctx := session(t)
		field := pick(t, ctx, "label", "input")
		if field.Identity.Tag != "input" {
			t.Fatalf("label was not resolved to its associated input: %+v", field.Identity)
		}
		if r, err := Probe(ctx, field, "input"); err != nil || r.Readiness != "OK" {
			t.Fatal(r, err)
		}
		check(t, ctx, `document.activeElement!==query && query.value===""`)
		if err := Execute(ctx, field, "alpha"); err != nil {
			t.Fatal(err)
		}
		check(t, ctx, `query.value==="alpha" && document.activeElement===query && counts.click===0 && counts.submit===0`)
	})
}

func TestClickKeepsBusinessRowScope(t *testing.T) {
	ctx := session(t)
	button := pick(t, ctx, "tr:last-child button", "click")
	check(t, ctx, `(document.querySelector('tbody').prepend(document.querySelector('tr:last-child')),true)`)
	if err := Execute(ctx, button, ""); err != nil {
		t.Fatal(err)
	}
	check(t, ctx, "counts.A102===1 && counts.A101===0")
}

func TestClickWaitsForReadinessAndRejectsCoveredTarget(t *testing.T) {
	ctx := session(t)
	button := pick(t, ctx, "form button", "click")
	check(t, ctx, `(()=>{const b=document.querySelector('form button');b.disabled=true;setTimeout(()=>{b.disabled=false;b.animate([{transform:'translateX(30px)'},{transform:'none'}],200)},5500);return true})()`)
	if err := Execute(ctx, button, ""); err != nil {
		t.Fatal("button did not become ready", err)
	}
	check(t, ctx, "counts.submit===1")
	check(t, ctx, `(document.body.insertAdjacentHTML('beforeend','<div style="position:fixed;inset:0;z-index:99999;background:#fff"></div>'),true)`)
	blocked, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if err := Execute(blocked, button, ""); err == nil {
		t.Fatal("covered target was activated")
	}
	check(t, ctx, "counts.submit===1 && counts.click===1")
}

func TestClickAfterNestedScrollAndScale(t *testing.T) {
	ctx := session(t)
	check(t, ctx, `(document.body.insertAdjacentHTML('beforeend','<div id="scrollbox" style="height:140px;overflow:auto;zoom:1.25"><button id="nested-target" data-testid="nested-target">内部目标</button><div style="height:420px"></div></div>'),true)`)
	button := pick(t, ctx, "#nested-target", "click")
	check(t, ctx, `(document.querySelector('#nested-target').onclick=()=>window.correct=true,document.querySelector('#scrollbox').scrollTop=300,true)`)
	if err := Execute(ctx, button, ""); err != nil {
		t.Fatal("target did not recover after scrolling", err)
	}
	check(t, ctx, `window.correct===true && counts.click===1 && counts.submit===0`)
}

func TestScrollIntentAndDrag(t *testing.T) {
	ctx := session(t)
	check(t, ctx, `(()=>{document.body.insertAdjacentHTML('beforeend','<div id="scrollbox" data-testid="scrollbox" style="height:100px;overflow:auto"><div style="height:400px">滚动区域</div></div><div id="drag-source" data-testid="drag-source" draggable="true">拖动</div><div id="drop-target" data-testid="drop-target">放置</div>');window.dragCounts={start:0,drop:0};const s=document.querySelector('#drag-source'),d=document.querySelector('#drop-target');s.addEventListener('dragstart',e=>{dragCounts.start++;e.dataTransfer.setData('text/plain','fixture')});d.addEventListener('dragover',e=>e.preventDefault());d.addEventListener('drop',e=>{e.preventDefault();dragCounts.drop++});return true})()`)
	scroll := pick(t, ctx, "#scrollbox", "scrollDown")
	t.Run("wheel", func(t *testing.T) {
		if err := Execute(ctx, scroll, "120"); err != nil {
			t.Fatal("scroll", err)
		}
		for until := time.Now().Add(time.Second); time.Now().Before(until) && !eval[bool](t, ctx, "scrollbox.scrollTop>=120"); {
			time.Sleep(25 * time.Millisecond)
		}
		check(t, ctx, `document.querySelector('#scrollbox').scrollTop>=120`)
	})
	source := pick(t, ctx, "#drag-source", "dragStart")
	destination := pick(t, ctx, "#drop-target", "dragEnd")
	if err := Drag(ctx, source, destination); err != nil {
		t.Fatal("drag", err)
	}
	check(t, ctx, `dragCounts.start===1 && dragCounts.drop===1`)
}

func TestInputRejectsReadOnlyAndFocusReplacement(t *testing.T) {
	ctx := session(t)
	field := pick(t, ctx, "input", "input")
	check(t, ctx, `(query.readOnly=true,true)`)
	readOnly, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if err := Execute(readOnly, field, "must-not-write"); err == nil {
		t.Fatal("read-only field accepted input")
	}
	check(t, ctx, `query.value==="" && counts.submit===0`)
	check(t, ctx, `(query.readOnly=false,query.addEventListener('focus',()=>{const replacement=document.createElement('input');replacement.id='replacement';replacement.name='replacement';query.replaceWith(replacement)},{once:true}),true)`)
	if err := Execute(ctx, field, "must-not-write"); err == nil {
		t.Fatal("input continued after focus moved to another control")
	}
	check(t, ctx, `!document.querySelector('#query') && document.getElementById('replacement').value==="" && counts.submit===0`)
}

func TestRepeatedSearchFlow(t *testing.T) {
	ctx := session(t)
	field := pick(t, ctx, "input", "input")
	clear := pick(t, ctx, "input", "clear")
	button := pick(t, ctx, "form button", "click")
	for i := 0; i < 20; i++ {
		if err := Execute(ctx, clear, ""); err != nil {
			t.Fatalf("iteration %d clear: %v", i, err)
		}
		check(t, ctx, fmt.Sprintf("query.value===\"\" && counts.submit===%d", i))
		if err := Execute(ctx, field, fmt.Sprintf("query-%02d", i)); err != nil {
			t.Fatalf("iteration %d input: %v", i, err)
		}
		check(t, ctx, fmt.Sprintf("query.value===\"query-%02d\" && counts.submit===%d", i, i))
		if err := Execute(ctx, button, ""); err != nil {
			t.Fatalf("iteration %d click: %v", i, err)
		}
		check(t, ctx, fmt.Sprintf("query.value===\"query-%02d\" && counts.submit===%d", i, i+1))
	}
	check(t, ctx, "counts.submit===20 && counts.click===20 && document.querySelectorAll('output').length===20")
	t.Log("20 input, clear and submit cycles, each submitted once")
}
