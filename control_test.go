package main

import (
	"context"
	"github.com/Marcus1337X/ChromiumAlpha/internal/steps"
	"testing"
)

func TestNestedControl(t *testing.T) {
	guard := func(item, action string) steps.Node {
		return steps.Node{Name: steps.IfVariable, Variable: "循环次数", Operator: "不等于", Text: item, Branches: []steps.Branch{{Label: "成立"}, {Label: "不成立", Nodes: []steps.Node{{Name: action}}}}}
	}
	add := func(text string) steps.Node {
		return steps.Node{Name: steps.AppendVariable, Mode: "append", Variable: "收集", Text: text}
	}
	inner := steps.Node{Name: steps.Repeat, Count: "{{次数}}", Mode: "fixed", Seconds: "0", Branches: []steps.Branch{{Nodes: []steps.Node{add("{{循环总数}}${循环次数}")}}}}
	outer := steps.Node{Name: steps.Repeat, Count: "5", Mode: "fixed", Seconds: "0", Branches: []steps.Branch{{Nodes: []steps.Node{
		guard("2", steps.Continue), guard("4", steps.Break), inner, add("{{循环次数}}"),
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
	if got := *vars["收集"]; got != ">2122121223!" || len(vars) != 2 {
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

func TestFinalRecovery(t *testing.T) {
	a := &App{dir: t.TempDir(), emit: func(string, any) {}}
	add := func(text string) steps.Node {
		return steps.Node{Name: steps.AppendVariable, Mode: "append", Variable: "结果", Text: text}
	}
	check := func(expected string) steps.Node {
		return steps.Node{Name: steps.IfVariable, Variable: "状态", Operator: "等于", Text: expected, Branches: []steps.Branch{{Label: "成立"}, {Label: "不成立"}}}
	}
	final := check("补救成功")
	final.Secondary = true
	final.Branches[0].Nodes = []steps.Node{add("成")}
	first := check("正常")
	first.Branches[0].Nodes = []steps.Node{add("通")}
	first.Branches[1].Nodes = []steps.Node{add("救"), final}
	nodes := []steps.Node{first, add("后")}
	run := func(state, want string) {
		t.Helper()
		if err := steps.Validate(nodes); err != nil {
			t.Fatal(err)
		}
		value := ">"
		job := &task{ctx: context.Background(), nodes: nodes, variables: steps.Variables{"结果": &value, "状态": &state}}
		if err := a.execute(job); err != nil || *job.variables["结果"] != want {
			t.Fatal(state, *job.variables["结果"], err)
		}
	}
	run("正常", ">通后")
	run("补救成功", ">救成后")
	run("失败", ">救")
	last := check("最后成功")
	last.Secondary = true
	last.Branches[0].Nodes = []steps.Node{add("成")}
	final.Branches[1].Nodes = []steps.Node{add("再救"), last}
	run("补救成功", ">救成后")
	run("最后成功", ">救再救成后")
	run("失败", ">救再救")
	last.Branches[1].Nodes = []steps.Node{add("禁止")}
	if steps.Validate(nodes) == nil {
		t.Fatal("accepted steps after final miss")
	}
	first.Branches[1].Nodes = []steps.Node{add("救")}
	run("补救成功", ">救")
}
