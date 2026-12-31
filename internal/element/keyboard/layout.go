package keyboard

import (
	"errors"
	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp/kb"
	"strconv"
	"strings"
)

type physicalKey struct {
	key, shifted           string
	vk, modifier, location int64
	printable              bool
}

// Persist KeyboardEvent.code so left/right modifiers and the numeric keypad stay distinct.
var layout = func() map[string]physicalKey {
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

func Validate(codes []string, combo bool) error {
	if !combo && len(codes) != 1 {
		return errors.New("请选择一个按键")
	}
	if combo && len(codes) < 2 {
		return errors.New("请至少选择两个按键")
	}
	var mask int64
	for i, code := range codes {
		key, ok := layout[code]
		if !ok {
			return errors.New("当前美式键盘不支持此按键")
		}
		if !combo {
			return nil
		}
		if i == len(codes)-1 {
			if key.modifier != 0 {
				return errors.New("组合键最后需要一个非修饰键")
			}
			if mask&2 != 0 && mask&1 != 0 && code == "Delete" || mask&1 != 0 && (code == "Tab" || code == "F4") || mask&4 != 0 && code == "KeyL" {
				return errors.New("网页无法执行该系统快捷键")
			}
		} else {
			if key.modifier == 0 {
				return errors.New("请先选择修饰键，最后选择一个主键")
			}
			if mask&key.modifier != 0 {
				return errors.New("同类修饰键只能选择一个")
			}
			mask |= key.modifier
		}
	}
	return nil
}

func keyEvent(code string, modifiers int64) input.DispatchKeyEventParams {
	k := layout[code]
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

	return down
}
