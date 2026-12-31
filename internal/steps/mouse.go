package steps

import (
	"context"
	"errors"
	"strconv"

	"github.com/Marcus1337X/ChromiumAlpha/internal/element"
)

func (n Node) wheel() (float64, error) {
	d, err := strconv.ParseUint(n.Distance, 10, 31)
	if err != nil || d == 0 {
		return 0, errors.New("请输入正整数像素值")
	}
	switch n.Direction {
	case "up":
		return -float64(d), nil
	case "down":
		return float64(d), nil
	default:
		return 0, errors.New("请选择滚动方向")
	}
}

func Mouse(flow, tab context.Context, n Node) error {
	if tab == nil {
		return errors.New("请先启动环境")
	}
	ctx, cancel := context.WithCancel(tab)
	defer cancel()
	stop := context.AfterFunc(flow, cancel)
	defer stop()
	if flow.Err() != nil {
		return flow.Err()
	}
	switch n.Name {
	case Scroll:
		delta, err := n.wheel()
		if err != nil {
			return err
		}
		return element.Wheel(ctx, delta)
	case Drag:
		return element.Drag(ctx, n.Element, n.Destination)
	case Click, DoubleClick, RightClick, Hover:
		return element.Execute(ctx, n.Element, "")
	default:
		return errors.New("不支持的鼠标操作")
	}
}
