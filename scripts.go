package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Marcus1337X/ChromiumAlpha/internal/scripts"
	"github.com/Marcus1337X/ChromiumAlpha/internal/timeout"
)

type Script struct {
	Name string `json:"name"`
	Code string `json:"code"`
}

func (a *App) Scripts() ([]Script, error) {
	data, err := os.ReadFile(filepath.Join(a.dir, "scripts.json"))
	if os.IsNotExist(err) {
		return []Script{}, nil
	}
	if err != nil {
		return nil, err
	}
	var list []Script
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, fmt.Errorf("无法读取脚本列表：%w", err)
	}
	return list, nil
}

func (a *App) SaveScripts(list []Script) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.job != nil || a.testing != nil || a.resetting {
		return errors.New("请先停止运行")
	}
	stored, err := a.Scripts()
	if err != nil {
		return err
	}
	previous := make(map[string]string, len(stored))
	for _, s := range stored {
		previous[s.Name] = s.Code
	}
	names := map[string]bool{}
	for _, s := range list {
		if strings.TrimSpace(s.Name) == "" || s.Name != strings.TrimSpace(s.Name) || strings.ContainsAny(s.Name, "[]\r\n") {
			return errors.New("请输入有效的脚本名称")
		}
		if names[s.Name] {
			return errors.New("脚本名称已存在")
		}
		names[s.Name] = true
		if code, exists := previous[s.Name]; exists && code == s.Code {
			continue
		}
		if strings.TrimSpace(s.Code) == "" || s.Code != a.testedCode {
			return fmt.Errorf("请先测试脚本「%s」，测试通过后再保存", s.Name)
		}
	}
	data, err := json.Marshal(list)
	if err != nil {
		return err
	}
	if err := a.save("scripts.json", data); err != nil {
		return err
	}
	a.testedCode = ""
	return nil
}

func (a *App) TestScript(code string) (scripts.Result, error) {
	a.mu.Lock()
	if a.job != nil || a.testing != nil || a.resetting || a.picker != nil {
		a.mu.Unlock()
		return scripts.Result{}, errors.New("请先结束当前操作")
	}
	a.testedCode = ""
	if strings.TrimSpace(code) == "" {
		a.mu.Unlock()
		return scripts.Result{}, errors.New("请输入脚本内容")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	a.testing = cancel
	a.mu.Unlock()
	result := scripts.Run(ctx, a.dir, code)
	a.mu.Lock()
	defer a.mu.Unlock()
	a.testing = nil
	if ctx.Err() != nil {
		result.Error = "已停止脚本"
	}
	if result.Error == "" {
		a.testedCode = code
	}
	return result, nil
}

func (a *App) StopScript() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.testing != nil {
		a.testing()
	}
}

// Capture each return value once per node, including references shared by
// the search and replacement fields. Never re-parse the returned string.
func (a *App) scriptResolver(t *task, limit time.Duration) func(string) (string, error) {
	var cache map[string]string
	return func(name string) (string, error) {
		if v, ok := cache[name]; ok {
			return v, nil
		}
		code, ok := t.scripts[name]
		if !ok {
			return "", fmt.Errorf("找不到脚本「%s」，请重新选择", name)
		}
		if strings.TrimSpace(code) == "" {
			return "", fmt.Errorf("脚本「%s」没有内容，请先填写代码", name)
		}
		result := scripts.Run(timeout.WithLimit(t.ctx, limit), a.dir, code)
		if t.ctx.Err() != nil {
			return "", t.ctx.Err()
		}
		if result.Error != "" {
			return "", fmt.Errorf("脚本「%s」：%s", name, result.Error)
		}
		if cache == nil {
			cache = map[string]string{}
		}
		cache[name] = result.Value
		return result.Value, nil
	}
}
