package steps

import (
	"context"
	"errors"

	"github.com/Marcus1337X/ChromiumAlpha/internal/browser"
	"github.com/Marcus1337X/ChromiumAlpha/internal/element"
	"github.com/Marcus1337X/ChromiumAlpha/internal/timeout"
	"github.com/chromedp/cdproto/target"
	"github.com/chromedp/chromedp"
)

// Target order does not indicate which tab is active. Prefer the focused page,
// or the sole visible page while the desktop client holds keyboard focus.
func activePage(ctx context.Context) (target.ID, error) {
	tabs, err := chromedp.Targets(ctx)
	if err != nil {
		return "", err
	}
	var pages []target.ID
	for _, tab := range tabs {
		if tab.Type == "page" && tab.Subtype == "" {
			pages = append(pages, tab.TargetID)
		}
	}
	if len(pages) == 1 {
		return pages[0], nil
	}
	var visible []target.ID
	for _, id := range pages {
		tab, detach := browser.AttachTab(ctx, id)
		state, err := chromedp.Run(tab, chromedp.Evaluate[int]("document.hidden ? 0 : document.hasFocus() ? 2 : 1"))
		detach()
		if err != nil {
			return "", err
		}
		if state == 2 {
			return id, nil
		}
		if state == 1 {
			visible = append(visible, id)
		}
	}
	if len(visible) == 1 {
		return visible[0], nil
	}
	return "", errors.New("无法确定活动标签页，请切换到目标网页")
}

func Read(flow, root context.Context, n Node) (string, error) {
	if root == nil {
		return "", errors.New("请先启动环境")
	}
	ctx, cancel := context.WithTimeout(root, timeout.Default)
	defer cancel()
	stop := context.AfterFunc(flow, cancel)
	defer stop()
	id, err := activePage(ctx)
	if err != nil {
		return "", err
	}
	tab, detach := browser.AttachTab(ctx, id)
	defer detach()
	switch n.Name {
	case ReadText:
		return element.ReadText(tab, n.Element)
	case ReadURL:
		return chromedp.Run(tab, chromedp.Evaluate[string]("location.href"))
	case ReadTitle:
		return chromedp.Run(tab, chromedp.Evaluate[string]("document.title"))
	}
	return "", errors.New("不支持的数据获取操作")
}
