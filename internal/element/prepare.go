package element

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/chromedp/cdproto/dom"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
)

// A plan is valid only until the current route is released.
type plan struct {
	route route
	leaf  *frame
	local *Spec
	node  runtime.RemoteObjectID
	point Report
}

func stable(a, b Report) bool {
	return math.Abs(a.X-b.X) <= 1 && math.Abs(a.Y-b.Y) <= 1 && math.Abs(a.Width-b.Width) <= 1 && math.Abs(a.Height-b.Height) <= 1
}

func (p *plan) sample(phase string) (Report, string, error) {
	f := p.leaf
	r, err := f.resolve(f.ctx, p.local, phase)
	if err != nil || r.Code != "OK" {
		return r, r.Code, err
	}
	if r.Readiness != "OK" {
		return r, r.Readiness, nil
	}
	projected, ok := f.project(r)
	if !ok {
		return r, "BLOCKED", nil
	}
	return projected, "OK", nil
}

func (p *plan) check(ctx context.Context, s *Spec) (string, error) {
	f, local, err := p.route.follow(ctx, s)
	if errors.Is(err, missingFrame) {
		return "SCOPE_MISSING", nil
	}
	if err != nil {
		return "", err
	}
	p.leaf, p.local = f, local
	r, err := f.resolve(f.ctx, local, "find")
	if err != nil || r.Code != "OK" {
		return r.Code, err
	}
	if !r.Visible {
		return "NOT_READY", nil
	}
	p.node, err = f.current(f.ctx)
	if err != nil {
		return "REPLACED", nil
	}
	if local.Identity.Role != "document" && (!r.Viewport || r.Readiness == "BLOCKED" || f.parent != nil) {
		if _, err = chromedp.Call(f.ctx, dom.ScrollIntoViewIfNeeded, dom.ScrollIntoViewIfNeededParams{ObjectID: p.node}); err != nil {
			return "NOT_READY", nil
		}
	}
	quads, err := chromedp.Call(f.ctx, dom.GetContentQuads, dom.GetContentQuadsParams{ObjectID: p.node})
	if err != nil || len(quads.Quads) == 0 {
		return "NOT_READY", nil
	}
	// Quads are renderer-relative. Clip in the owning viewport, then project through verified hosts.
	first, code, err := p.sample("verify")
	if code != "OK" || err != nil {
		return code, err
	}
	switch s.Intent {
	case "click", "rightClick", "doubleClick":
		if err := chromedp.Do(ctx, chromedp.MouseEvent(chromedp.MouseMoved, first.X, first.Y)); err != nil {
			return "", err
		}
	}
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-time.After(40 * time.Millisecond):
	}
	p.point, code, err = p.sample("verify")
	if err == nil && code == "OK" && !stable(first, p.point) {
		return "NOT_READY", nil
	}
	return code, err
}

func prepare(ctx context.Context, s *Spec) (*plan, error) {
	if s == nil {
		return nil, reason("INVALID_RULE")
	}
	if err := s.Validate(s.Intent); err != nil {
		return nil, err
	}
	for {
		p := new(plan)
		code, err := p.check(ctx, s)
		if err == nil && code == "OK" {
			return p, nil
		}
		p.route.close()
		if err != nil {
			return nil, err
		}
		switch code {
		case "SCOPE_MISSING", "NOT_FOUND", "NOT_READY", "BLOCKED", "REPLACED":
		default:
			return nil, reason(code)
		}
		select {
		case <-ctx.Done():
			if errors.Is(ctx.Err(), context.Canceled) {
				return nil, ctx.Err()
			}
			return nil, reason(code)
		case <-time.After(150 * time.Millisecond):
		}
	}
}

func (p *plan) verify() error {
	point, code, err := p.sample("verify")
	if err != nil {
		return err
	}
	if code != "OK" {
		return reason(code)
	}
	if !stable(point, p.point) {
		return reason("NOT_READY")
	}
	return nil
}
