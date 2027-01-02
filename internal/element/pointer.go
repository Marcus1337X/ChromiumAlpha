package element

import (
	"context"
	"errors"
	"time"

	"github.com/Marcus1337X/ChromiumAlpha/internal/element/motion"
	"github.com/Marcus1337X/ChromiumAlpha/internal/timeout"
	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
)

// CDP does not expose the OS cursor. Track this document's pointer in its
// isolated world. Until the first observed event, start at the viewport center.
func (w world) pointer(ctx context.Context) (motion.Point, motion.Point, error) {
	var view struct{ X, Y, W, H float64 }
	err := w.call(ctx, "", `function(){
 if(!globalThis.pointerPosition){
   globalThis.pointerPosition={x:innerWidth/2,y:innerHeight/2}
   addEventListener('mousemove',e=>{
     if(e.isTrusted) globalThis.pointerPosition={x:e.clientX,y:e.clientY}
   },true)
 }
 return {...pointerPosition,w:innerWidth,h:innerHeight}
 }`, nil, &view)
	if err != nil {
		return motion.Point{}, motion.Point{}, err
	}
	box := motion.Point{X: view.W - .001, Y: view.H - .001}
	return motion.Point{X: max(0., min(box.X, view.X)), Y: max(0., min(box.Y, view.Y))}, box, nil
}

func wheelAt(ctx context.Context, at motion.Point, dx, dy float64) error {
	// Both axes are mandatory, including zero.
	return dispatch(ctx, func() error {
		command := cdp.Command[map[string]any, cdp.Empty]{Method: input.DispatchMouseEvent.Method}
		_, err := chromedp.Call(ctx, command, map[string]any{"type": chromedp.MouseWheel, "x": at.X, "y": at.Y, "deltaX": dx, "deltaY": dy})
		return err
	})
}
func Wheel(tab context.Context, delta float64) error {
	ctx, cancel := context.WithTimeout(tab, timeout.Limit(tab))
	defer cancel()
	w, err := enter(ctx)
	if err != nil {
		return err
	}
	at, _, err := w.pointer(ctx)
	if err != nil {
		return err
	}
	return wheelAt(ctx, at, 0, delta)
}

func (r Report) center() motion.Point { return motion.Point{X: r.X, Y: r.Y} }
func (r Report) size() motion.Point   { return motion.Point{X: r.Width, Y: r.Height} }

func (p *plan) approach(ctx context.Context) error {
	start, box, err := p.route.frames[0].pointer(ctx)
	if err != nil {
		return err
	}
	return p.move(ctx, start, box, func(pos motion.Point, last bool) error {
		return mouse(ctx, input.DispatchMouseEventParams{Type: chromedp.MouseMoved, X: pos.X, Y: pos.Y})
	})
}

// Sample by elapsed monotonic time. Skip missed ticks instead of replaying a backlog.
func (p *plan) move(ctx context.Context, start, box motion.Point, send func(motion.Point, bool) error) error {
	path, err := motion.Plan(start, p.point.center(), p.point.size(), box)
	if err != nil {
		return err
	}
	epoch := time.Now()
	observe := epoch.Add(80 * time.Millisecond)
	const tick = 10 * time.Millisecond
	next := epoch
	for {
		if err = ctx.Err(); err != nil {
			return err
		}
		if wait := time.Until(next); wait > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(wait):
			}
		}
		now := time.Now()
		elapsed := now.Sub(epoch).Seconds()
		state := path.At(elapsed)
		last := elapsed >= path.Duration
		if err = send(state.P, last); err != nil {
			return err
		}
		if last || !time.Now().Before(observe) {
			phase := "track"
			if last {
				phase = "verify"
			}
			target, code, e := p.sample(phase)
			if e != nil {
				return e
			}
			if code != "OK" {
				return reason(code)
			}
			observe = time.Now().Add(80 * time.Millisecond)
			tolerance := min(.5, .1*min(target.Width, target.Height))
			gap := target.center().Distance(path.End)
			if last && gap <= tolerance {
				p.point = target
				p.point.X, p.point.Y = state.P.X, state.P.Y
				var saved bool
				return p.route.frames[0].call(ctx, "", "function(pos){globalThis.pointerPosition={x:pos.X,y:pos.Y};return true}", state.P, &saved)
			}
			if gap > tolerance || !stable(target, p.point) {
				// Anchor to the most recently acknowledged sample, never to an
				// unsent future point. If infeasible, reassess at the next observation.
				adjusted, ok := motion.Correct(state, target.center(), target.size(), box, path.Duration-elapsed)
				if ok {
					path = adjusted
					epoch = now
					p.point = target
				} else if last {
					return errors.New("目标持续移动，无法安全命中")
				}
			}
		}
		next = now.Add(tick)
		if time.Since(now) > tick {
			next = time.Now().Add(tick / 2)
		}
	}
}
