package element

import (
	"context"
	"errors"
	"time"

	"github.com/Marcus1337X/ChromiumAlpha/internal/timeout"
)

// Wait observes DOM membership. A hidden element is still present.
func Wait(flow, tab context.Context, s *Spec, intent string) (string, error) {
	if tab == nil {
		return "", errors.New("请先启动环境")
	}
	if err := s.Validate(intent); err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(tab, timeout.Limit(tab))
	defer cancel()
	stop := context.AfterFunc(flow, cancel)
	defer stop()
	for first := true; ; first = false {
		var route route
		f, local, err := route.follow(ctx, s)
		var r Report
		if err == nil {
			r, err = f.resolve(f.ctx, local, "find")
		}
		route.close()
		if errors.Is(err, missingFrame) {
			r.Code = "SCOPE_MISSING"
			err = nil
		}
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
			return "", ctx.Err()
		case <-time.After(150 * time.Millisecond):
		}
	}
}
