package keyboard

import (
	"context"
	"errors"
	"time"

	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

// Only unmodified printable keys on the US layout can safely overlap.
// Shifted symbols, controls and multi-code-point clusters are committed verbatim.
func textKey(cluster string) string {
	if len(cluster) != 1 || cluster[0] < 32 || cluster[0] > 126 {
		return ""
	}
	key := kb.Keys[rune(cluster[0])]
	if key == nil || key.Shift || key.Text != cluster {
		return ""
	}
	return key.Code
}

// Release due keys before the next down. Allow at most two keys and 32ms of overlap.
func (s *session) before(next time.Time, code string) error {
	for {
		due := next
		release := -1
		for i, k := range s.held {
			if code == "" || code == k.event.Code || len(s.held) > 1 || !k.due.After(time.Now()) || k.due.Before(due) || k.due.Sub(next) > 32*time.Millisecond {
				if release < 0 || k.due.Before(due) {
					due = k.due
					release = i
				}
			}
		}
		if err := s.wait(due); err == paused {
			if err = s.resume(); err != nil {
				return err
			}
			return nil
		} else if err != nil {
			return err
		}
		if err := s.check("check", ""); err != nil {
			return err
		}
		if release < 0 {
			return nil
		}
		if err := s.up(release); err != nil {
			return err
		}
	}
}

func (s *session) typeText(clusters []string) error {
	if s.req.Clear {
		clusters = []string{""}
	}
	rhythm := newRhythm()
	next := time.Now()
	var previous string
	for i, cluster := range clusters {
		code := textKey(cluster)
		if s.req.Clear {
			code = "Backspace"
		}
		if i > 0 {
			next = next.Add(rhythm.interval(previous, cluster, i, s.total, code == ""))
		}
		if err := s.before(next, code); err != nil {
			return err
		}
		if s.req.Clear {
			if err := s.check("select", ""); err != nil {
				return err
			}
		}
		// Rebase a late deadline rather than sending a burst of overdue input.
		now := time.Now()
		if now.Sub(next) > 8*time.Millisecond {
			next = now
		}
		if code != "" {
			if err := s.down(code, dwell()); err != nil {
				return err
			}
		} else {
			call, cancel := context.WithTimeout(s.ctx, 3*time.Second)
			_, err := chromedp.Call(call, input.InsertText, input.InsertTextParams{Text: cluster})
			cancel()
			if err != nil {
				return errors.New("文本提交结果未知，请核对页面")
			}
		}
		if err := s.check("advance", cluster); err != nil {
			return err
		}
		s.progress()
		previous = cluster
	}
	if err := s.before(time.Now(), ""); err != nil {
		return err
	}
	// Allow handlers scheduled by the last input or keyup to finish before committing.
	if err := s.before(time.Now().Add(45*time.Millisecond), ""); err != nil {
		return err
	}
	return s.check("finish", "")
}
