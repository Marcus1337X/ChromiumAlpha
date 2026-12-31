package steps

import (
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/Marcus1337X/ChromiumAlpha/internal/element"
)

type Node struct {
	ID      int           `json:"id"`
	Name    string        `json:"name"`
	Label   string        `json:"label"`
	URL     string        `json:"url"`
	Element *element.Spec `json:"element"`
	Text    string        `json:"text"`
}

func (n Node) DisplayName() string {
	if label := strings.TrimSpace(n.Label); label != "" {
		return label
	}
	return n.Name
}

const (
	Launch  = "启动环境"
	Pause   = "暂停环境"
	Stop    = "停止环境"
	Reset   = "重置环境"
	Open    = "打开网页"
	Reload  = "刷新网页"
	Back    = "页面后退"
	Forward = "页面前进"
	Click   = "单击元素"
	Input   = "输入文本"
	Clear   = "清空内容"
	Appear  = "元素出现"
	Gone    = "元素消失"
)

var Intents = map[string]string{Click: "click", Input: "input", Clear: "clear", Appear: "appear", Gone: "gone"}

func (n Node) webAddress() string {
	addr := strings.TrimSpace(n.URL)
	lower := strings.ToLower(addr)
	short := !strings.HasPrefix(lower, "http://") && !strings.HasPrefix(lower, "https://")
	if short {
		addr = "https://" + addr
	}
	u, err := url.Parse(addr)
	if err != nil || u.Hostname() == "" {
		return ""
	}
	if short {
		labels := strings.Split(u.Hostname(), ".")
		if u.User != nil || len(labels) < 2 || slices.Contains(labels, "") {
			return ""
		}
	}
	return addr
}

func Validate(nodes []Node) error {
	for i, node := range nodes {
		switch node.Name {
		case Launch, Pause, Stop, Reset, Reload, Back, Forward:
		case Click, Input, Clear, Appear, Gone:
			if err := node.Element.Validate(Intents[node.Name]); err != nil {
				return fmt.Errorf("第 %d 步「%s」：%w", i+1, node.DisplayName(), err)
			}
			if node.Name == Input && node.Text == "" {
				return fmt.Errorf("第 %d 步「%s」：请输入文本", i+1, node.DisplayName())
			}
		case Open:
			if strings.TrimSpace(node.URL) == "" {
				return fmt.Errorf("第 %d 步「%s」：请输入网页地址", i+1, node.DisplayName())
			}
			if node.webAddress() == "" {
				return fmt.Errorf("第 %d 步「%s」：请输入有效网址，例如 example.com", i+1, node.DisplayName())
			}
		default:
			return fmt.Errorf("不支持的操作「%s」，请删除该节点", node.Name)
		}
		if node.Name == Stop {
			break
		}
	}
	return nil
}
