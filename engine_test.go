package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

func TestBrowserFlow(t *testing.T) {
	exe := os.Getenv("CHROME_TEST_EXE")
	if exe == "" {
		t.Skip("set CHROME_TEST_EXE to run real-browser tests")
	}
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Log("Workflow request", r.Host, r.URL.Path)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><meta charset=utf-8><input value="old"><button onclick="document.body.append(document.querySelector('input').value)">OK</button>`)
	}))
	defer site.Close()
	events := make(chan status, 32)
	snapshot := false
	a := &App{dir: t.TempDir(), exe: exe, emit: func(name string, v any) {
		if name == "snapshot" {
			snapshot = strings.HasPrefix(v.(string), "iVBOR")
			return
		}
		events <- v.(status)
	}}
	defer a.shutdown()
	initial, err := a.connect(true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := chromedp.Run(initial, chromedp.Navigate("chrome://settings/languages")); err != nil {
		t.Fatal(err)
	}
	await := func(state, detail string) {
		t.Helper()
		timeout := time.After(40 * time.Second)
		for {
			select {
			case s := <-events:
				msg := s.Logs[len(s.Logs)-1]
				t.Log(s.State, msg)
				if s.State == "failed" {
					t.Fatal(msg)
				}
				if s.State == state && strings.Contains(msg, detail) {
					return
				}
			case <-timeout:
				t.Fatal("timeout", state, detail)
			}
		}
	}
	nodes := fmt.Sprintf(`[
 {"name":"打开网页","url":%q},{"name":"等待加载"},{"name":"等待元素","selector":"input"},
 {"name":"输入文本","selector":"input","text":"Chrome测试"},{"name":"点击元素","selector":"button"},
 {"name":"条件判断","condition":"文本匹配","text":"Chrome测试","branches":[
 {"nodes":[{"name":"定时等待","seconds":1}]},{"nodes":[{"name":"结束流程"}]}]},
 {"name":"结束流程"}]`, strings.Replace(site.URL, "127.0.0.1", "localhost", 1))
	if err := a.Start("test", nodes, true, time.Now().Add(150*time.Millisecond).UnixMilli()); err != nil {
		t.Fatal(err)
	}
	await("scheduled", "")
	await("running", "执行 定时等待")
	if !snapshot {
		t.Fatal("expected PNG snapshot")
	}
	if err := a.Control("test", "pause"); err != nil {
		t.Fatal(err)
	}
	await("paused", "")
	if a.Start("other", nodes, true, 0) == nil {
		t.Fatal("second task accepted while paused")
	}
	if err := a.Control("test", "inspect"); err != nil {
		t.Fatal(err)
	}
	await("connecting", "")
	await("paused", "")
	if err := a.manager.Close(); err != nil {
		t.Fatal(err)
	}
	await("disconnected", "")
	if err := a.Control("test", "inspect"); err != nil {
		t.Fatal(err)
	}
	await("paused", "")
	if err := a.Control("test", "restore"); err != nil {
		t.Fatal(err)
	}
	await("connecting", "重新打开")
	await("paused", "")
	if err := a.Control("test", "resume"); err != nil {
		t.Fatal(err)
	}
	await("completed", "")
	if err := a.Start("test", `[{"name":"定时等待","seconds":20}]`, false, 0); err != nil {
		t.Fatal(err)
	}
	await("running", "执行 定时等待")
	if err := a.Control("test", "stop"); err != nil {
		t.Fatal(err)
	}
	await("stopped", "")
}
