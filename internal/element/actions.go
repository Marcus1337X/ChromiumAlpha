package element

import (
	"context"
	"errors"
	"log/slog"
	"math"
	"strconv"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/dom"
	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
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

func (p *plan) edit(ctx context.Context, value string) error {
	f := p.leaf
	if _, err := chromedp.Call(f.ctx, dom.Focus, dom.FocusParams{ObjectID: p.node}); err != nil {
		return reason("NOT_READY")
	}
	clear := p.local.Intent == "clear"
	var focused bool
	if err := f.call(f.ctx, p.node, "function(clear){return clear?intents.selectContents(this):intents.focused(this)}", clear, &focused); err != nil || !focused {
		return reason("NOT_READY")
	}
	if err := p.verify(); err != nil {
		return err
	}
	if err := f.call(f.ctx, p.node, "function(){return intents.focused(this)}", nil, &focused); err != nil || !focused {
		return reason("NOT_READY")
	}
	return editText(ctx, clear, value)
}

// EditFocused keeps the current selection when the node has no picked target.
func EditFocused(ctx context.Context, clear bool, value string) error {
	var route route
	defer route.close()
	f, err := route.start(ctx)
	if err != nil {
		return err
	}
	for {
		obj, err := f.reference(`function(){
			let n=document.activeElement
			while(n?.shadowRoot?.activeElement)n=n.shadowRoot.activeElement
			return n
		}`, nil)
		if err != nil {
			return err
		}
		var frameHost bool
		if err = f.call(f.ctx, obj, "function(){return this.matches('iframe,frame')}", nil, &frameHost); err != nil {
			return err
		}
		if frameHost {
			f, err = route.child(f, obj)
			if err != nil {
				return err
			}
			continue
		}
		// The flow can be started from another window. Restore DOM focus only
		// on the verified active editor and keep the current selection intact.
		var active bool
		if err = f.call(f.ctx, obj, "function(){return intents.activeEditor(this)}", nil, &active); err != nil {
			return err
		}
		if !active {
			return errors.New("请先聚焦可编辑的输入框或拾取网页元素")
		}
		if _, err = chromedp.Call(f.ctx, dom.Focus, dom.FocusParams{ObjectID: obj}); err != nil {
			return reason("NOT_READY")
		}
		var ready bool
		if err = f.call(f.ctx, obj, "function(clear){return clear?intents.selectContents(this):intents.focused(this)}", clear, &ready); err != nil {
			return err
		}
		if !ready {
			return errors.New("输入焦点已变化，请检查目标输入框")
		}
		return editText(ctx, clear, value)
	}
}

func editText(ctx context.Context, clear bool, value string) error {
	return dispatch(ctx, func() error {
		if clear {
			return chromedp.Do(ctx, chromedp.KeyEvent(kb.Backspace))
		}
		_, err := chromedp.Call(ctx, input.InsertText, input.InsertTextParams{Text: value})
		return err
	})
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
	ctx, cancel := context.WithTimeout(tab, 5*time.Second)
	defer cancel()
	start := time.Now()
	defer func() {
		slog.Debug("element action", "intent", s.Intent, "elapsed", time.Since(start), "uncertain", errors.Is(err, uncertain), "success", err == nil)
	}()
	var wheel input.DispatchMouseEventParams
	switch s.Intent {
	case "input", "clear", "hover", "move", "click", "doubleClick", "rightClick":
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
	switch s.Intent {
	case "input", "clear":
		return p.edit(ctx, value)
	case "hover", "move":
		return mouse(ctx, input.DispatchMouseEventParams{Type: chromedp.MouseMoved, X: p.point.X, Y: p.point.Y})
	case "click", "doubleClick", "rightClick":
		return p.click(ctx)
	default:
		// Chrome requires both deltas. The generated mouse parameters omit a zero axis.
		return dispatch(ctx, func() error {
			command := cdp.Command[map[string]any, cdp.Empty]{Method: input.DispatchMouseEvent.Method}
			_, err := chromedp.Call(ctx, command, map[string]any{"type": wheel.Type, "x": p.point.X, "y": p.point.Y, "deltaX": wheel.DeltaX, "deltaY": wheel.DeltaY})
			return err
		})
	}
}
