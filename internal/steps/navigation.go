package steps

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
)

// Cancel only this navigation when the flow stops, leaving the browser alive.
func Navigate(flow, page context.Context, node Node) error {
	if page == nil {
		return errors.New("请先启动环境")
	}
	ctx, cancel := context.WithTimeout(page, 30*time.Second)
	defer cancel()
	stop := context.AfterFunc(flow, cancel)
	defer stop()

	var action chromedp.Action[chromedp.Void]
	switch node.Name {
	case Open:
		action = chromedp.Navigate(strings.TrimSpace(node.URL))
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
		action = chromedp.NavigateToHistoryEntry(history.Entries[index].ID)
	default:
		return fmt.Errorf("不支持的网页操作「%s」", node.Name)
	}
	_, err := chromedp.Run(ctx, action)
	if errors.Is(err, context.DeadlineExceeded) {
		return errors.New("网页加载超时，请检查网络或网址")
	}
	return err
}
