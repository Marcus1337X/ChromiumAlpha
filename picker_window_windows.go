package main

import (
	"context"
	"errors"
	"runtime"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32          = windows.NewLazySystemDLL("user32.dll")
	findWindow      = user32.NewProc("FindWindowExW")
	createWindow    = user32.NewProc("CreateWindowExW")
	destroyWindow   = user32.NewProc("DestroyWindow")
	windowRect      = user32.NewProc("GetWindowRect")
	windowDPI       = user32.NewProc("GetDpiForWindow")
	isMinimized     = user32.NewProc("IsIconic")
	positionWindow  = user32.NewProc("SetWindowPos")
	peekMessage     = user32.NewProc("PeekMessageW")
	dispatchMessage = user32.NewProc("DispatchMessageW")
	sendMessage     = user32.NewProc("SendMessageW")
	dwmAttribute    = windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmGetWindowAttribute")
)

func pickerWindow(pid uint32) uintptr {
	class, _ := windows.UTF16PtrFromString("Chrome_WidgetWin_1")
	var hwnd uintptr
	for {
		hwnd, _, _ = findWindow.Call(0, hwnd, uintptr(unsafe.Pointer(class)), 0)
		if hwnd == 0 {
			return 0
		}
		var owner uint32
		windows.GetWindowThreadProcessId(windows.HWND(hwnd), &owner)
		if owner == pid && windows.IsWindowVisible(windows.HWND(hwnd)) {
			return hwnd
		}
	}
}

// DWM caption bounds are window-relative. Chrome can draw its own caption
// buttons, in which case use the visible frame and three 46-DIP controls.
func cancelBounds(owner uintptr) (windows.Rect, bool) {
	var frame, buttons windows.Rect
	ok, _, _ := windowRect.Call(owner, uintptr(unsafe.Pointer(&frame)))
	minimized, _, _ := isMinimized.Call(owner)
	if ok == 0 || minimized != 0 {
		return windows.Rect{}, false
	}
	dpi, _, _ := windowDPI.Call(owner)
	px := func(value int32) int32 { return (value*int32(dpi) + 48) / 96 }
	hr, _, _ := dwmAttribute.Call(owner, 5, uintptr(unsafe.Pointer(&buttons)), unsafe.Sizeof(buttons))
	x, y := frame.Left+buttons.Left, frame.Top+buttons.Top
	if hr != 0 || buttons.Right-buttons.Left < px(90) || buttons.Bottom <= buttons.Top {
		var visible windows.Rect
		if hr, _, _ := dwmAttribute.Call(owner, 9, uintptr(unsafe.Pointer(&visible)), unsafe.Sizeof(visible)); hr == 0 {
			frame = visible
		}
		x, y = frame.Right-px(138), frame.Top
	}
	return windows.Rect{Left: x - px(66), Top: y + px(4), Right: x - px(6), Bottom: y + px(30)}, true
}

type pickerMessage struct {
	hwnd           uintptr
	message        uint32
	wParam, lParam uintptr
	time           uint32
	x, y           int32
	private        uint32
}

// An owned, non-activating popup stays above only this Chrome window, without
// modifying its process, tab contents, focus or native caption controls.
func showPickerCancel(ctx context.Context, pid uint32, cancel context.CancelFunc) (func(), error) {
	owner := pickerWindow(pid)
	if owner == 0 {
		return nil, errors.New("找不到拾取环境窗口")
	}
	live, stop := context.WithCancel(ctx)
	ready := make(chan error, 1)
	done := make(chan struct{})
	go func() {
		defer close(done)
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		class, _ := windows.UTF16PtrFromString("BUTTON")
		label, _ := windows.UTF16PtrFromString("取消")
		const noActivateTool = 0x08000080
		const popup = 0x80000000
		hwnd, _, _ := createWindow.Call(noActivateTool, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(label)), popup, 0, 0, 0, 0, owner, 0, 0, 0)
		if hwnd == 0 {
			ready <- errors.New("无法创建取消按钮")
			return
		}
		defer destroyWindow.Call(hwnd)
		var previous windows.Rect
		follow := func() bool {
			rect, ok := cancelBounds(owner)
			if !ok {
				return false
			}
			if rect != previous {
				const showWithoutActivation = 0x0050
				placed, _, _ := positionWindow.Call(hwnd, 0, uintptr(rect.Left), uintptr(rect.Top), uintptr(rect.Right-rect.Left), uintptr(rect.Bottom-rect.Top), showWithoutActivation)
				if placed == 0 {
					return false
				}
				previous = rect
			}
			return true
		}
		if !follow() {
			ready <- errors.New("无法定位拾取环境窗口")
			return
		}
		ready <- nil
		tick := time.NewTicker(20 * time.Millisecond)
		defer tick.Stop()
		var msg pickerMessage
		pressed := false
		for {
			select {
			case <-live.Done():
				return
			case <-tick.C:
				if !follow() {
					cancel()
					return
				}
				for {
					found, _, _ := peekMessage.Call(uintptr(unsafe.Pointer(&msg)), hwnd, 0, 0, 1)
					if found == 0 {
						break
					}
					switch msg.message {
					case 0x201: // WM_LBUTTONDOWN
						pressed = true
						sendMessage.Call(hwnd, 0x00F3, 1, 0) // BM_SETSTATE
					case 0x202: // WM_LBUTTONUP
						if pressed {
							cancel()
							return
						}
					case 0x10: // WM_CLOSE
						cancel()
						return
					default:
						dispatchMessage.Call(uintptr(unsafe.Pointer(&msg)))
					}
				}
			}
		}
	}()
	closeButton := func() { stop(); <-done }
	if err := <-ready; err != nil {
		closeButton()
		return nil, err
	}
	return closeButton, nil
}
