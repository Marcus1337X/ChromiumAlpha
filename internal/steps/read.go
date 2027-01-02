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

func withPage[T any](flow, root context.Context, read func(context.Context) (T, error)) (T, error) {
	var zero T
	if root == nil {
		return zero, errors.New("请先启动环境")
	}
	ctx, cancel := context.WithTimeout(root, timeout.Limit(root))
	defer cancel()
	stop := context.AfterFunc(flow, cancel)
	defer stop()
	id, err := activePage(ctx)
	if err != nil {
		return zero, err
	}
	tab, detach := browser.AttachTab(ctx, id)
	defer detach()
	return read(tab)
}

func Read(flow, root context.Context, n Node) (string, error) {
	return withPage(flow, root, func(tab context.Context) (string, error) {
		switch n.Name {
		case ReadText:
			return element.ReadText(tab, n.Element)
		case ReadURL:
			return chromedp.Run(tab, chromedp.Evaluate[string]("location.href"))
		case ReadTitle:
			return chromedp.Run(tab, chromedp.Evaluate[string]("document.title"))
		}
		return "", errors.New("不支持的数据获取操作")
	})
}

func (n Node) MatchPage(flow, root context.Context, expected string) (bool, error) {
	return withPage(flow, root, func(tab context.Context) (bool, error) {
		kind := n.Kind()
		if kind == IfElement || kind == IfText && n.Subject == "元素文本" {
			r, err := element.Inspect(tab, n.Element, kind == IfText)
			if err != nil {
				return false, err
			}
			if r.Code == "NOT_FOUND" {
				return n.Operator == "不存在" || n.Operator == "不可见" || n.Operator == "不可点击", nil
			}
			if kind == IfText {
				return n.Compare(r.Value, expected)
			}
			switch n.Operator {
			case "存在", "不存在":
				return n.Operator == "存在", nil
			case "可见", "不可见":
				return r.Visible == (n.Operator == "可见"), nil
			case "可点击", "不可点击":
				return (r.Readiness == "OK" && r.Viewport) == (n.Operator == "可点击"), nil
			case "已选中", "未选中":
				if r.Checked == nil {
					return false, errors.New("目标元素没有可判断的选中状态")
				}
				return *r.Checked == (n.Operator == "已选中"), nil
			}
		}
		expr := "document.body?.innerText ?? ''"
		if kind == IfURL {
			expr = "location.href"
		}
		if kind == IfTitle {
			expr = "document.title"
		}
		value, err := chromedp.Run(tab, chromedp.Evaluate[string](expr))
		if err != nil {
			return false, err
		}
		return n.Compare(value, expected)
	})
}
