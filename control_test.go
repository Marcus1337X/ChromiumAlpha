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

func TestRecoveryRoutes(t *testing.T) {
	a := &App{dir: t.TempDir(), emit: func(string, any) {}}
	add := func(id int, value string) steps.Node {
		return steps.Node{ID: id, Name: steps.AppendVariable, Mode: "append", Variable: "结果", Text: value}
	}
	run := func(nodes ...steps.Node) (string, error) {
		if err := steps.Validate(nodes); err != nil {
			return "", err
		}
		v, err := steps.NewVariables([]steps.Preset{{Name: "结果", Value: ">"}}, nodes)
		if err != nil {
			return "", err
		}
		job := &task{ctx: context.Background(), nodes: nodes, variables: v}
		err = a.execute(job)
		return *v["结果"], err
	}
	guarded := add(1, "{{缺失}}")
	guarded.Failure = "异常分支"
	guarded.Branches = []steps.Branch{{Label: "成功", Nodes: []steps.Node{add(2, "S")}}, {Label: "失败", Nodes: []steps.Node{add(3, "F")}, Next: -1}}
	loop := steps.Node{ID: 4, Name: steps.Repeat, Count: "2", Mode: "fixed", Seconds: "0", Branches: []steps.Branch{{Nodes: []steps.Node{guarded}}}}
	if got, err := run(loop, add(5, "skip"), add(6, "done")); err != nil || got != ">F" {
		t.Fatal(got, err)
	}
	guarded.Branches[1].Next = 0
	if got, err := run(loop, add(6, "done")); err != nil || got != ">FFdone" {
		t.Fatal(got, err)
	}
	guarded.Text = "A"
	if got, err := run(guarded, add(6, "done")); err != nil || got != ">ASdone" {
		t.Fatal(got, err)
	}
	guarded.Branches[0].Nodes[0].Text = "{{缺失}}"
	if got, err := run(guarded, add(6, "done")); err == nil || got != ">A" {
		t.Fatal("child error re-entered handler", got, err)
	}
	guarded.Branches[1].Next = 6
	if steps.Validate([]steps.Node{guarded, add(6, "done")}) == nil {
		t.Fatal("accepted retired jump destination")
	}
	if steps.Validate([]steps.Node{{Name: steps.Open, URL: "example.com", Failure: "重试操作", Retries: "2", RetryDelay: "0"}}) == nil {
		t.Fatal("accepted unsafe retry")
	}
}

func TestBoundedRetry(t *testing.T) {
	a := &App{dir: t.TempDir(), emit: func(string, any) {}}
	read := steps.Node{Name: steps.ReadTitle, Variable: "标题", Failure: "重试操作", Retries: "2", RetryDelay: "0"}
	value := "旧值"
	job := &task{ctx: context.Background(), nodes: []steps.Node{read}, variables: steps.Variables{"标题": &value}}
	if err := a.execute(job); err == nil || job.executed != 3 || job.variables["标题"] != nil {
		t.Fatal(err, job.executed, job.variables)
	}
}
