package steps

import (
	"fmt"
	"net/url"
	"strings"
)

type Node struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Label string `json:"label"`
	URL   string `json:"url"`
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
)

func Validate(nodes []Node) error {
	for i, node := range nodes {
		switch node.Name {
		case Launch, Pause, Stop, Reset, Reload, Back, Forward:
		case Open:
			addr := strings.TrimSpace(node.URL)
			u, err := url.Parse(addr)
			if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" {
				return fmt.Errorf("第 %d 步「%s」：请输入完整网址，例如 https://example.com", i+1, node.DisplayName())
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
