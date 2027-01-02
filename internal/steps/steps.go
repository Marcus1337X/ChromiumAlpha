package steps

import (
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/Marcus1337X/ChromiumAlpha/internal/element"
)

type Node struct {
	SkipOnMiss bool     `json:"skipOnMiss"`
	Secondary  bool     `json:"secondary"`
	Failure    string   `json:"failure"`
	Retries    string   `json:"retries"`
	RetryDelay string   `json:"retryDelay"`
	Branches   []Branch `json:"branches"`
	Operator   string   `json:"operator"`
	Check      string   `json:"check"`
	Subject    string   `json:"subject"`
	Wait       string   `json:"wait"`
	Count      string   `json:"count"`

	Variable    string        `json:"variable"`
	ID          int           `json:"id"`
	Name        string        `json:"name"`
	Label       string        `json:"label"`
	URL         string        `json:"url"`
	Text        string        `json:"text"`
	Find        string        `json:"find"`
	Partial     bool          `json:"partial"`
	Keys        []string      `json:"keys"`
	Destination *element.Spec `json:"destination"`
	Direction   string        `json:"direction"`
	Distance    string        `json:"distance"`
	Element     *element.Spec `json:"element"`
	Mode        string        `json:"mode"`
	Seconds     string        `json:"seconds"`
	Minimum     string        `json:"minimum"`
	Maximum     string        `json:"maximum"`
}

func (n Node) DisplayName() string {
	if label := strings.TrimSpace(n.Label); label != "" {
		return label
	}
	return n.Name
}

const (
	Launch          = "启动环境"
	Pause           = "暂停环境"
	Stop            = "停止环境"
	Reset           = "重置环境"
	Open            = "打开网页"
	Reload          = "刷新网页"
	Back            = "页面后退"
	Forward         = "页面前进"
	Delay           = "时间等待"
	Loaded          = "页面加载"
	Appear          = "元素出现"
	Gone            = "元素消失"
	TypeText        = "输入文本"
	ClearText       = "清空文本"
	SingleKey       = "单个按键"
	KeyCombo        = "组合按键"
	Click           = "左键单击"
	DoubleClick     = "左键双击"
	RightClick      = "右键单击"
	Hover           = "鼠标悬停"
	Scroll          = "鼠标滚动"
	Drag            = "鼠标拖拽"
	ReadText        = "获取文本"
	ReadURL         = "获取网址"
	ReadTitle       = "获取标题"
	AppendVariable  = "追加变量"
	ReplaceVariable = "替换变量"
	ClearVariable   = "清空变量"
	DeleteVariable  = "删除变量"
)

var Intents = map[string]string{ReadText: "read", Appear: "appear", Gone: "gone", TypeText: "input", ClearText: "clear", Click: "click", DoubleClick: "doubleClick", RightClick: "rightClick", Hover: "hover", Drag: "dragStart"}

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
	return validateSequence(nodes, 0, false, false, map[int]bool{})
}

func validateSequence(nodes []Node, depth int, loop, recovery bool, ids map[int]bool) error {
	if depth > 8 {
		return fmt.Errorf("判断和循环最多嵌套 8 层")
	}
	for i, node := range nodes {
		if node.SkipOnMiss && !node.Secondary {
			return fmt.Errorf("只有自救判断可以设置跳过步骤")
		}
		if node.Secondary && (!recovery || !isCheck(node.Name) || i != len(nodes)-1) {
			return fmt.Errorf("自救判断只能放在不成立分支的末尾")
		}
		if node.ID != 0 {
			if node.ID < 0 || ids[node.ID] {
				return fmt.Errorf("「%s」的节点编号无效或重复", node.DisplayName())
			}
			ids[node.ID] = true
		}
		if err := node.validateFailure(); err != nil {
			return fmt.Errorf("「%s」：%w", node.DisplayName(), err)
		}
		for side, lane := range node.Branches {
			nextRecovery := isCheck(node.Name) && !node.Secondary && side == 1
			if node.Secondary && side == 1 && len(lane.Nodes) != 0 {
				return fmt.Errorf("自救判断不成立时只能结束流程或跳过步骤，请移除其下的节点")
			}
			if lane.Next != 0 && (node.IsLoop() || lane.Next != -1) {
				return fmt.Errorf("「%s」%s分支的去向无效，请重新选择", node.DisplayName(), lane.Label)
			}
			if err := validateSequence(lane.Nodes, depth+1, loop || node.IsLoop(), nextRecovery, ids); err != nil {
				return fmt.Errorf("「%s」%s：%w", node.DisplayName(), lane.Label, err)
			}
		}
		switch node.Name {
		case IfElement, IfText, IfURL, IfTitle, IfVariable, Repeat, While:
			if err := node.validateBlock(); err != nil {
				return fmt.Errorf("第 %d 步「%s」：%w", i+1, node.DisplayName(), err)
			}
		case Break, Continue:
			if !loop {
				return fmt.Errorf("「%s」只能在循环内使用", node.DisplayName())
			}
		case Launch, Pause, Stop, Reset, Reload, Back, Forward, Loaded, ReadURL, ReadTitle, ClearVariable, DeleteVariable:
		case AppendVariable:
			if slices.ContainsFunc(reference.FindAllString(node.Text, -1), func(raw string) bool { return raw[1] != '[' && variableName(raw) == node.Variable }) {
				return fmt.Errorf("第 %d 步「%s」：追加内容不能引用目标变量", i+1, node.DisplayName())
			}
			if node.Partial && node.Find == "" {
				return fmt.Errorf("第 %d 步「%s」：请输入指定部分", i+1, node.DisplayName())
			}
			if node.Mode != "prepend" && node.Mode != "append" {
				return fmt.Errorf("第 %d 步「%s」：请选择追加位置", i+1, node.DisplayName())
			}
			if node.Text == "" {
				return fmt.Errorf("第 %d 步「%s」：请输入追加内容", i+1, node.DisplayName())
			}
		case ReplaceVariable:
			if node.Find == "" {
				return fmt.Errorf("第 %d 步「%s」：请输入替换部分", i+1, node.DisplayName())
			}
		case Delay:
			if _, _, err := node.bounds(); err != nil {
				return fmt.Errorf("第 %d 步「%s」：%w", i+1, node.DisplayName(), err)
			}
		case SingleKey, KeyCombo:
			if err := node.validateKeys(); err != nil {
				return fmt.Errorf("第 %d 步「%s」：%w", i+1, node.DisplayName(), err)
			}
		case Scroll:
			if _, err := node.wheel(); err != nil {
				return fmt.Errorf("第 %d 步「%s」：%w", i+1, node.DisplayName(), err)
			}
		case Drag:
			if err := node.Element.Validate("dragStart"); err != nil {
				return fmt.Errorf("第 %d 步「%s」起点：%w", i+1, node.DisplayName(), err)
			}
			if err := node.Destination.Validate("dragEnd"); err != nil {
				return fmt.Errorf("第 %d 步「%s」终点：%w", i+1, node.DisplayName(), err)
			}
		case TypeText, ClearText:
			if node.Name == TypeText && node.Text == "" {
				return fmt.Errorf("第 %d 步「%s」：请输入文本内容", i+1, node.DisplayName())
			}
			if node.Element == nil {
				continue
			}
			fallthrough
		case ReadText, Appear, Gone, Click, DoubleClick, RightClick, Hover:
			if err := node.Element.Validate(Intents[node.Name]); err != nil {
				return fmt.Errorf("第 %d 步「%s」：%w", i+1, node.DisplayName(), err)
			}
		case Open:
			if strings.TrimSpace(node.URL) == "" {
				return fmt.Errorf("第 %d 步「%s」：请输入网页地址", i+1, node.DisplayName())
			}
			if !reference.MatchString(node.URL) && node.webAddress() == "" {
				return fmt.Errorf("第 %d 步「%s」：请输入有效网址，例如 example.com", i+1, node.DisplayName())
			}
		default:
			return fmt.Errorf("不支持的操作「%s」，请删除该节点", node.Name)
		}
		if node.Name == Stop || node.Name == Break || node.Name == Continue {
			break
		}
	}
	return nil
}
