package main

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/Marcus1337X/ChromiumAlpha/internal/steps"
	"github.com/Marcus1337X/ChromiumAlpha/internal/timeout"
)

var (
	errEnd      = errors.New("流程已结束")
	errBreak    = errors.New("跳出循环")
	errContinue = errors.New("跳过本次")
)

type blockStatus struct {
	ID       int
	Lane     int
	Progress string
}

func (t *task) consume() error {
	t.executed++
	if t.executed > 10000 {
		return errors.New("本轮节点和循环执行次数超过 10000，已停止")
	}
	return nil
}
func (a *App) checkpoint(t *task) error {
	if err := t.ctx.Err(); err != nil {
		return err
	}
	select {
	case cmd := <-t.commands:
		if cmd == "pause" {
			return a.pause(t)
		}
	default:
	}
	return nil
}

// Expand once per decision so repeated observations never rerun a script.
func (a *App) match(t *task, n steps.Node, in steps.Inputs) (bool, error) {
	var expected string
	if n.NeedsValue() {
		var err error
		expected, err = in.Expand(n.Text)
		if err != nil {
			return false, err
		}
	}
	wait, err := n.WaitTime()
	if err != nil {
		return false, err
	}
	limit, err := n.TimeLimit()
	if err != nil {
		return false, err
	}
	start, paused := time.Now(), t.paused
	for {
		if err := a.checkpoint(t); err != nil {
			return false, err
		}
		var ok bool
		if n.Kind() == steps.IfVariable {
			ok, err = n.MatchVariable(t.variables, expected)
		} else {
			ok, err = n.MatchPage(t.ctx, timeout.WithLimit(a.manager.Active(), limit), expected)
		}
		left := wait - time.Since(start) + (t.paused - paused)
		if ok || err != nil || left <= 0 {
			return ok, err
		}
		if err := a.delay(t, min(left, 150*time.Millisecond)); err != nil {
			return false, err
		}
	}
}

// A skipped producer must never expose an earlier iteration's value.
func resetOutputs(t *task, n steps.Node) {
	for _, lane := range n.Branches {
		steps.Walk(lane.Nodes, func(child steps.Node) {
			switch child.Name {
			case steps.ReadText, steps.ReadURL, steps.ReadTitle:
				t.variables[child.Variable] = nil
			}
		})
	}
}

func (a *App) branch(t *task, n steps.Node, in steps.Inputs) error {
	resetOutputs(t, n)
	ok, err := a.match(t, n, in)
	if err != nil {
		return fmt.Errorf("%s：%w", n.DisplayName(), err)
	}
	if ok {
		return a.runLane(t, n, 0)
	}
	if err := a.runLane(t, n, 1); err != nil {
		return err
	}
	// Re-evaluate the original condition once against the updated page and variables.
	// The successful lane is shared. Never re-enter the recovery lane.
	t.current = n.ID
	if err := a.checkpoint(t); err != nil {
		return err
	}
	if err := t.consume(); err != nil {
		return err
	}
	t.path = append(t.path, blockStatus{ID: n.ID, Lane: 1, Progress: "复查原条件"})
	a.report(t, "running", n.DisplayName()+" · 复查原条件")
	ok, err = a.match(t, n, in)
	t.path = t.path[:len(t.path)-1]
	if err != nil {
		return fmt.Errorf("%s复查：%w", n.DisplayName(), err)
	}
	if ok {
		if n.ResumeOnMatch {
			a.report(t, "running", n.DisplayName()+" · 复查成功，直接汇入主流程")
			return nil
		}
		a.report(t, "running", n.DisplayName()+" · 复查成功，执行成功分支")
		return a.runLane(t, n, 0)
	}
	if n.SkipOnMiss {
		a.report(t, "running", n.DisplayName()+" · 复查失败，跳过步骤")
		return nil
	}
	a.report(t, "running", n.DisplayName()+" · 复查失败，结束流程")
	return errEnd
}

func (a *App) runLane(t *task, n steps.Node, lane int) error {
	selected := n.Branches[lane]
	t.path = append(t.path, blockStatus{ID: n.ID, Lane: lane, Progress: selected.Label})
	message := "执行" + selected.Label + "分支"
	a.report(t, "running", n.DisplayName()+" · "+message)
	err := a.sequence(t, selected.Nodes)
	t.path = t.path[:len(t.path)-1]
	if err != nil {
		return err
	}
	return nil
}

func (a *App) loop(t *task, n steps.Node, in steps.Inputs) error {
	count, err := in.Expand(n.Count)
	if err != nil {
		return fmt.Errorf("%s：%w", n.DisplayName(), err)
	}
	total, err := steps.ParseCount(count)
	if err != nil {
		return fmt.Errorf("%s：%w", n.DisplayName(), err)
	}
	// Restore the enclosing iteration even when leaving through a nested break.
	vars := t.variables
	index, limit := vars["循环次数"], vars["循环总数"]
	restore := func(name string, value *string) {
		if value == nil {
			delete(vars, name)
		} else {
			vars[name] = value
		}
	}
	defer func() {
		restore("循环次数", index)
		restore("循环总数", limit)
	}()
	resetOutputs(t, n)
	t.path = append(t.path, blockStatus{ID: n.ID})
	defer func() { t.path = t.path[:len(t.path)-1] }()
	totalText := strconv.Itoa(total)
	if n.Name == steps.While {
		delete(vars, "循环总数")
	} else {
		vars["循环总数"] = &totalText
	}
	for i := 0; i < total; i++ {
		t.current = n.ID
		if err := a.checkpoint(t); err != nil {
			return err
		}
		if err := t.consume(); err != nil {
			return err
		}
		if i > 0 {
			interval, err := n.Duration()
			if err != nil {
				return err
			}
			if err = a.delay(t, interval); err != nil {
				return err
			}
		}
		number := strconv.Itoa(i + 1)
		vars["循环次数"] = &number
		progress := number + "/" + totalText
		if n.Name == steps.While {
			progress = "第 " + number + " 轮"
			limit, err := n.TimeLimit()
			if err != nil {
				return err
			}
			ok, err := a.match(t, n, steps.Inputs{Variables: vars, Script: a.scriptResolver(t, limit)})
			if err != nil {
				return fmt.Errorf("%s：%w", n.DisplayName(), err)
			}
			if !ok {
				a.report(t, "running", n.DisplayName()+" · 条件不成立，结束循环")
				return nil
			}
		}
		if i > 0 {
			resetOutputs(t, n)
		}
		t.path[len(t.path)-1].Progress = progress
		a.report(t, "running", n.DisplayName()+" · "+progress)
		err = a.sequence(t, n.Branches[0].Nodes)
		switch err {
		case errBreak:
			return nil
		case nil, errContinue:
		default:
			return err
		}
	}
	t.current = n.ID
	if n.Name == steps.While {
		a.report(t, "running", n.DisplayName()+" · 已达到最大次数 "+totalText)
	}
	return nil
}
