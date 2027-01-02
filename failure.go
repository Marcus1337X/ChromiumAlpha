package main

import (
	"errors"
	"fmt"
	"time"

	"github.com/Marcus1337X/ChromiumAlpha/internal/element/keyboard"
	"github.com/Marcus1337X/ChromiumAlpha/internal/steps"
)

func (a *App) operation(t *task, n steps.Node, in steps.Inputs, limit time.Duration) error {
	switch n.Name {
	case steps.ReadText, steps.ReadTitle, steps.ReadURL:
		t.variables[n.Variable] = nil
	}
	err := a.perform(t, n, in, limit)
	if err == nil || n.Failure != "继续执行" || err == errEnd || errors.Is(err, keyboard.ErrCleanup) || t.ctx.Err() != nil {
		return err
	}
	a.report(t, "running", fmt.Sprintf("%s · 继续执行", err))
	t.progress = ""
	return nil
}
