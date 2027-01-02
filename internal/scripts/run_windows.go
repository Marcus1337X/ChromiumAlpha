// Package scripts runs trusted user code with the desktop user's permissions.
package scripts

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/Marcus1337X/ChromiumAlpha/internal/timeout"
	"golang.org/x/sys/windows"
)

//go:embed runner.py
var runner string

type Result struct {
	Value string `json:"value"`
	Log   string `json:"log"`
	Error string `json:"error"`
}

type capture struct {
	data      []byte
	limit     int
	truncated bool
}

func (c *capture) Write(b []byte) (int, error) {
	n := min(len(b), c.limit-len(c.data))
	c.data = append(c.data, b[:n]...)
	if n < len(b) {
		c.truncated = true
	}
	return len(b), nil
}

// Python blocks on stdin until it belongs to the job. Closing the job also
// stops subprocesses when execution finishes, is cancelled or times out.
func execute(ctx context.Context, exe, code string, out, log io.Writer) error {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(job)
	var limits windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	limits.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if _, err = windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&limits)), uint32(unsafe.Sizeof(limits))); err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, exe, "-I", "-X", "utf8", "-u", "-c", runner)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW}
	cmd.Stdout, cmd.Stderr = out, log
	cmd.WaitDelay = time.Second
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	defer in.Close()
	if err = cmd.Start(); err != nil {
		return err
	}
	handle, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(cmd.Process.Pid))
	if err == nil {
		err = windows.AssignProcessToJobObject(job, handle)
		windows.CloseHandle(handle)
	}
	if err == nil {
		_, err = io.WriteString(in, code)
	}
	in.Close()
	if err != nil {
		cmd.Process.Kill()
		cmd.Wait()
		return err
	}
	return cmd.Wait()
}

func Run(parent context.Context, dir, code string) Result {
	ctx, cancel := context.WithTimeout(parent, timeout.Limit(parent))
	defer cancel()
	exe, err := interpreter(dir)
	if err != nil {
		return Result{Error: fmt.Sprintf("无法准备 Python 环境：%v", err)}
	}
	out, log := capture{limit: 4 << 20}, capture{limit: 64 << 10}
	err = execute(ctx, exe, code, &out, &log)
	result := Result{Log: strings.TrimRight(string(log.data), "\r\n")}
	if log.truncated {
		result.Log += "\n日志过长，已截断"
	}
	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		result.Error = fmt.Sprintf("脚本运行超时（%g 秒）", timeout.Limit(parent).Seconds())
	case ctx.Err() != nil:
		result.Error = "已停止脚本"
	case err != nil:
		result.Error = "脚本运行失败，详情请在脚本列表中测试"
		if result.Log == "" {
			result.Error = fmt.Sprintf("脚本运行失败：%v", err)
		}
	case out.truncated:
		result.Error = "脚本返回值超过 4 MB"
	case json.Unmarshal(out.data, &result.Value) != nil:
		result.Error = "未收到有效输出，请检查脚本"
	}
	return result
}
