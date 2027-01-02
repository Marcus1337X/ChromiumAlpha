package main

import (
	"context"
	"github.com/Marcus1337X/ChromiumAlpha/internal/steps"
	"testing"
)

func TestNestedControl(t *testing.T) {
	guard := func(item, action string) steps.Node {
		return steps.Node{Name: steps.IfVariable, Variable: "当前内容", Operator: "等于", Text: item, Branches: []steps.Branch{{Label: "成立", Nodes: []steps.Node{{Name: action}}}, {Label: "否则"}}}
	}
	add := func(text string) steps.Node {
		return steps.Node{Name: steps.AppendVariable, Mode: "append", Variable: "收集", Text: text}
	}
	inner := steps.Node{Name: steps.Repeat, Count: "{{次数}}", Mode: "fixed", Seconds: "0", Branches: []steps.Branch{{Nodes: []steps.Node{add("{{当前内容}}${循环次数}")}}}}
	outer := steps.Node{Name: steps.Each, Text: "a\n\nskip\nb\nstop\nc", Separator: "换行", Mode: "fixed", Seconds: "0", Branches: []steps.Branch{{Nodes: []steps.Node{
		guard("skip", steps.Continue), guard("stop", steps.Break), inner, add("{{循环次数}}"),
	}}}}
	until := steps.Node{Name: steps.While, Count: "3", Check: steps.IfVariable, Variable: "次数", Operator: "大于", Text: "1", Mode: "fixed", Seconds: "0", Branches: []steps.Branch{{Nodes: []steps.Node{add("!"), {Name: steps.ReplaceVariable, Variable: "次数", Find: "2", Text: "1"}}}}}
	nodes := []steps.Node{outer, until}
	if err := steps.Validate(nodes); err != nil {
		t.Fatal(err)
	}
	vars, err := steps.NewVariables([]steps.Preset{{Name: "收集", Value: ">"}, {Name: "次数", Value: "2"}}, nodes)
	if err != nil {
		t.Fatal(err)
	}
	a := &App{dir: t.TempDir(), emit: func(string, any) {}}
	job := &task{ctx: context.Background(), nodes: nodes, variables: vars}
	if err = a.execute(job); err != nil {
		t.Fatal(err)
	}
	if got := *vars["收集"]; got != ">a1a21b1b23!" || len(vars) != 2 {
		t.Fatalf("unexpected scope: %q %+v", got, vars)
	}
	if err = steps.Validate([]steps.Node{{Name: steps.Break}}); err == nil {
		t.Fatal("accepted break outside a loop")
	}
	if _, err = until.MatchVariable(vars, "abc"); err == nil {
		t.Fatal("invalid number treated as false")
	}
}

func TestStopConditionWait(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	commands := make(chan string, 1)
	commands <- "pause"
	a := &App{dir: t.TempDir(), emit: func(_ string, v any) {
		if v.(status).State == "paused" {
			cancel()
		}
	}}
	job := &task{ctx: ctx, commands: commands}
	_, err := a.match(job, steps.Node{Name: steps.IfVariable, Variable: "a", Operator: "存在", Wait: "1"}, steps.Inputs{})
	if err != context.Canceled {
		t.Fatalf("cancel while paused: %v", err)
	}
}
