package steps

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

// Node describes one operation from the flow editor.
type Node struct {
	ID        int      `json:"id"`
	Name      string   `json:"name"`
	URL       string   `json:"url"`
	Selector  string   `json:"selector"`
	Text      string   `json:"text"`
	Seconds   float64  `json:"seconds"`
	Condition string   `json:"condition"`
	Branches  []Branch `json:"branches"`
}

// Branch holds the nodes to execute when a condition selects this path.
type Branch struct {
	Nodes []Node `json:"nodes"`
}

var conditions = map[string]struct{}{
	"元素存在": {},
	"文本匹配": {},
	"网址匹配": {},
}

var errInvalidNode = errors.New("节点参数无效")

// Validate checks the parameters for every node, including nodes in branches.
func Validate(nodes []Node) error {
	for _, node := range nodes {
		if err := validateNode(node); err != nil {
			return err
		}
		if endsFlow(node) {
			break
		}
	}
	return nil
}

// The editor retains nodes hidden behind a terminal path for undo.
func endsFlow(node Node) bool {
	if node.Name == "结束流程" {
		return true
	}
	if node.Name != "条件判断" {
		return false
	}
	for _, branch := range node.Branches {
		ended := false
		for _, child := range branch.Nodes {
			if endsFlow(child) {
				ended = true
				break
			}
		}
		if !ended {
			return false
		}
	}
	return true
}

func validateNode(node Node) error {
	invalid := func(detail string) error {
		return fmt.Errorf("%w %q: %s", errInvalidNode, node.Name, detail)
	}

	switch node.Name {
	case "打开网页":
		u, err := url.Parse(node.URL)
		if err != nil || u.Hostname() == "" || (!strings.EqualFold(u.Scheme, "http") && !strings.EqualFold(u.Scheme, "https")) {
			return invalid("网址必须是完整的 HTTP 或 HTTPS 地址")
		}
	case "点击元素", "输入文本", "等待元素":
		if strings.TrimSpace(node.Selector) == "" {
			return invalid("CSS 选择器不能为空")
		}
		if node.Name == "输入文本" && node.Text == "" {
			return invalid("输入内容不能为空")
		}
	case "定时等待":
		if node.Seconds < 0.1 || node.Seconds > 3600 {
			return invalid("等待时长必须在 0.1 至 3600 秒之间")
		}
	case "条件判断":
		if _, ok := conditions[node.Condition]; !ok {
			return invalid("请选择有效的判断条件")
		}
		if node.Condition == "元素存在" && strings.TrimSpace(node.Selector) == "" {
			return invalid("元素存在判断需要填写 CSS 选择器")
		}
		if (node.Condition == "文本匹配" || node.Condition == "网址匹配") && node.Text == "" {
			return invalid("文本匹配和网址匹配需要填写匹配内容")
		}
		if len(node.Branches) != 2 {
			return invalid("条件判断需要包含两个分支")
		}
		for _, branch := range node.Branches {
			if err := Validate(branch.Nodes); err != nil {
				return err
			}
		}
	case "等待加载", "结束流程":
	case "":
		return invalid("操作名称不能为空")
	default:
		return invalid("不支持此操作")
	}

	if node.Name != "条件判断" && len(node.Branches) != 0 {
		return invalid("仅条件判断节点可以包含分支")
	}
	return nil
}

// Execute performs one node and reports the result of a condition node.
// Other successful operations return true. Branch selection and end-flow
// behavior are handled by the caller.
func Execute(ctx context.Context, node Node) (bool, error) {
	switch node.Name {
	case "打开网页":
		_, err := chromedp.Run(ctx, chromedp.Navigate(node.URL))
		return true, err
	case "点击元素":
		return true, chromedp.Do(ctx, chromedp.Click(chromedp.CSS(node.Selector)))
	case "输入文本":
		err := chromedp.Do(ctx,
			chromedp.Focus(chromedp.CSS(node.Selector)),
			chromedp.SendKeys(chromedp.CSS(node.Selector), kb.Control+"a"),
			chromedp.SendKeys(chromedp.CSS(node.Selector), node.Text),
		)
		return true, err
	case "等待加载":
		return true, chromedp.Do(ctx, chromedp.WaitReady(chromedp.CSS("body")))
	case "等待元素":
		return true, chromedp.Do(ctx, chromedp.WaitVisible(chromedp.CSS(node.Selector)))
	case "条件判断":
		return evaluateCondition(ctx, node)
	default:
		return false, fmt.Errorf("%w %q", errInvalidNode, node.Name)
	}
}

func evaluateCondition(ctx context.Context, node Node) (bool, error) {
	var expression string
	switch node.Condition {
	case "元素存在":
		selector, err := json.Marshal(node.Selector)
		if err != nil {
			return false, err
		}
		expression = fmt.Sprintf("document.querySelector(%s) !== null", selector)
	case "文本匹配":
		text, err := json.Marshal(node.Text)
		if err != nil {
			return false, err
		}
		expression = fmt.Sprintf("document.body?.innerText.includes(%s) ?? false", text)
	case "网址匹配":
		text, err := json.Marshal(node.Text)
		if err != nil {
			return false, err
		}
		expression = fmt.Sprintf("location.href.includes(%s)", text)
	default:
		return false, fmt.Errorf("%w: unsupported condition %q", errInvalidNode, node.Condition)
	}

	matched, err := chromedp.Run(ctx, chromedp.Evaluate[bool](expression))
	if err != nil {
		return false, err
	}
	return matched, nil
}
