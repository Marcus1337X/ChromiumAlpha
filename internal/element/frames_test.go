package element

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

func TestScrolledFrame(t *testing.T) {
	ctx := session(t)
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<!doctype html><style>
 body{margin:0} #pane{overflow:auto;height:200px;width:500px}
 iframe{display:block;border:4px solid black;transform:scale(1.25);transform-origin:top left}
 </style><div id="pane"><div style="height:600px"></div>
 <iframe id="embedded" srcdoc="<body style='margin:0'><button style='display:block;width:144px;height:64px'>Scaled</button>"></iframe>
 <div style="height:400px"></div></div><script>pane.scrollTop=600</script>`)
	}))
	defer site.Close()
	if err := chromedp.Do(ctx, chromedp.Navigate(site.URL)); err != nil {
		t.Fatal(err)
	}
	c, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	spec, err := Pick(c, "appear", func() {
		if err := chromedp.Do(ctx, chromedp.MouseEvent(chromedp.MouseMoved, 95, 45), chromedp.MouseClickXY(95, 45)); err != nil {
			t.Fatal(err)
		}
	}, func() {})
	if err != nil {
		t.Fatal(err)
	}
	if spec.Page.Path != "about:srcdoc" || spec.Identity.Label != "Scaled" {
		t.Fatal("unexpected frame target", spec)
	}
	if err := chromedp.Do(ctx, chromedp.Reload()); err != nil {
		t.Fatal(err)
	}
	var route route
	defer route.close()
	f, local, err := route.follow(ctx, spec)
	if err != nil {
		t.Fatal(err)
	}
	report, err := f.resolve(f.ctx, local, "probe")
	if err != nil || report.Code != "OK" {
		t.Fatal(report, err)
	}
	rect, ok := f.project(report)
	if !ok || rect.X != 95 || rect.Y != 45 || rect.Width != 180 || rect.Height != 80 {
		t.Fatal("scaled frame bounds", rect)
	}
}

func TestNested(t *testing.T) {
	ctx := session(t)
	var remote string
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if r.URL.Path == "/child" {
			fmt.Fprint(w, `<!doctype html><style>body{margin:0}</style><div id="inside"></div><script>
 inside.attachShadow({mode:'open'}).innerHTML='<button data-testid="leaf" style="display:block;width:180px;height:80px">Inside</button>'
 document.addEventListener('click',()=>parent.postMessage('leak','*'))
 </script>`)
			return
		}
		src := "/child"
		if r.URL.Path == "/cross" {
			src = remote + "/child"
		}
		fmt.Fprintf(w, `<!doctype html><style>body{margin:0}</style><div id="outside"></div><script>
 window.leaks=0;addEventListener('message',e=>{if(e.data==='leak')leaks++})
 outside.attachShadow({mode:'open'}).innerHTML='<iframe id="content" style="border:0" src="%s"></iframe>'
 </script>`, src)
	}))
	defer site.Close()
	remote = strings.Replace(site.URL, "127.0.0.1", "localhost", 1)
	for _, kind := range []string{"same", "cross"} {
		t.Run(kind, func(t *testing.T) {
			if err := chromedp.Do(ctx, chromedp.Navigate(site.URL+"/"+kind)); err != nil {
				t.Fatal(err)
			}
			c, cancel := context.WithTimeout(ctx, 8*time.Second)
			defer cancel()
			spec, err := Pick(c, "appear", func() {
				if err := chromedp.Do(ctx, chromedp.MouseEvent(chromedp.MouseMoved, 72, 32), chromedp.MouseClickXY(72, 32)); err != nil {
					t.Fatal(err)
				}
			}, func() {})
			if err != nil {
				t.Fatal("nested inspect", err)
			}
			if len(spec.ContextPath) != 3 || spec.ContextPath[0].Kind != "shadow" || spec.ContextPath[1].Kind != "frame" || spec.ContextPath[2].Kind != "shadow" || spec.Identity.Label != "Inside" {
				t.Fatalf("wrong target: %+v", spec)
			}
			check(t, ctx, "leaks===0")
			var path route
			leaf, _, err := path.follow(ctx, spec)
			if err != nil {
				t.Fatal(err)
			}
			remoteSession := leaf.detach != nil
			path.close()
			if remoteSession != (kind == "cross") {
				t.Fatal("unexpected renderer session", remoteSession)
			}
			if err := chromedp.Do(ctx, chromedp.Reload()); err != nil {
				t.Fatal(err)
			}
			if _, err := Wait(ctx, ctx, spec, "appear"); err != nil {
				t.Fatal("reload", err)
			}
			if r, err := Probe(ctx, spec, "appear"); err != nil || r.Count != 1 {
				t.Fatal("probe", r, err)
			}
			click := *spec
			click.Intent = "click"
			if err := Execute(ctx, &click, ""); err != nil {
				t.Fatal("nested click", err)
			}
			time.Sleep(100 * time.Millisecond)
			check(t, ctx, "leaks===1")
			check(t, ctx, `(document.body.insertAdjacentHTML("beforeend",'<div style="position:fixed;inset:0;background:white"></div>'),true)`)
			if _, err := Probe(ctx, spec, "appear"); err == nil {
				t.Fatal("covered frame")
			}
			check(t, ctx, `(outside.remove(),true)`)
			if _, err := Probe(ctx, spec, "appear"); err == nil {
				t.Fatal("lost host")
			}
		})
	}
}
