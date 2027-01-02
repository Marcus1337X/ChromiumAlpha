package element

import (
	"context"
	_ "embed"
	"errors"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/Marcus1337X/ChromiumAlpha/internal/element/keyboard"
	"github.com/Marcus1337X/ChromiumAlpha/internal/timeout"
	"github.com/chromedp/cdproto/dom"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/chromedp"
)

//go:embed editor.js
var editorScript string

// Sessions attached to the same target share focus emulation and keyboard state.
var typing sync.Map

func Keyboard(tab context.Context, s *Spec, req keyboard.Request) (err error) {
	if err = tab.Err(); err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(tab)
	defer cancel()
	if err = chromedp.Do(ctx); err != nil {
		return err
	}
	target := chromedp.FromContext(ctx).Target.TargetID
	if _, busy := typing.LoadOrStore(target, true); busy {
		return errors.New("当前页面已有键盘操作")
	}
	defer typing.Delete(target)
	mode := "input"
	switch {
	case len(req.Keys) > 0:
		if err = keyboard.Validate(req.Keys, len(req.Keys) > 1); err != nil {
			return err
		}
		mode = "keys"
	case req.Clear:
		mode = "clear"
	case req.Text == "" || !utf8.ValidString(req.Text):
		return errors.New("请输入有效的 Unicode 文本")
	}
	if s != nil && s.Intent != mode {
		return reason("INVALID_RULE")
	}
	setup := time.AfterFunc(timeout.Limit(tab), cancel)
	defer func() {
		if !setup.Stop() && ctx.Err() != nil && tab.Err() == nil && !errors.Is(err, keyboard.ErrCleanup) {
			err = context.DeadlineExceeded
		}
	}()
	if _, err = chromedp.Call(ctx, emulation.SetFocusEmulationEnabled, emulation.SetFocusEmulationEnabledParams{Enabled: true}); err != nil {
		return errors.New("无法聚焦流程网页")
	}
	defer func() {
		clean, stop := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
		defer stop()
		if _, e := chromedp.Call(clean, emulation.SetFocusEmulationEnabled, emulation.SetFocusEmulationEnabledParams{}); e != nil {
			err = errors.Join(err, keyboard.ErrCleanup, errors.New("未能恢复网页焦点状态"))
		}
	}()
	p := new(plan)
	if s != nil {
		p, err = prepare(ctx, s)
		if err != nil {
			return err
		}
	} else {
		if err = p.active(ctx); err != nil {
			p.route.close()
			return err
		}
	}
	defer p.route.close()
	f := p.leaf
	if s != nil {
		if _, err = chromedp.Call(f.ctx, dom.Focus, dom.FocusParams{ObjectID: p.node}); err != nil {
			return reason("NOT_READY")
		}
		if err = p.verify(); err != nil {
			return err
		}
	}
	var initial struct {
		Clusters []string
		Error    string
	}
	if err = f.call(f.ctx, p.node, editorScript, map[string]string{"mode": mode, "text": req.Text}, &initial); err != nil {
		return errors.New("无法读取输入目标或字素边界")
	}
	if initial.Error != "" {
		return editorError(initial.Error)
	}
	defer func() {
		clean, stop := context.WithTimeout(context.WithoutCancel(f.ctx), time.Second)
		defer stop()
		if e := f.load(clean, "globalThis.keyboardGuard?.('close')"); e != nil {
			err = errors.Join(err, keyboard.ErrCleanup, errors.New("未能清理输入目标监听"))
		}
	}()
	if mode == "input" && strings.Join(initial.Clusters, "") != req.Text {
		return errors.New("字素分割未能保留原文")
	}
	setup.Stop()
	check := func(phase, fragment string) error {
		call, stop := context.WithTimeout(f.ctx, 3*time.Second)
		defer stop()
		var code string
		if e := f.call(call, p.node, `function(a){return keyboardGuard(a[0],a[1])}`, []string{phase, fragment}, &code); e != nil {
			return errors.New("目标已失效或无法完成输入校验")
		}
		return editorError(code)
	}
	return keyboard.Run(ctx, req, initial.Clusters, check)
}

func editorError(code string) error {
	switch code {
	case "OK":
		return nil
	case "FOCUS":
		return errors.New("目标不可用或焦点已变化，请检查当前页面")
	case "SELECTION":
		return errors.New("光标或选区已变化，已停止输入")
	case "MISMATCH":
		return errors.New("输入结果与原文不一致，请核对已输入的内容")
	case "LIMIT":
		return errors.New("输入内容超过控件长度限制")
	default:
		return errors.New("无法校验目标原文或选区，已停止输入")
	}
}

func (p *plan) active(ctx context.Context) error {
	f, err := p.route.start(ctx)
	if err != nil {
		return err
	}
	for {
		obj, err := f.reference(`function(){
   let n=document.activeElement
   while(n?.shadowRoot?.activeElement)n=n.shadowRoot.activeElement
   return n
  }`, nil)
		if err != nil || obj == "" {
			return changed
		}
		var host bool
		if err = f.call(f.ctx, obj, "function(){return this.matches('iframe,frame')}", nil, &host); err != nil {
			return err
		}
		if !host {
			p.leaf, p.node = f, obj
			return nil
		}
		f, err = p.route.child(f, obj)
		if err != nil {
			return err
		}
	}
}
