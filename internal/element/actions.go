package element

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"strconv"
	"time"

	"github.com/Marcus1337X/ChromiumAlpha/internal/element/keyboard"
	"github.com/Marcus1337X/ChromiumAlpha/internal/timeout"
	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
)

var uncertain = reason("ACTION_UNCERTAIN")

// Once dispatch begins, loss of the acknowledgement must never trigger a retry.
func dispatch(ctx context.Context, send func() error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err := send(); err != nil || ctx.Err() != nil {
		return uncertain
	}
	return nil
}

func mouse(ctx context.Context, event input.DispatchMouseEventParams) error {
	return dispatch(ctx, func() error {
		_, err := chromedp.Call(ctx, input.DispatchMouseEvent, event)
		return err
	})
}

// Release outside the viewport on cancellation.
func release(ctx context.Context, button input.MouseButton) {
	clean, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
	defer cancel()
	chromedp.Call(clean, input.CancelDragging, cdp.Empty{})
	chromedp.Call(clean, input.DispatchMouseEvent, input.DispatchMouseEventParams{Type: chromedp.MouseReleased, X: -1, Y: -1, Button: button})
}

func (p *plan) click(ctx context.Context) error {
	e := input.DispatchMouseEventParams{X: p.point.X, Y: p.point.Y, Button: input.MouseButtonLeft, Buttons: 1}
	if p.local.Intent == "rightClick" {
		e.Button = input.MouseButtonRight
		e.Buttons = 2
	}
	count := 1
	if p.local.Intent == "doubleClick" {
		count = 2
	}
	for i := 1; i <= count; i++ {
		if i > 1 && p.verify() != nil {
			return uncertain
		}
		down := e
		down.Type = chromedp.MousePressed
		down.ClickCount = int64(i)
		if err := mouse(ctx, down); err != nil {
			release(ctx, e.Button)
			return uncertain
		}
		if ctx.Err() != nil {
			release(ctx, e.Button)
			return uncertain
		}
		up := down
		up.Type = chromedp.MouseReleased
		up.Buttons = 0
		if err := mouse(ctx, up); err != nil {
			release(ctx, e.Button)
			return uncertain
		}
	}
	return nil
}

// Execute runs a validated action in the flow's browser session.
func Execute(tab context.Context, s *Spec, value string) (err error) {
	if tab == nil || s == nil {
		return reason("INVALID_RULE")
	}
	if s.Intent == "input" || s.Intent == "clear" {
		return Keyboard(tab, s, keyboard.Request{Text: value, Clear: s.Intent == "clear"})
	}
	ctx, cancel := context.WithTimeout(tab, timeout.Limit(tab))
	defer cancel()
	start := time.Now()
	stage := "定位目标"
	defer func() {
		if errors.Is(err, context.DeadlineExceeded) && tab.Err() == nil {
			err = fmt.Errorf("%s超时（%g 秒）", stage, timeout.Limit(tab).Seconds())
		}
		slog.Debug("element action", "stage", stage, "intent", s.Intent, "elapsed", time.Since(start), "uncertain", errors.Is(err, uncertain), "success", err == nil)
	}()
	var wheel input.DispatchMouseEventParams
	switch s.Intent {
	case "hover", "move", "click", "doubleClick", "rightClick":
	case "scrollDown", "scrollUp", "scrollLeft", "scrollRight", "pageScrollDown", "pageScrollUp", "pageScrollLeft", "pageScrollRight":
		delta := 120.
		if value != "" {
			delta, err = strconv.ParseFloat(value, 64)
			if err != nil || delta <= 0 || math.IsNaN(delta) || math.IsInf(delta, 0) {
				return reason("INVALID_RULE")
			}
		}
		wheel.Type = chromedp.MouseWheel
		switch s.Intent {
		case "scrollDown", "pageScrollDown":
			wheel.DeltaY = delta
		case "scrollUp", "pageScrollUp":
			wheel.DeltaY = -delta
		case "scrollLeft", "pageScrollLeft":
			wheel.DeltaX = -delta
		case "scrollRight", "pageScrollRight":
			wheel.DeltaX = delta
		}
	default:
		return reason("INVALID_RULE")
	}
	p, err := prepare(ctx, s)
	if err != nil {
		return err
	}
	defer p.route.close()
	stage = "移动鼠标"
	switch s.Intent {
	case "hover", "move":
		return p.approach(ctx)
	case "click", "doubleClick", "rightClick":
		if err = p.approach(ctx); err != nil {
			return err
		}
		stage = "发送点击事件"
		return p.click(ctx)
	default:
		stage = "滚动网页"
		return wheelAt(ctx, p.point.center(), wheel.DeltaX, wheel.DeltaY)
	}
}
