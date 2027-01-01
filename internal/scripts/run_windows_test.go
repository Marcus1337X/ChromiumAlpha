package scripts

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestScriptOutput(t *testing.T) {
	dir := t.TempDir()
	for _, tc := range []struct{ source, value, log string }{
		{"print('第一行')\nprint(' 第二行 ')", "第一行\n 第二行 ", ""},
		{"result = 0\nprint('日志')\n123", "0", "日志"},
		{"print('调试')\nFalse", "False", "调试"},
		{"result = ''\nprint('日志')", "", "日志"},
		{"'Hello World'", "Hello World", ""},
		{"def generate():\n print('一次')\n return 42\ngenerate()", "42", "一次"},
		{"def main():\n print('一次')\n return 7\nresult = 8\nif __name__ == '__main__': main()", "7", "一次"},
		{"def main(): print('一次')\nf = main\nf()", "一次", ""},
		{"def main(x): return x\nmain('指定参数')", "指定参数", ""},
	} {
		r := Run(t.Context(), dir, tc.source)
		if r.Error != "" || r.Value != tc.value || r.Log != tc.log {
			t.Errorf("%s: %+v", tc.source, r)
		}
	}
}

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
