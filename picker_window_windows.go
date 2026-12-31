package main

import (
	"errors"
	"runtime"
	"sync/atomic"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32          = windows.NewLazySystemDLL("user32.dll")
	findWindow      = user32.NewProc("FindWindowExW")
	getPlacement    = user32.NewProc("GetWindowPlacement")
	setPlacement    = user32.NewProc("SetWindowPlacement")
	getStyle        = user32.NewProc("GetWindowLongW")
	getWindow       = user32.NewProc("GetWindow")
	positionWindow  = user32.NewProc("SetWindowPos")
	windowFromPoint = user32.NewProc("WindowFromPoint")
	ancestor        = user32.NewProc("GetAncestor")
	setHook         = user32.NewProc("SetWindowsHookExW")
	unhook          = user32.NewProc("UnhookWindowsHookEx")
	nextHook        = user32.NewProc("CallNextHookEx")
	getMessage      = user32.NewProc("GetMessageW")
	postThread      = user32.NewProc("PostThreadMessageW")
)

func visibleWindow(pid uint32, name string) uintptr {
	class, _ := windows.UTF16PtrFromString(name)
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

// WINDOWPLACEMENT keeps normal bounds in workspace coordinates and records
// maximisation separately, so restoring it never mixes monitor coordinate systems.
type placement struct {
	length, flags, show    uint32
	minX, minY, maxX, maxY int32
	normal                 windows.Rect
}
type clientState struct {
	hwnd      uintptr
	placement placement
	pinned    bool
}

func pinned(hwnd uintptr) bool {
	style, _, _ := getStyle.Call(hwnd, ^uintptr(19)) // GWL_EXSTYLE
	return style&8 != 0                              // WS_EX_TOPMOST
}
func captureClient(hwnd uintptr) (clientState, error) {
	w := clientState{hwnd: hwnd}
	w.placement.length = uint32(unsafe.Sizeof(w.placement))
	if ok, _, _ := getPlacement.Call(hwnd, uintptr(unsafe.Pointer(&w.placement))); ok == 0 {
		return w, errors.New("无法读取客户端窗口状态")
	}
	w.pinned = pinned(hwnd)
	return w, nil
}

// Compare actual desktop Z order. Foreground activation and visibility
// above the picker are independent on Windows.
func behind(client, chrome uintptr) bool {
	if chrome == 0 {
		return false
	}
	for h := client; h != 0; {
		h, _, _ = getWindow.Call(h, 3) // GW_HWNDPREV
		if h == chrome {
			return true
		}
	}
	return false
}

func (w clientState) restore(show func(bool), chrome uintptr) error {
	// Use the same Wails show path as locator tests. WindowShow queues work
	// on the UI thread, so wait for visibility before inspecting the result.
	show(true)
	deadline := time.Now().Add(time.Second)
	for !windows.IsWindowVisible(windows.HWND(w.hwnd)) && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	now, err := captureClient(w.hwnd)
	if err != nil {
		return err
	}
	if !windows.IsWindowVisible(windows.HWND(w.hwnd)) || now.placement.normal != w.placement.normal || now.placement.show != w.placement.show {
		if ok, _, _ := setPlacement.Call(w.hwnd, uintptr(unsafe.Pointer(&w.placement))); ok == 0 {
			return errors.New("无法还原客户端窗口状态")
		}
	}
	const flags = 1 | 2 | 16 | 0x200 // no resize, move, activation or owner reordering
	if pinned(w.hwnd) != w.pinned {
		band := ^uintptr(1)
		if w.pinned {
			band = ^uintptr(0)
		}
		if ok, _, _ := positionWindow.Call(w.hwnd, band, 0, 0, 0, 0, flags); ok == 0 {
			return errors.New("无法恢复置顶状态")
		}
	}
	// Only reorder the two windows involved. Do not pin an ordinary client
	// or activate it over another application the user switched to.
	for behind(w.hwnd, chrome) {
		if pinned(chrome) != w.pinned || time.Now().After(deadline) {
			return errors.New("拾取环境仍遮挡客户端，请检查窗口置顶状态")
		}
		if ok, _, _ := positionWindow.Call(chrome, w.hwnd, 0, 0, 0, 0, flags); ok == 0 {
			return errors.New("无法还原拾取窗口层级")
		}
		time.Sleep(15 * time.Millisecond)
	}
	return nil
}

type pickerMessage struct {
	hwnd           uintptr
	message        uint32
	wParam, lParam uintptr
	time           uint32
	x, y           int32
	private        uint32
}

type rightCancel struct {
	owner    uintptr
	cancel   func()
	pressed  atomic.Bool
	released chan struct{}
}

var currentCancel atomic.Pointer[rightCancel]

func (c *rightCancel) press(hwnd uintptr) bool {
	root, _, _ := ancestor.Call(hwnd, 2) // GA_ROOT
	if root != c.owner {
		return false
	}
	c.pressed.Store(true)
	c.cancel()
	return true
}

// Chrome's inspect overlay consumes page mouse events. Intercept only a
// right-button press over the selected Chrome window, before it reaches CDP.
var mouseCallback = windows.NewCallback(func(code int32, msg uintptr, point *uint64) uintptr {
	if code == 0 && (msg == 0x204 || msg == 0x205) {
		if c := currentCancel.Load(); c != nil {
			if msg == 0x205 && c.pressed.Swap(false) {
				select {
				case c.released <- struct{}{}:
				default:
				}
				return 1
			}
			if msg == 0x204 { // WM_RBUTTONDOWN, POINT is first in MSLLHOOKSTRUCT.
				hwnd, _, _ := windowFromPoint.Call(uintptr(*point))
				if c.press(hwnd) {
					return 1
				}
			}
		}
	}
	result, _, _ := nextHook.Call(0, uintptr(code), msg, uintptr(unsafe.Pointer(point)))
	return result
})

func listenRightClick(owner uintptr, cancel func()) (func(), error) {
	if owner == 0 {
		return nil, errors.New("找不到拾取环境窗口")
	}
	const stopMessage = 0x8001
	c := &rightCancel{owner: owner, cancel: cancel, released: make(chan struct{}, 1)}
	ready := make(chan uint32)
	done := make(chan struct{})
	go func() {
		defer close(done)
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		var msg pickerMessage
		// Ensure the worker has a message queue before the caller may stop it.
		user32.NewProc("PeekMessageW").Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0, 0)
		var module windows.Handle
		if windows.GetModuleHandleEx(windows.GET_MODULE_HANDLE_EX_FLAG_UNCHANGED_REFCOUNT, nil, &module) != nil {
			ready <- 0
			return
		}
		hook, _, _ := setHook.Call(14, mouseCallback, uintptr(module), 0) // WH_MOUSE_LL
		if hook == 0 {
			ready <- 0
			return
		}
		defer unhook.Call(hook)
		currentCancel.Store(c)
		defer currentCancel.Store(nil)
		ready <- windows.GetCurrentThreadId()
		for {
			ok, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
			if int32(ok) <= 0 {
				cancel()
				return
			}
			if msg.message == stopMessage {
				return
			}
		}
	}()
	thread := <-ready
	if thread == 0 {
		return nil, errors.New("无法启用右键取消拾取")
	}
	return func() {
		// The client has already been restored. Consume the matching release
		// so it cannot open a context menu on either window.
		if c.pressed.Load() {
			select {
			case <-c.released:
			case <-time.After(400 * time.Millisecond):
			}
		}
		postThread.Call(uintptr(thread), stopMessage, 0, 0)
		<-done
	}, nil
}
