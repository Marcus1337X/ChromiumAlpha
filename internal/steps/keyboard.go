package steps

import (
	"context"
	"errors"

	"github.com/Marcus1337X/ChromiumAlpha/internal/element"
	"github.com/Marcus1337X/ChromiumAlpha/internal/element/keyboard"
)

func (n Node) validateKeys() error { return keyboard.Validate(n.Keys, n.Name == KeyCombo) }

func Keyboard(flow, tab context.Context, n Node, control keyboard.Request) error {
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
	case TypeText:
		control.Text = n.Text
	case ClearText:
		control.Clear = true
	case KeyCombo, SingleKey:
		if err := n.validateKeys(); err != nil {
			return err
		}
		control.Keys = n.Keys
		return element.Keyboard(ctx, nil, control)
	default:
		return errors.New("不支持的键盘操作")
	}
	return element.Keyboard(ctx, n.Element, control)
}
