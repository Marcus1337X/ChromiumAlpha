package element

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/chromedp/cdproto/dom"
	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

func stable(a, b Report) bool {
	return math.Abs(a.X-b.X) <= 1 && math.Abs(a.Y-b.Y) <= 1 && math.Abs(a.Width-b.Width) <= 1 && math.Abs(a.Height-b.Height) <= 1
}

func Execute(flow, tab context.Context, s *Spec, intent, text string) (string, error) {
	if tab == nil {
		return "", errors.New("请先启动环境")
	}
	if err := s.Validate(intent); err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(tab, 5*time.Second)
	defer cancel()
	stop := context.AfterFunc(flow, cancel)
	defer stop()
	w, err := open(ctx)
	if err != nil {
		return "", err
	}
	defer w.release(ctx)
	last := "NOT_FOUND"
	first := true
	for {
		r, err := w.resolve(ctx, s, "find")
		if err != nil {
			return "", err
		}
		switch r.Code {
		case "NOT_FOUND":
			if intent == "gone" {
				if first {
					return "初始未出现", nil
				}
				return "", nil
			}
			last = r.Code
		case "SCOPE_MISSING":
			last = r.Code
		case "OK":
			switch intent {
			case "appear":
				return "", nil
			case "gone":
				last = "STILL_PRESENT"
			case "click", "input", "clear":
				if r.Readiness == "OFFSCREEN" {
					r, err = w.resolve(ctx, s, "scroll")
					if err != nil {
						return "", err
					}
				}
				last = r.Readiness
				if r.Code == "OK" && r.Readiness == "OK" {
					done, err := w.act(ctx, s, r, text)
					if err != nil || done {
						return "", err
					}
					last = "NOT_READY"
				}
			default:
				return "", reason("INVALID_RULE")
			}
		default:
			return "", reason(r.Code)
		}
		first = false
		select {
		case <-ctx.Done():
			if flow.Err() != nil {
				return "", flow.Err()
			}
			if tab.Err() != nil {
				return "", reason("SESSION_LOST")
			}
			return "", reason(last)
		case <-time.After(150 * time.Millisecond):
		}
	}
}

func (w world) act(ctx context.Context, s *Spec, initial Report, text string) (bool, error) {
	if s.Intent == "click" {
		if err := chromedp.Do(ctx, chromedp.MouseEvent(chromedp.MouseMoved, initial.X, initial.Y)); err != nil {
			return false, err
		}
	}
	select {
	case <-ctx.Done():
		return false, ctx.Err()
	case <-time.After(80 * time.Millisecond):
	}
	r, err := w.resolve(ctx, s, "verify")
	if err != nil {
		return false, err
	}
	if r.Code != "OK" || r.Readiness != "OK" || !stable(initial, r) {
		return false, nil
	}
	if s.Intent == "click" {
		if err = chromedp.Do(ctx, chromedp.MouseEvent(chromedp.MousePressed, r.X, r.Y, chromedp.ButtonLeft, chromedp.ClickCount(1))); err != nil {
			return false, reason("ACTION_UNCERTAIN")
		}
		release, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
		defer cancel()
		err = chromedp.Do(release, chromedp.MouseEvent(chromedp.MouseReleased, r.X, r.Y, chromedp.ButtonLeft, chromedp.ClickCount(1)))
		if err != nil {
			return false, reason("ACTION_UNCERTAIN")
		}
		return true, nil
	}
	obj, err := w.current(ctx)
	if err != nil {
		return false, err
	}
	if _, err = chromedp.Call(ctx, dom.Focus, dom.FocusParams{ObjectID: obj}); err != nil {
		return false, reason("NOT_READY")
	}
	var selected bool
	err = w.call(ctx, obj, `function(){
 if(!this.isConnected||document.activeElement!==this)return false
 if(this.isContentEditable){
 const range=document.createRange();range.selectNodeContents(this)
 const selection=getSelection();selection.removeAllRanges();selection.addRange(range)
 }else this.select()
 return true
 }`, nil, &selected)
	if err != nil || !selected {
		return false, reason("NOT_READY")
	}
	r, err = w.resolve(ctx, s, "verify")
	if err != nil || r.Code != "OK" || r.Readiness != "OK" || !r.Focused {
		return false, reason("NOT_READY")
	}
	if s.Intent == "clear" {
		err = chromedp.Do(ctx, chromedp.KeyEvent(kb.Backspace))
	} else {
		_, err = chromedp.Call(ctx, input.InsertText, input.InsertTextParams{Text: text})
	}
	if err != nil {
		return false, reason("ACTION_UNCERTAIN")
	}
	return true, nil
}
