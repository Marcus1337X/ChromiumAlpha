//go:build windows && production

package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/wailsapp/wails/v2"
	wr "github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/sys/windows"
)

// Exercise the real Wails UI thread and Chrome, including the case where
// Windows leaves the picker above the client despite a successful Show.
func TestPickerDesktopReturn(t *testing.T) {
	if os.Getenv("GITHUB_ACTIONS") != "true" {
		t.Skip("desktop test")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED); err != nil {
		t.Fatal(err)
	}
	defer windows.CoUninitialize()
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Picker</title><button data-testid="pick" style="padding:64px">Pick me</button>`)
	}))
	defer site.Close()
	a := &App{dir: t.TempDir(), exe: os.Getenv("CHROME_TEST_EXE")}
	options := desktopOptions(a, "")
	options.SingleInstanceLock = nil
	ready := make(chan struct{})
	startup := options.OnStartup
	options.OnStartup = func(ctx context.Context) { startup(ctx); close(ready) }
	result := make(chan error, 1)
	options.OnDomReady = func(ctx context.Context) {
		defer wr.Quit(ctx)
		<-ready
		result <- exercisePicker(a, site.URL)
	}
	if err := wails.Run(options); err != nil {
		t.Fatal(err)
	}
	if err := <-result; err != nil {
		t.Fatal(err)
	}
}

func exercisePicker(a *App, url string) error {
	var page context.Context
	var clickErr error
	phase := "starting"
	a.emit = func(name string, value any) {
		if name != "element-phase" {
			return
		}
		phase = value.(map[string]string)["phase"]
		if phase == "picking" {
			clickErr = chromedp.Do(page, chromedp.MouseEvent(chromedp.MouseMoved, 72, 72), chromedp.MouseClickXY(72, 72))
			if clickErr != nil {
				a.CancelElement("desktop")
			}
		}
	}
	if err := a.SetPickerOpen(true); err != nil {
		return err
	}
	defer a.SetPickerOpen(false)
	page = a.pickBrowser.Active()
	if err := chromedp.Do(page, chromedp.Navigate(url)); err != nil {
		return err
	}
	id := string(chromedp.FromContext(page).Target.TargetID)
	chrome := visibleWindow(uint32(chromedp.FromContext(page).Browser.Process().Pid), "Chrome_WidgetWin_1")
	client := a.clientHandle()
	if chrome == 0 || client == 0 {
		return errors.New("missing desktop window")
	}
	show := a.showClient
	show(true)
	time.Sleep(200 * time.Millisecond)
	before, err := captureClient(client)
	if err != nil {
		return err
	}
	covered := false
	a.showClient = func(on bool) {
		show(on)
		if !on {
			return
		}
		for deadline := time.Now().Add(time.Second); !windows.IsWindowVisible(windows.HWND(client)) && time.Now().Before(deadline); {
			time.Sleep(10 * time.Millisecond)
		}
		// Reproduce the observed ordering without injecting desktop input.
		// Let the Wails UI thread finish its asynchronous foreground request,
		// then put the client directly behind the browser.
		time.Sleep(100 * time.Millisecond)
		if ok, _, e := positionWindow.Call(client, chrome, 0, 0, 0, 0, 1|2|16); ok == 0 {
			clickErr = fmt.Errorf("fixture positioning: %w", e)
		}
		covered = behind(client, chrome)
	}
	_, pickErr := a.ElementTask("desktop", `{"name":"左键单击"}`, false, id)
	if clickErr != nil {
		return clickErr
	}
	time.Sleep(300 * time.Millisecond)
	after, err := captureClient(client)
	if err != nil {
		return err
	}
	if !covered || behind(client, chrome) || before.pinned != after.pinned || before.placement.normal != after.placement.normal || !windows.IsWindowVisible(windows.HWND(client)) {
		return fmt.Errorf("picker=%v covered during show=%v, still covered=%v, before=%+v after=%+v", pickErr, covered, behind(client, chrome), before, after)
	}
	if pickErr != nil {
		return fmt.Errorf("picker phase %s: %w", phase, pickErr)
	}
	return nil
}
