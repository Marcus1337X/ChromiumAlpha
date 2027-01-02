package steps

import "errors"

func (n Node) validateFailure() error {
	if n.IsLoop() || isCheck(n.Name) {
		if n.Failure != "" {
			return errors.New("判断和循环不支持失败处理")
		}
		return nil
	}
	if len(n.Branches) > 0 {
		return errors.New("普通操作不支持分支")
	}
	switch n.Failure {
	case "", "停止执行":
		return nil
	case "继续执行":
		if n.Name != Break && n.Name != Continue && n.Name != Stop && n.Name != Pause {
			return nil
		}
	}
	return errors.New("不支持此失败处理方式")
}
