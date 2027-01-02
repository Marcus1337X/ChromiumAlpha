package main

import (
	"errors"
	"fmt"
	"time"

	"github.com/Marcus1337X/ChromiumAlpha/internal/element/keyboard"
	"github.com/Marcus1337X/ChromiumAlpha/internal/steps"
)

// Handle only this operation's failure. Errors from a recovery lane must
// propagate normally, never re-enter the same handler.
func (a *App) operation(t *task, n steps.Node, in steps.Inputs) error {
	switch n.Name {
	case steps.ReadText, steps.ReadTitle, steps.ReadURL:
		t.variables[n.Variable] = nil
	}
	var retries int
	var interval time.Duration
	if n.Failure == "异常处理" {
		resetOutputs(t, n)
		retries = 1
	} else if n.Failure == "重试操作" {
		var err error
		retries, interval, err = n.RetrySettings()
		if err != nil {
			return err
		}
	}
	for attempt := 0; ; attempt++ {
		err := a.perform(t, n, in)
		if err == errEnd || errors.Is(err, keyboard.ErrCleanup) || t.ctx.Err() != nil {
			return err
		}
		if err == nil {
			return nil
		}
		if n.Failure != "继续执行" && attempt >= retries {
			if n.Failure == "异常处理" {
				return fmt.Errorf("重试失败，结束流程：%w", err)
			}
			return err
		}
		a.report(t, "running", fmt.Sprintf("%s · %s", err, n.Failure))
		t.progress = ""
		if err := a.checkpoint(t); err != nil {
			return err
		}
		switch n.Failure {
		case "继续执行":
			return nil
		case "异常处理":
			if err := a.runLane(t, n, 0); err != nil {
				return err
			}
			t.current = n.ID
		default:
			if err := a.delay(t, interval); err != nil {
				return err
			}
		}
		if err := a.checkpoint(t); err != nil {
			return err
		}
		if err := t.consume(); err != nil {
			return err
		}
		a.report(t, "running", fmt.Sprintf("%s · 重试 %d/%d", n.DisplayName(), attempt+1, retries))
	}
}
