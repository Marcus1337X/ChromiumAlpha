package steps

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/Marcus1337X/ChromiumAlpha/internal/element"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

type physicalKey struct {
	key, shifted           string
	vk, modifier, location int64
	printable              bool
}

// Persist KeyboardEvent.code so left/right modifiers and the numeric keypad stay distinct.
var keyboard = func() map[string]physicalKey {
	layout := make(map[string]physicalKey)
	for r := rune(' '); r <= '~'; r++ {
		k := kb.Keys[r]
		key := layout[k.Code]
		if k.Shift {
			key.shifted = k.Key
		} else {
			key.key, key.vk, key.printable = k.Key, k.Windows, true
		}
		layout[k.Code] = key
	}
	const special = kb.Escape + kb.Backspace + kb.Tab + kb.Enter + kb.CapsLock + kb.ContextMenu +
		kb.PrintScreen + kb.ScrollLock + kb.Pause + kb.Insert + kb.Home + kb.PageUp + kb.Delete +
		kb.End + kb.PageDown + kb.ArrowUp + kb.ArrowLeft + kb.ArrowDown + kb.ArrowRight + kb.NumLock
	for _, r := range special {
		k := kb.Keys[r]
		layout[k.Code] = physicalKey{key: k.Key, vk: k.Windows}
	}
	for i := 1; i <= 12; i++ {
		key := "F" + strconv.Itoa(i)
		layout[key] = physicalKey{key: key, vk: int64(111 + i)}
	}
	for name, key := range map[string]physicalKey{
		"Control": {vk: 17, modifier: 2}, "Shift": {vk: 16, modifier: 8}, "Alt": {vk: 18, modifier: 1}, "Meta": {vk: 91, modifier: 4},
	} {
		key.key = name
		key.location = 1
		layout[name+"Left"] = key
		key.location = 2
		if name == "Meta" {
			key.vk = 92
		}
		layout[name+"Right"] = key
	}
	for i := 0; i < 10; i++ {
		n := strconv.Itoa(i)
		layout["Numpad"+n] = physicalKey{key: n, vk: int64(96 + i), printable: true}
	}
	for code, key := range map[string]physicalKey{
		"Multiply": {key: "*", vk: 106}, "Add": {key: "+", vk: 107}, "Subtract": {key: "-", vk: 109}, "Decimal": {key: ".", vk: 110}, "Divide": {key: "/", vk: 111},
	} {
		key.printable = true
		layout["Numpad"+code] = key
	}
	layout["NumpadEnter"] = layout["Enter"]
	return layout
}()

func (n Node) validateKeys() error {
	if n.Name == SingleKey && len(n.Keys) != 1 {
		return errors.New("请选择一个按键")
	}
	if n.Name == KeyCombo && len(n.Keys) < 2 {
		return errors.New("请至少选择两个按键")
	}
	seen := make(map[string]bool)
	for _, code := range n.Keys {
		if _, ok := keyboard[code]; !ok || seen[code] {
			return errors.New("按键无效或重复，请重新选择")
		}
		seen[code] = true
	}
	return nil
}

func Keyboard(flow, tab context.Context, n Node) (err error) {
	if tab == nil {
		return errors.New("请先启动环境")
	}
	ctx, cancel := context.WithTimeout(tab, 5*time.Second)
	defer cancel()
	stop := context.AfterFunc(flow, cancel)
	defer stop()
	if flow.Err() != nil {
		return flow.Err()
	}
	// The managed tab may have an active editor without OS window focus.
	// Emulate page focus without bringing Chrome to the foreground.
	if _, err = chromedp.Call(ctx, emulation.SetFocusEmulationEnabled, emulation.SetFocusEmulationEnabledParams{Enabled: true}); err != nil {
		return errors.New("无法聚焦流程网页，请检查浏览器连接")
	}
	defer func() {
		clean, stop := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
		defer stop()
		if _, e := chromedp.Call(clean, emulation.SetFocusEmulationEnabled, emulation.SetFocusEmulationEnabledParams{}); e != nil && err == nil {
			err = errors.New("网页焦点未恢复，请检查浏览器连接")
		}
	}()
	if n.Name == TypeText || n.Name == ClearText {
		if n.Element != nil {
			return element.Execute(ctx, n.Element, n.Text)
		}
		return element.EditFocused(ctx, n.Name == ClearText, n.Text)
	}
	return pressKeys(ctx, n.Keys)
}

func pressKeys(ctx context.Context, codes []string) (err error) {
	var modifiers int64
	held := make([]input.DispatchKeyEventParams, 0, len(codes))
	defer func() {
		// A stopped flow must not leave a modifier held for the next node.
		clean, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
		defer cancel()
		for i := len(held) - 1; i >= 0; i-- {
			up := held[i]
			up.Type = kb.KeyUp
			up.Text, up.UnmodifiedText = "", ""
			up.Modifiers = 0
			if i > 0 {
				up.Modifiers = held[i-1].Modifiers
			}
			if _, e := chromedp.Call(clean, input.DispatchKeyEvent, up); e != nil && err == nil {
				err = errors.New("按键释放失败，请检查浏览器连接")
			}
		}
	}()
	for _, code := range codes {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		k := keyboard[code]
		modifiers |= k.modifier
		pad := strings.HasPrefix(code, "Numpad") || code == "NumLock"
		down := input.DispatchKeyEventParams{Type: kb.KeyRawDown, Code: code, Key: k.key, WindowsVirtualKeyCode: k.vk, Modifiers: modifiers, Location: k.location, IsKeypad: &pad}
		if modifiers&int64(kb.ModifierShift) != 0 && k.shifted != "" {
			down.Key = k.shifted
		}
		if modifiers & ^int64(kb.ModifierShift) == 0 {
			if k.printable {
				down.Text = down.Key
				down.UnmodifiedText = k.key
			}
			if k.key == "Enter" {
				down.Text = "\r"
				down.UnmodifiedText = "\r"
			}
			if down.Text != "" {
				down.Type = kb.KeyDown
			}
		}
		held = append(held, down)
		if _, e := chromedp.Call(ctx, input.DispatchKeyEvent, down); e != nil {
			return errors.New("按键可能已生效，请检查当前页面")
		}
	}
	return nil
}
