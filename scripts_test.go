package main

import (
	"strings"
	"testing"
	"time"

	"github.com/Marcus1337X/ChromiumAlpha/internal/steps"
)

func TestScriptFlow(t *testing.T) {
	events := make(chan status, 10)
	a := &App{dir: t.TempDir(), emit: func(key string, data any) {
		if key == "execution" {
			events <- data.(status)
		}
	}}
	defer a.shutdown()
	resolve := a.scriptResolver(&task{scripts: map[string]string{"新脚本": ""}}, 0)
	if _, err := resolve("新脚本"); err == nil || !strings.Contains(err.Error(), "请先填写代码") {
		t.Fatalf("expected empty script warning, got %v", err)
	}
	script := Script{Name: "编号", Code: "import uuid\ndef main(): return str(uuid.uuid4())"}
	if a.SaveScripts([]Script{script}) == nil {
		t.Fatal("saved untested code")
	}
	if run, err := a.TestScript(script.Code); err != nil || run.Error != "" {
		t.Fatal(run, err)
	}
	if a.SaveScripts([]Script{{Name: script.Name, Code: script.Code + "\nprint(1)"}}) == nil {
		t.Fatal("saved modified code without a new test")
	}
	if err := a.SaveScripts([]Script{script}); err != nil {
		t.Fatal(err)
	}
	nodes := `[{"name":"清空变量","variable":"内容"},{"name":"追加变量","variable":"内容","mode":"append","text":"$[编号]/$[编号]/${姓名}"},{"name":"暂停环境"}]`
	if err := a.Start("test", nodes, false, []steps.Preset{{Name: "内容", Value: "初始值"}, {Name: "姓名", Value: "$[其他]"}}); err != nil {
		t.Fatal(err)
	}
	for {
		select {
		case s := <-events:
			if s.State == "running" {
				continue
			}
			if s.State != "paused" {
				t.Fatal(s.Logs)
			}
			parts := strings.Split(*s.Variables["内容"], "/")
			if len(parts) != 3 || parts[0] != parts[1] || len(parts[0]) != 36 || parts[2] != "$[其他]" {
				t.Fatal(parts)
			}
			return
		case <-time.After(10 * time.Second):
			t.Fatal("flow did not pause")
		}
	}
}
