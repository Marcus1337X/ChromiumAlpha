package steps

import (
	"errors"
	"strconv"
	"time"
)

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
	if n.Name == Break || n.Name == Continue {
		if n.Failure != "" || len(n.Branches) > 0 {
			return errors.New("控制节点不支持失败处理")
		}
		return nil
	}
	if n.Failure == "异常处理" {
		if len(n.Branches) != 1 || n.Branches[0].Label != "异常处理" || n.Branches[0].Next != 0 {
			return errors.New("异常处理分支无效")
		}
		return nil
	}
	if len(n.Branches) > 0 {
		return errors.New("请检查失败处理方式")
	}
	switch n.Failure {
	case "继续执行":
		if n.Name == Stop || n.Name == Pause {
			return errors.New("环境控制不能忽略失败")
		}
		return nil
	case "", "停止执行":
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
