package scripts

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestRun(t *testing.T) {
	dir := t.TempDir()
	r := Run(t.Context(), dir, `def main():
    print("日志")
    return "  中文\n{{名字}} "`)
	if r.Error != "" || r.Value != "  中文\n{{名字}} " || r.Log != "日志" {
		t.Fatal(r)
	}
	r = Run(t.Context(), dir, "def main(): pass")
	if r.Error == "" || !strings.Contains(r.Log, "return") {
		t.Fatal(r)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	timer := time.AfterFunc(300*time.Millisecond, cancel)
	defer timer.Stop()
	r = Run(ctx, dir, "import time\ndef main(): time.sleep(10)")
	if r.Error != "已停止脚本" {
		t.Fatal(r)
	}
}
