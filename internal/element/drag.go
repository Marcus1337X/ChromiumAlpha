package element

import (
	"context"
	"time"

	"github.com/Marcus1337X/ChromiumAlpha/internal/element/motion"
	"github.com/Marcus1337X/ChromiumAlpha/internal/timeout"
	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
)

func Drag(tab context.Context, source, destination *Spec) (err error) {
	if tab == nil || source == nil || destination == nil || source.Intent != "dragStart" || destination.Intent != "dragEnd" {
		return reason("INVALID_RULE")
	}
	if err := destination.Validate("dragEnd"); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(tab, timeout.Limit(tab))
	defer cancel()
	from, err := prepare(ctx, source)
	if err != nil {
		return err
	}
	err = from.approach(ctx)
	if err != nil {
		from.route.close()
		return err
	}
	a := from.point
	var draggable bool
	err = from.leaf.call(from.leaf.ctx, from.node, "function(){return !!this.closest('[draggable=true],a[href],img')}", nil, &draggable)
	from.route.close()
	if err != nil {
		return err
	}
	// Like chromedp.DragAndDropXY, intercept native HTML5 data transfers.
	// Keep the destination live so it can be checked again before dropping.
	if _, err = chromedp.Call(ctx, input.SetInterceptDrags, input.SetInterceptDragsParams{Enabled: true}); err != nil {
		return err
	}
	defer func() {
		clean, stop := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
		defer stop()
		if _, e := chromedp.Call(clean, input.SetInterceptDrags, input.SetInterceptDragsParams{}); e != nil && err == nil {
			err = uncertain
		}
	}()
	intercepted := make(chan *input.DragData, 1)
	if err = chromedp.Listen(ctx, func(ev any) {
		if e, ok := ev.(*input.EventDragIntercepted); ok {
			select {
			case intercepted <- e.Data:
			default:
			}
		}
	}); err != nil {
		return err
	}
	defer func() {
		if err != nil {
			release(ctx, input.MouseButtonLeft)
			err = uncertain
		}
	}()
	if err = mouse(ctx, input.DispatchMouseEventParams{Type: chromedp.MousePressed, Button: input.MouseButtonLeft, Buttons: 1, ClickCount: 1, X: a.X, Y: a.Y}); err != nil {
		return err
	}
	to, err := prepare(ctx, destination)
	if err != nil {
		return err
	}
	defer to.route.close()
	_, box, err := to.route.frames[0].pointer(ctx)
	if err != nil {
		return err
	}
	var data *input.DragData
	send := func(kind input.DispatchDragEventType, x, y float64) error {
		_, e := chromedp.Call(ctx, input.DispatchDragEvent, input.DispatchDragEventParams{Type: kind, Data: data, X: x, Y: y})
		return e
	}
	err = to.move(ctx, a.center(), box, func(pos motion.Point, last bool) error {
		x, y := pos.X, pos.Y
		if data != nil {
			return send(input.DispatchDragEventTypeDragOver, x, y)
		}
		if e := mouse(ctx, input.DispatchMouseEventParams{Type: chromedp.MouseMoved, Button: input.MouseButtonLeft, Buttons: 1, X: x, Y: y}); e != nil {
			return e
		}
		if !last {
			select {
			case data = <-intercepted:
			default:
			}
		} else {
			wait := 100 * time.Millisecond
			if draggable {
				wait = 2 * time.Second
			}
			select {
			case data = <-intercepted:
			case <-time.After(wait):
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		if data != nil {
			return send(input.DispatchDragEventTypeDragEnter, x, y)
		}
		return nil
	})
	if err != nil {
		return err
	}
	b := to.point
	if data != nil {
		if err = send(input.DispatchDragEventTypeDragOver, b.X, b.Y); err != nil {
			return err
		}
	}
	if err = to.verify(); err != nil {
		return err
	}
	if data != nil {
		if err = send(input.DispatchDragEventTypeDrop, b.X, b.Y); err != nil {
			return err
		}
	}
	return mouse(ctx, input.DispatchMouseEventParams{Type: chromedp.MouseReleased, Button: input.MouseButtonLeft, ClickCount: 1, X: b.X, Y: b.Y})
}
