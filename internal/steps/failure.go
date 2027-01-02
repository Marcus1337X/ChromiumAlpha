package steps

import (
	"errors"
	"strconv"
	"time"
)

func validDestination(id int, paths [][]Node) bool {
	if id == -1 {
		return true
	}
	for _, path := range paths {
		for _, n := range path {
			if n.ID == id {
				return true
			}
			if n.Name == Stop || n.Name == Break || n.Name == Continue {
				break
			}
		}
	}
	return false
}

func (n Node) RetrySettings() (int, time.Duration, error) {
	count, err := strconv.Atoi(n.Retries)
	if err != nil || count < 1 || count > 5 {
		return 0, 0, errors.New("重试次数须为 1 至 5 的整数")
	}
	d, err := parseSeconds(n.RetryDelay)
	return count, d, err
}

func (n Node) validateFailure() error {
	if n.IsLoop() || isCheck(n.Name) {
		if n.Failure != "" {
			return errors.New("判断和循环不支持失败处理")
		}
		return nil
	}
	if n.Name == Stop || n.Name == Break || n.Name == Continue || n.Name == Pause {
		if n.Failure != "" || len(n.Branches) > 0 {
			return errors.New("控制节点不支持失败处理")
		}
		return nil
	}
	if n.Failure == "异常分支" {
		if len(n.Branches) != 2 || n.Branches[0].Label != "成功" || n.Branches[1].Label != "失败" {
			return errors.New("成功或失败分支不完整")
		}
		return nil
	}
	if len(n.Branches) > 0 {
		return errors.New("请检查失败处理方式")
	}
	switch n.Failure {
	case "", "停止执行", "继续执行":
		return nil
	case "重试操作":
		switch n.Name {
		case ReadText, ReadURL, ReadTitle, Appear, Gone, Loaded:
			_, _, err := n.RetrySettings()
			return err
		}
	}
	return errors.New("不支持此失败处理方式")
}
