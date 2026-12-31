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
