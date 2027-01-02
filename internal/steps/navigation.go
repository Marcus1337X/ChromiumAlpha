package steps

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Marcus1337X/ChromiumAlpha/internal/timeout"
	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

// Cancel only this navigation when the flow stops, leaving the browser alive.
func Navigate(flow, page context.Context, node Node) error {
	if page == nil {
		return errors.New("请先启动环境")
	}
	ctx, cancel := context.WithTimeout(page, timeout.Limit(page))
	defer cancel()
	stop := context.AfterFunc(flow, cancel)
	defer stop()

	var action chromedp.Action[chromedp.Void]
	switch node.Name {
	case Open:
		address := node.webAddress()
		if address == "" {
			return errors.New("请输入有效网址，例如 example.com")
		}
		action = chromedp.Navigate(address)
	case Reload:
		action = chromedp.Reload()
	case Back, Forward:
		history, err := chromedp.Run(ctx, chromedp.NavigationEntries())
		if err != nil {
			return fmt.Errorf("读取页面历史失败：%w", err)
		}
		index := history.CurrentIndex + 1
		if node.Name == Back {
			index = history.CurrentIndex - 1
		}
		if index < 0 {
			return errors.New("没有上一页")
		}
		if index >= int64(len(history.Entries)) {
			return errors.New("没有下一页")
		}
		action = visitEntry(history.Entries[index].ID, index)
	default:
		return fmt.Errorf("不支持的网页操作「%s」", node.Name)
	}
	_, err := chromedp.Run(ctx, action)
	if errors.Is(err, context.DeadlineExceeded) {
		return errors.New("网页加载超时，请检查网络或网址")
	}
	return err
}

// Restoring a cached page need not fire a new load event.
func visitEntry(id, index int64) chromedp.Action[chromedp.Void] {
	return chromedp.Func(func(ctx context.Context, t *chromedp.Target) error {
		_, err := cdp.Call(ctx, t, page.NavigateToHistoryEntry, page.NavigateToHistoryEntryParams{EntryID: id})
		if err != nil {
			return err
		}
		tick := time.NewTicker(50 * time.Millisecond)
		defer tick.Stop()
		var current int64
		var state string
		for {
			select {
			case <-ctx.Done():
				if ctx.Err() == context.DeadlineExceeded {
					return fmt.Errorf("历史导航超时（目标位置 %d，当前位置 %d，页面状态 %q）", index, current, state)
				}
				return ctx.Err()
			case <-tick.C:
				history, err := chromedp.NavigationEntries()(ctx, t)
				if err != nil {
					return err
				}
				current = history.CurrentIndex
				if current != index {
					continue
				}
				state, err = chromedp.Evaluate[string]("document.readyState")(ctx, t)
				if err != nil || state == "complete" {
					return err
				}
			}
		}
	})
}
