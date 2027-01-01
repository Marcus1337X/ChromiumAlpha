package element

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/dom"
	"github.com/chromedp/cdproto/overlay"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
)

//go:embed recorder.gen.js
var bundle string

type world struct {
	id    runtime.ExecutionContextID
	frame cdp.FrameID
}

const group = "ChromiumAlpha.Elements"

var changed = errors.New("页面已切换，请回到目标页面重新拾取")
var unsupported = errors.New("未能在当前页面找到选中的元素，请等页面稳定后重新拾取")
var unavailable = errors.New("定位组件未能加载，原目标已保留")

func enter(ctx context.Context) (world, error) {
	tree, err := chromedp.Call(ctx, page.GetFrameTree, cdp.Empty{})
	if err != nil {
		return world{}, err
	}
	frame := tree.FrameTree.Frame.ID
	return enterFrame(ctx, frame)
}

func enterFrame(ctx context.Context, frame cdp.FrameID) (world, error) {
	r, err := chromedp.Call(ctx, page.CreateIsolatedWorld, page.CreateIsolatedWorldParams{FrameID: frame, WorldName: group})
	return world{r.ExecutionContextID, frame}, err
}

func (w world) load(ctx context.Context, script string) error {
	include := true
	r, err := chromedp.Call(ctx, runtime.Evaluate, runtime.EvaluateParams{Expression: script, ContextID: w.id, ObjectGroup: group, IncludeCommandLineAPI: &include})
	if err != nil {
		return err
	}
	if r.ExceptionDetails != nil {
		return unavailable
	}
	return nil
}

func (w world) object(ctx context.Context, id cdp.BackendNodeID) (runtime.RemoteObjectID, error) {
	desc, err := chromedp.Call(ctx, dom.DescribeNode, dom.DescribeNodeParams{BackendNodeID: id})
	if err != nil {
		return "", changed
	}
	if desc.Node.NodeName == "IFRAME" || desc.Node.NodeName == "FRAME" {
		return "", reason("FRAME_HOST")
	}
	if desc.Node.FrameID != "" && desc.Node.FrameID != w.frame {
		return "", unsupported
	}
	obj, err := chromedp.Call(ctx, dom.ResolveNode, dom.ResolveNodeParams{BackendNodeID: id, ExecutionContextID: w.id, ObjectGroup: group})
	if err != nil || obj.Object == nil || obj.Object.ObjectID == "" {
		return "", unsupported
	}
	if desc.Node.PseudoType != "" {
		// Blink can return a CSSPseudoElement instead of a DOM Node. Resolve its
		// originating element before the frame ownership and connectivity checks.
		owner, err := chromedp.Call(ctx, runtime.CallFunctionOn, runtime.CallFunctionOnParams{
			ObjectID: obj.Object.ObjectID, ObjectGroup: group,
			FunctionDeclaration: "function(){return this.element ?? this.parentElement}",
		})
		if err != nil || owner.ExceptionDetails != nil || owner.Result == nil || owner.Result.ObjectID == "" {
			return "", errors.New("未能识别装饰层所属的控件，请指向按钮文字重新拾取")
		}
		return owner.Result.ObjectID, nil
	}
	return obj.Object.ObjectID, nil
}

func argument(arg any) (*runtime.CallArgument, error) {
	raw, err := json.Marshal(arg)
	return &runtime.CallArgument{Value: raw}, err
}

func (w world) call(ctx context.Context, object runtime.RemoteObjectID, fn string, arg any, out any) error {
	param, err := argument(arg)
	if err != nil {
		return err
	}
	byValue := true
	params := runtime.CallFunctionOnParams{FunctionDeclaration: fn, ObjectGroup: group, ReturnByValue: &byValue, AwaitPromise: &byValue, Arguments: []*runtime.CallArgument{param}}
	if object != "" {
		params.ObjectID = object
	} else {
		params.ExecutionContextID = w.id
	}
	r, err := chromedp.Call(ctx, runtime.CallFunctionOn, params)
	if err != nil {
		return err
	}
	if r.ExceptionDetails != nil || r.Result == nil {
		return unavailable
	}
	return json.Unmarshal(r.Result.Value, out)
}

func (w world) release(ctx context.Context) {
	clean, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
	defer cancel()
	w.load(clean, "globalThis.locator?.clear();delete globalThis.roots?.owners")
	chromedp.Call(clean, runtime.ReleaseObjectGroup, runtime.ReleaseObjectGroupParams{ObjectGroup: group})
}

var highlight = &overlay.HighlightConfig{ContentColor: &cdp.RGBA{R: 0, G: 120, B: 212, A: 0.24}, BorderColor: &cdp.RGBA{R: 0, G: 120, B: 212, A: 0.9}}

func (w world) inspect(ctx context.Context, ready func()) (id cdp.BackendNodeID, err error) {
	if _, err := chromedp.Call(ctx, dom.Enable, dom.EnableParams{}); err != nil {
		return 0, err
	}
	if _, err := chromedp.Call(ctx, overlay.Enable, cdp.Empty{}); err != nil {
		return 0, err
	}
	watch, stop := context.WithCancel(ctx)
	defer stop()
	type result struct {
		id  cdp.BackendNodeID
		err error
	}
	picked := make(chan result, 1)
	err = chromedp.Listen(watch, func(ev any) {
		var r result
		switch e := ev.(type) {
		case *overlay.EventInspectNodeRequested:
			r.id = e.BackendNodeID
		case *overlay.EventInspectModeCanceled:
			r.err = errors.New("已取消拾取")
		case *page.EventFrameNavigated, *page.EventFrameAttached, *page.EventFrameDetached:
			// A changed frame tree invalidates the active set of inspection sessions.
			r.err = changed
		case *page.EventNavigatedWithinDocument:
			if e.FrameID != w.frame {
				return
			}
			r.err = changed
		case *dom.EventDocumentUpdated, *runtime.EventExecutionContextsCleared:
			r.err = changed
		default:
			return
		}
		select {
		case picked <- r:
		default:
		}
	})
	if err != nil {
		return 0, err
	}
	defer func() {
		clean, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
		defer cancel()
		// Chrome validates the highlight configuration even for mode "none".
		_, exitErr := chromedp.Call(clean, overlay.SetInspectMode, overlay.SetInspectModeParams{Mode: "none", HighlightConfig: highlight})
		_, hideErr := chromedp.Call(clean, overlay.HideHighlight, cdp.Empty{})
		if exitErr != nil || hideErr != nil {
			err = errors.Join(err, errors.New("未能退出检查模式，请检查浏览器连接"))
		}
	}()
	_, err = chromedp.Call(ctx, overlay.SetInspectMode, overlay.SetInspectModeParams{Mode: "searchForNode", HighlightConfig: highlight})
	if err != nil {
		return 0, err
	}
	ready()
	detached, err := chromedp.Detached(ctx)
	if err != nil {
		return 0, err
	}
	tick := time.NewTicker(150 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case r := <-picked:
			return r.id, r.err
		case <-ctx.Done():
			return 0, ctx.Err()
		case <-detached:
			return 0, reason("SESSION_LOST")
		case <-tick.C:
			if err := w.visible(ctx); err != nil {
				return 0, err
			}
		}
	}
}
