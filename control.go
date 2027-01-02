package main

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/Marcus1337X/ChromiumAlpha/internal/steps"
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
	start, paused := time.Now(), t.paused
	for {
		if err := a.checkpoint(t); err != nil {
			return false, err
		}
		var ok bool
		if n.Kind() == steps.IfVariable {
			ok, err = n.MatchVariable(t.variables, expected)
		} else {
			ok, err = n.MatchPage(t.ctx, a.manager.Active(), expected)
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
	lane := 0
	if !ok {
		lane = 1
	}
	return a.runLane(t, n, lane)
}

type joinStep int

func (j joinStep) Error() string { return "汇入目标不在后续路径中" }

func (a *App) runLane(t *task, n steps.Node, lane int) error {
	selected := n.Branches[lane]
	t.path = append(t.path, blockStatus{ID: n.ID, Lane: lane, Progress: selected.Label})
	a.report(t, "running", n.DisplayName()+" · "+selected.Label+"，跳过"+n.Branches[1-lane].Label+"分支")
	err := a.sequence(t, selected.Nodes)
	t.path = t.path[:len(t.path)-1]
	if err != nil {
		return err
	}
	switch selected.Next {
	case 0:
		return nil
	case -1:
		a.report(t, "running", n.DisplayName()+" · "+selected.Label+"分支结束流程")
		return errEnd
	default:
		return joinStep(selected.Next)
	}
}

func (a *App) loop(t *task, n steps.Node, in steps.Inputs) error {
	var items []string
	var total int
	var err error
	if n.Name == steps.Each {
		var value string
		value, err = in.Expand(n.Text)
		if err == nil {
			items, err = n.Items(value)
		}
		total = len(items)
	} else {
		var count string
		count, err = in.Expand(n.Count)
		if err == nil {
			total, err = steps.ParseCount(count)
		}
	}
	if err != nil {
		return fmt.Errorf("%s：%w", n.DisplayName(), err)
	}
	// Restore the enclosing iteration even when leaving through a nested break.
	vars := t.variables
	index, limit, item := vars["循环次数"], vars["循环总数"], vars["当前内容"]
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
		restore("当前内容", item)
	}()
	resetOutputs(t, n)
	if total == 0 {
		a.report(t, "running", n.DisplayName()+" · 空列表，跳过循环")
		return nil
	}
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
		if n.Name == steps.Each {
			vars["当前内容"] = &items[i]
		}
		progress := number + "/" + totalText
		if n.Name == steps.While {
			progress = "第 " + number + " 轮"
			ok, err := a.match(t, n, steps.Inputs{Variables: vars, Script: a.scriptResolver(t)})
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
