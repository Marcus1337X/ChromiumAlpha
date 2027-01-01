package element

import (
	"context"
	"errors"
	"sync"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/dom"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/cdproto/target"
	"github.com/chromedp/chromedp"
)

// A frame and its owner are live only for the current query or inspect task.
type frame struct {
	world
	ctx    context.Context
	parent *frame
	owner  runtime.RemoteObjectID
	detach context.CancelFunc
}
type route struct{ frames []*frame }

func (r *route) close() {
	for i := len(r.frames) - 1; i >= 0; i-- {
		f := r.frames[i]
		f.release(f.ctx)
		if f.detach != nil {
			f.detach()
		}
	}
}
func (r *route) start(ctx context.Context) (*frame, error) {
	w, err := open(ctx)
	if err != nil {
		return nil, err
	}
	f := &frame{ctx: ctx, world: w}
	r.frames = append(r.frames, f)
	return f, nil
}

func (f *frame) reference(fn string, arg any) (runtime.RemoteObjectID, error) {
	params, err := argument(arg)
	if err != nil {
		return "", err
	}
	result, err := chromedp.Call(f.ctx, runtime.CallFunctionOn, runtime.CallFunctionOnParams{FunctionDeclaration: fn, ExecutionContextID: f.id, ObjectGroup: group, Arguments: []*runtime.CallArgument{params}})
	if err != nil || result.ExceptionDetails != nil || result.Result == nil {
		return "", changed
	}
	return result.Result.ObjectID, nil
}

var missingFrame = errors.New("框架已更改，请检查页面")

func (r *route) child(parent *frame, owner runtime.RemoteObjectID) (*frame, error) {
	if owner == "" {
		return nil, missingFrame
	}
	desc, err := chromedp.Call(parent.ctx, dom.DescribeNode, dom.DescribeNodeParams{ObjectID: owner})
	if err != nil || desc.Node == nil || desc.Node.FrameID == "" {
		return nil, missingFrame
	}
	id := desc.Node.FrameID
	f := &frame{ctx: parent.ctx, parent: parent, owner: owner}
	// The browser supplies this ID on the verified host. Never attach to a page by URL.
	if desc.Node.ContentDocument == nil {
		targets, err := chromedp.Targets(parent.ctx)
		if err != nil {
			return nil, err
		}
		for _, info := range targets {
			if info.Type == "iframe" && info.TargetID == target.ID(id) {
				f.ctx, f.detach = chromedp.NewContext(parent.ctx, chromedp.WithTargetID(info.TargetID), chromedp.WithDetachOnCancel())
				break
			}
		}
	}
	f.world, err = enterFrame(f.ctx, id)
	if err != nil {
		if f.detach != nil {
			f.detach()
		}
		return nil, missingFrame
	}
	r.frames = append(r.frames, f)
	if err := f.install(f.ctx); err != nil {
		return nil, err
	}
	return f, nil
}

// Replay follows only the saved path, binding a fresh session after each reload.
func (r *route) follow(ctx context.Context, s *Spec) (*frame, *Spec, error) {
	f, err := r.start(ctx)
	if err != nil {
		return nil, nil, err
	}
	local := *s
	start := 0
	for i, host := range s.ContextPath {
		if host.Kind != "frame" {
			continue
		}
		owner, err := f.reference("function(path){return roots.follow(path)}", s.ContextPath[start:i+1])
		if err != nil {
			return nil, nil, err
		}
		f, err = r.child(f, owner)
		if err != nil {
			return nil, nil, err
		}
		start = i + 1
	}
	local.ContextPath = s.ContextPath[start:]
	return f, &local, nil
}

func (f *frame) path() ([]Host, error) {
	var path []Host
	for child := f; child.parent != nil; child = child.parent {
		p := child.parent
		var part []Host
		err := p.call(p.ctx, child.owner, "function(){return roots.inspectFrame(this)}", nil, &part)
		if err != nil || len(part) == 0 {
			return nil, reason("AMBIGUOUS")
		}
		path = append(part, path...)
	}
	return path, nil
}

func (f *frame) unobstructed(x, y float64) bool {
	_, ok := f.project(Report{X: x, Y: y})
	return ok
}

func (f *frame) project(r Report) (Report, bool) {
	for child := f; child.parent != nil; child = child.parent {
		p := child.parent
		var point struct {
			X, Y, ScaleX, ScaleY float64
			OK                   bool
		}
		err := p.call(p.ctx, child.owner, `function(point){
   const rect=roots.view(this)
   const x=rect.x+point[0]*rect.scaleX,y=rect.y+point[1]*rect.scaleY
   return {x,y,scaleX:rect.scaleX,scaleY:rect.scaleY,ok:this.isConnected && roots.topAt(this,x,y)}
  }`, []float64{r.X, r.Y}, &point)
		if err != nil || !point.OK {
			return r, false
		}
		r.X, r.Y = point.X, point.Y
		r.Width *= point.ScaleX
		r.Height *= point.ScaleY
	}
	return r, true
}

// One Overlay listener per renderer session. Same-process frames share the listener.
func (r *route) selectNode(ctx context.Context, ready func()) (*frame, runtime.RemoteObjectID, error) {
	root, err := r.start(ctx)
	if err != nil {
		return nil, "", err
	}
	if err := root.visible(ctx); err != nil {
		return nil, "", err
	}
	sessions := []*frame{root}
	for i := 0; i < len(r.frames); i++ {
		f := r.frames[i]
		var count int
		if err := f.call(f.ctx, "", "function(){roots.owners=roots.frames();return roots.owners.length}", nil, &count); err != nil {
			return nil, "", err
		}
		for j := 0; j < count; j++ {
			owner, err := f.reference("function(i){return roots.owners[i]}", j)
			if err != nil {
				return nil, "", err
			}
			child, err := r.child(f, owner)
			if err != nil {
				return nil, "", err
			}
			if child.detach != nil {
				sessions = append(sessions, child)
			}
		}
	}
	type hit struct {
		source *frame
		id     cdp.BackendNodeID
		err    error
	}
	hits := make(chan hit, len(sessions))
	started := make(chan struct{}, len(sessions))
	task, stop := context.WithCancel(ctx)
	var wg sync.WaitGroup
	defer func() { stop(); wg.Wait() }()
	for _, s := range sessions {
		wg.Add(1)
		go func() {
			defer wg.Done()
			watch, cancel := context.WithCancel(s.ctx)
			defer cancel()
			done := context.AfterFunc(task, cancel)
			defer done()
			id, err := s.inspect(watch, func() { started <- struct{}{} })
			hits <- hit{s, id, err}
		}()
	}
	var h hit
	for range sessions {
		select {
		case <-started:
		case h = <-hits:
			goto selected
		case <-ctx.Done():
			return nil, "", ctx.Err()
		}
	}
	ready()
	select {
	case h = <-hits:
	case <-ctx.Done():
		return nil, "", ctx.Err()
	}
selected:
	stop()
	wg.Wait()
	if h.err != nil {
		return nil, "", h.err
	}
	for _, f := range r.frames {
		if chromedp.FromContext(f.ctx).Target != chromedp.FromContext(h.source.ctx).Target {
			continue
		}
		obj, err := f.object(f.ctx, h.id)
		if err != nil && err != unsupported {
			return nil, "", err
		}
		if err != nil {
			continue
		}
		var belongs bool
		if err = f.call(f.ctx, obj, "function(){return this.ownerDocument===document}", nil, &belongs); err == nil && belongs {
			return f, obj, nil
		}
	}
	return nil, "", unsupported
}
