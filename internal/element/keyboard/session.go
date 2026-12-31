package keyboard

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

var ErrCleanup = errors.New("键盘清理失败")

type Request struct {
	Keys     []string
	Text     string
	Clear    bool
	Commands <-chan string
	Pause    func() error
	Progress func(done, total int)
}

type heldKey struct {
	event input.DispatchKeyEventParams
	due   time.Time
}
type session struct {
	ctx         context.Context
	req         Request
	check       func(string, string) error
	held        []heldKey
	done, total int
}

func Run(ctx context.Context, req Request, clusters []string, check func(string, string) error) (err error) {
	s := session{ctx: ctx, req: req, check: check, total: len(clusters)}
	if len(req.Keys) > 0 {
		s.total = len(req.Keys)
	}
	if req.Clear {
		s.total = 1
	}
	defer func() {
		err = errors.Join(err, s.release())
		if err != nil {
			if len(req.Keys) > 0 {
				err = fmt.Errorf("已按下 %d/%d 个键，未自动重发：%w", s.done, s.total, err)
			} else if s.req.Clear {
				err = fmt.Errorf("清空操作核验 %d/1：%w", s.done, err)
			} else {
				err = fmt.Errorf("已核验 %d/%d 个字素簇：%w", s.done, s.total, err)
			}
		}
	}()
	if len(req.Keys) > 0 {
		return s.chord()
	}
	return s.typeText(clusters)
}

func (s *session) down(code string, hold time.Duration) error {
	var mask int64
	for _, key := range s.held {
		if key.event.Code == code {
			return errors.New("按键尚未释放")
		}
		mask |= layout[key.event.Code].modifier
	}
	event := keyEvent(code, mask)
	s.held = append(s.held, heldKey{event, time.Now().Add(hold)})
	ctx, cancel := context.WithTimeout(s.ctx, 3*time.Second)
	defer cancel()
	if _, err := chromedp.Call(ctx, input.DispatchKeyEvent, event); err != nil {
		return errors.New("按键结果未知，请核对页面")
	}
	return nil
}

func (s *session) up(index int) error {
	up := s.held[index].event
	s.held = slices.Delete(s.held, index, index+1)
	up.Type = kb.KeyUp
	up.Text, up.UnmodifiedText = "", ""
	up.Modifiers = 0
	for _, k := range s.held {
		up.Modifiers |= layout[k.event.Code].modifier
	}
	clean, cancel := context.WithTimeout(context.WithoutCancel(s.ctx), time.Second)
	defer cancel()
	if _, err := chromedp.Call(clean, input.DispatchKeyEvent, up); err != nil {
		return fmt.Errorf("%w，无法确认 %s 已释放", ErrCleanup, up.Code)
	}
	return nil
}

func (s *session) release() error {
	if len(s.held) == 0 {
		return nil
	}
	var err error
	for len(s.held) > 0 {
		err = errors.Join(err, s.up(len(s.held)-1))
	}
	return err
}

var paused = errors.New("已暂停")

// All deadlines use the monotonic component of time.Time. Also poll focus during long rests.
func (s *session) wait(until time.Time) error {
	for {
		if err := s.ctx.Err(); err != nil {
			return err
		}
		delay := min(time.Until(until), 100*time.Millisecond)
		if delay <= 0 {
			select {
			case cmd := <-s.req.Commands:
				if cmd == "pause" {
					return paused
				}
			default:
				return nil
			}
			continue
		}
		timer := time.NewTimer(delay)
		select {
		case <-s.ctx.Done():
			timer.Stop()
			return s.ctx.Err()
		case cmd := <-s.req.Commands:
			timer.Stop()
			if cmd == "pause" {
				return paused
			}
		case <-timer.C:
			if time.Now().Before(until) && !(s.done == s.total && len(s.req.Keys) > 0 && s.req.Keys[s.total-1] == "Tab") {
				if err := s.check("check", ""); err != nil {
					return err
				}
			}
		}
	}
}

func (s *session) resume() error {
	if err := s.release(); err != nil {
		return err
	}
	if err := s.req.Pause(); err != nil {
		return err
	}
	if err := s.ctx.Err(); err != nil {
		return err
	}
	return s.check("check", "")
}
func (s *session) progress() {
	s.done++
	if s.req.Progress != nil {
		s.req.Progress(s.done, s.total)
	}
}

func (s *session) chord() error {
	next := time.Now()
	for _, code := range s.req.Keys {
		err := s.wait(next)
		if err == paused {
			if err = s.resume(); err != nil {
				return err
			}
			if s.done != 0 {
				return errors.New("组合键在主键按下前中断，已释放修饰键，请核对后重试")
			}
		} else if err != nil {
			return err
		}
		if err = s.check("check", ""); err != nil {
			return err
		}
		at := time.Now()
		if err = s.down(code, 0); err != nil {
			return err
		}
		s.progress()
		if s.done == s.total {
			next = at.Add(dwell())
		} else {
			next = at.Add(transition())
		}
	}
	// Tab intentionally transfers focus. Only releases remain after the main down.
	tab := s.req.Keys[s.total-1] == "Tab"
	for len(s.held) > 0 {
		if err := s.wait(next); err == paused {
			return s.resume()
		} else if err != nil {
			return err
		}
		if !tab {
			if err := s.check("check", ""); err != nil {
				return err
			}
		}
		next = time.Now().Add(transition())
		if err := s.up(len(s.held) - 1); err != nil {
			return err
		}
	}
	return nil
}
