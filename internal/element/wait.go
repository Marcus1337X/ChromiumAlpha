package element

import (
	"context"
	"errors"
	"time"
)

// Wait observes DOM membership. A hidden element is still present.
func Wait(flow, tab context.Context, s *Spec, intent string) (string, error) {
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
	for first := true; ; first = false {
		r, err := w.resolve(ctx, s, "find")
		if err != nil {
			return "", err
		}
		code := r.Code
		switch code {
		case "OK":
			if intent == "appear" {
				return "", nil
			}
			code = "STILL_PRESENT"
		case "NOT_FOUND":
			if intent == "gone" {
				if first {
					return "初始未出现", nil
				}
				return "", nil
			}
		case "SCOPE_MISSING":
		default:
			return "", reason(code)
		}
		select {
		case <-ctx.Done():
			if flow.Err() != nil {
				return "", flow.Err()
			}
			if tab.Err() != nil {
				return "", reason("SESSION_LOST")
			}
			return "", reason(code)
		case <-time.After(150 * time.Millisecond):
		}
	}
}
