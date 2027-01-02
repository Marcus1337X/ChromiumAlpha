package element

import (
	"context"
	_ "embed"
	"errors"
	"log/slog"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/overlay"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
)

//go:embed locator.js
var locator string

//go:embed roots.js
var roots string

//go:embed intent.js
var intents string

//go:embed queries.gen.js
var queries string

func (w world) install(ctx context.Context) error {
	return w.load(ctx, `if(typeof getAccessibleName==='function' && typeof getAccessibleRole==='function'){
	globalThis.recorderBindings ??= {getAccessibleName,getAccessibleRole}
	};if(!globalThis.queries){`+queries+"\n};"+roots+";"+intents+";"+locator+";void 0")
}

func open(ctx context.Context) (world, error) {
	w, err := enter(ctx)
	if err != nil {
		return w, reason("SESSION_LOST")
	}
	if err = w.install(ctx); err != nil {
		return w, unavailable
	}
	return w, nil
}

func (w world) current(ctx context.Context) (runtime.RemoteObjectID, error) {
	r, err := chromedp.Call(ctx, runtime.Evaluate, runtime.EvaluateParams{Expression: "locator.node", ContextID: w.id, ObjectGroup: group})
	if err != nil || r.Result == nil || r.Result.ObjectID == "" {
		return "", changed
	}
	return r.Result.ObjectID, nil
}

func (w world) flash(ctx context.Context, duration time.Duration) error {
	obj, err := w.current(ctx)
	if err != nil {
		return err
	}
	if _, err = chromedp.Call(ctx, overlay.Enable, cdp.Empty{}); err != nil {
		return err
	}
	if _, err = chromedp.Call(ctx, overlay.HighlightNode, overlay.HighlightNodeParams{ObjectID: obj, HighlightConfig: highlight}); err != nil {
		return err
	}
	defer func() {
		clean, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
		defer cancel()
		chromedp.Call(clean, overlay.HideHighlight, cdp.Empty{})
	}()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(duration):
		return nil
	}
}

func (w world) visible(ctx context.Context) error {
	var visible bool
	if err := w.call(ctx, "", "function(){return !document.hidden}", nil, &visible); err != nil || !visible {
		return changed
	}
	return nil
}

func Pick(ctx context.Context, intent string, ready, analyzing func()) (*Spec, error) {
	if bundle == "" {
		return nil, unavailable
	}
	var route route
	defer route.close()
	f, obj, err := route.selectNode(ctx, ready)
	if err != nil {
		return nil, err
	}
	analyzing()
	ctx, w := f.ctx, f.world
	if w.load(ctx, "if(!globalThis.recorder){"+bundle+"\n}") != nil {
		return nil, unavailable
	}
	path, err := f.path()
	if err != nil {
		return nil, err
	}
	var r Report
	if err = w.call(ctx, obj, "function(intent){return locator.pick(this,intent)}", intent, &r); err != nil {
		return nil, err
	}
	slog.Debug("element pick", "intent", intent, "code", r.Code, "matches", r.Count, "rule", r.Rule)
	if r.Code != "OK" {
		return nil, reason(r.Code)
	}
	if err = r.Spec.validateSaved(intent); err != nil {
		return nil, err
	}
	if err = w.flash(ctx, 450*time.Millisecond); err != nil {
		return nil, err
	}
	if err = w.visible(ctx); err != nil {
		return nil, err
	}
	check, err := w.resolve(ctx, r.Spec, "capture")
	if err != nil {
		return nil, err
	}
	if check.Code != "OK" {
		return nil, changed
	}
	if !f.unobstructed(check.X, check.Y) {
		return nil, errors.New("框架被遮挡，请检查页面")
	}
	r.Spec.ContextPath = append(path, r.Spec.ContextPath...)
	if r.Spec.ContextPath == nil {
		r.Spec.ContextPath = []Host{}
	}
	return r.Spec, r.Spec.validateSaved(intent)
}

func (w world) resolve(ctx context.Context, s *Spec, phase string) (Report, error) {
	start := time.Now()
	var r Report
	err := w.call(ctx, "", "function(data){return locator.resolve(data.spec,data.phase)}", map[string]any{"spec": s, "phase": phase}, &r)
	slog.Debug("element", "intent", s.Intent, "phase", phase, "rule", r.Rule, "matches", r.Count, "code", r.Code, "conflicts", r.Conflicts, "document", w.id, "readiness", r.Readiness, "elapsed", time.Since(start))
	if err != nil {
		if ctx.Err() != nil {
			return r, ctx.Err()
		}
		return r, errors.New("页面已更改或连接已断开，请检查目标页面")
	}
	return r, nil
}

func ReadText(ctx context.Context, s *Spec) (string, error) {
	r, err := Inspect(ctx, s, true)
	if err != nil {
		return "", err
	}
	if r.Code != "OK" {
		return "", reason(r.Code)
	}
	return r.Value, nil
}

// Inspect never highlights, scrolls or dispatches input. A missing match is
// distinct from an invalid scope, an ambiguous identity or a failed session.
func Inspect(ctx context.Context, s *Spec, text bool) (Report, error) {
	if err := s.Validate("read"); err != nil {
		return Report{}, err
	}
	var route route
	defer route.close()
	f, local, err := route.follow(ctx, s)
	if err != nil {
		return Report{}, err
	}
	phase := "inspect"
	if text {
		phase = "read"
	}
	r, err := f.resolve(f.ctx, local, phase)
	if err != nil {
		return r, err
	}
	if r.Code != "OK" && r.Code != "NOT_FOUND" {
		return r, reason(r.Code)
	}
	if r.Readiness == "OK" && r.Viewport && !text {
		if _, ok := f.project(r); !ok {
			r.Readiness = "BLOCKED"
		}
	}
	return r, nil
}

func Probe(ctx context.Context, s *Spec, intent string) (Report, error) {
	if err := s.Validate(intent); err != nil {
		return Report{}, err
	}
	var route route
	defer route.close()
	f, local, err := route.follow(ctx, s)
	if err != nil {
		return Report{}, err
	}
	ctx, w := f.ctx, f.world
	r, err := w.resolve(ctx, local, "probe")
	if err != nil {
		return r, err
	}
	if r.Code != "OK" {
		return r, reason(r.Code)
	}
	if r.Viewport {
		_, ok := f.project(r)
		if !ok {
			return r, errors.New("目标在视口外或框架被遮挡")
		}
		err = w.flash(ctx, 1500*time.Millisecond)
	}
	return r, err
}
