package element

import (
	"context"
	"github.com/Marcus1337X/ChromiumAlpha/internal/element/keyboard"
	"testing"
)

func TestKeyboardProgress(t *testing.T) {
	ctx := session(t)
	check(t, ctx, `(()=>{
 window.box=document.body.appendChild(document.createElement("textarea"))
 window.trace=[]
 for(const type of ["keydown","keyup"]) box.addEventListener(type,e=>trace.push(type+e.code))
 box.value="abc";box.focus();box.setSelectionRange(1,2);return true
 })()`)
	commands := make(chan string, 1)
	done, paused := 0, false
	const raw = "aae\u0301👩‍💻🇺🇸 中\u200b\n!"
	err := Keyboard(ctx, nil, keyboard.Request{Text: raw, Commands: commands,
		Progress: func(n, total int) {
			if total != 10 || n != done+1 {
				t.Fatalf("unexpected progress %d/%d", n, total)
			}
			done = n
			if n == 2 {
				commands <- "pause"
			}
		},
		Pause: func() error {
			paused = true
			check(t, ctx, `box.value==="aaac" && trace.join()==="keydownKeyA,keyupKeyA,keydownKeyA,keyupKeyA"`)
			if Keyboard(ctx, nil, keyboard.Request{Text: "x"}) == nil {
				t.Fatal("concurrent input allowed")
			}
			return nil
		}})
	if err != nil || done != 10 || !paused {
		t.Fatal(err, done, paused)
	}
	if eval[string](t, ctx, "box.value") != "a"+raw+"c" {
		t.Fatal("selection or raw text changed")
	}
	check(t, ctx, `(trace.length=0,box.value="",true)`)
	child, cancel := context.WithCancel(ctx)
	defer cancel()
	err = Keyboard(child, nil, keyboard.Request{Text: "abc", Progress: func(n, total int) { cancel() }})
	if err == nil {
		t.Fatal("cancel ignored")
	}
	check(t, ctx, `box.value==="a" && trace.join()==="keydownKeyA,keyupKeyA"`)
	check(t, ctx, `(box.oninput=()=>query.focus(),true)`)
	if Keyboard(ctx, nil, keyboard.Request{Text: "bc"}) == nil {
		t.Fatal("focus change ignored")
	}
	check(t, ctx, `box.value==="ab" && query.value===""`)
	check(t, ctx, `(query.oninput=()=>query.value=query.value.toUpperCase(),true)`)
	if Keyboard(ctx, nil, keyboard.Request{Text: "abc"}) == nil {
		t.Fatal("rewrite ignored")
	}
	check(t, ctx, `query.value==="A"`)
}
