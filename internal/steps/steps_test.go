package steps

import (
	"errors"
	"testing"
)

func TestValidateAcceptsSupportedNodes(t *testing.T) {
	nodes := []Node{
		{Name: "打开网页", URL: "https://example.com/path"},
		{Name: "点击元素", Selector: "button.submit"},
		{Name: "输入文本", Selector: "input[name=q]", Text: "search"},
		{Name: "定时等待", Seconds: 0.1},
		{Name: "等待加载"},
		{Name: "等待元素", Selector: "#ready"},
		{
			Name: "条件判断", Condition: "元素存在", Selector: "#result",
			Branches: []Branch{
				{Nodes: []Node{{Name: "点击元素", Selector: "#yes"}}},
				{Nodes: []Node{{Name: "结束流程"}}},
			},
		},
		{Name: "结束流程"},
	}
	if err := Validate(nodes); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
}

func TestValidateRejectsInvalidParameters(t *testing.T) {
	tests := []struct {
		name string
		node Node
	}{
		{"relative URL", Node{Name: "打开网页", URL: "/path"}},
		{"unsupported scheme", Node{Name: "打开网页", URL: "file:///tmp/page.html"}},
		{"missing URL", Node{Name: "打开网页"}},
		{"missing selector", Node{Name: "点击元素"}},
		{"missing element condition selector", Node{Name: "条件判断", Condition: "元素存在", Branches: []Branch{{}, {}}}},
		{"missing text condition value", Node{Name: "条件判断", Condition: "文本匹配", Branches: []Branch{{}, {}}}},
		{"missing URL condition value", Node{Name: "条件判断", Condition: "网址匹配", Branches: []Branch{{}, {}}}},
		{"short wait", Node{Name: "定时等待", Seconds: 0.09}},
		{"long wait", Node{Name: "定时等待", Seconds: 3600.1}},
		{"unknown condition", Node{Name: "条件判断", Condition: "unsupported", Branches: []Branch{{}, {}}}},
		{"wrong branch count", Node{Name: "条件判断", Condition: "元素存在", Branches: []Branch{{}}}},
		{"nested invalid node", Node{Name: "条件判断", Condition: "网址匹配", Branches: []Branch{{Nodes: []Node{{Name: "不存在"}}}, {}}}},
		{"branch on ordinary node", Node{Name: "结束流程", Branches: []Branch{{}}}},
		{"unknown operation", Node{Name: "不存在"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := Validate([]Node{test.node})
			if !errors.Is(err, errInvalidNode) {
				t.Fatalf("Validate() error = %v, want %v", err, errInvalidNode)
			}
		})
	}
}
