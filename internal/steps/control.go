package steps

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

const (
	IfElement     = "元素判断"
	IfText        = "文本判断"
	IfURL         = "网址判断"
	IfTitle       = "标题判断"
	IfVariable    = "变量判断"
	Repeat        = "次数循环"
	While         = "条件循环"
	Each          = "列表循环"
	Break         = "跳出循环"
	Continue      = "跳过本次"
	MaxIterations = 1000
)

type Branch struct {
	Next  int    `json:"next"` // 0 continues, -1 finishes, positive IDs join a later step.
	Label string `json:"label"`
	Nodes []Node `json:"nodes"`
}

func IsLoopName(name string) bool {
	return name == "循环次数" || name == "循环总数" || name == "当前内容"
}

func (n Node) IsLoop() bool { return n.Name == Repeat || n.Name == While || n.Name == Each }
func isCheck(kind string) bool {
	switch kind {
	case IfElement, IfText, IfURL, IfTitle, IfVariable:
		return true
	}
	return false
}
func (n Node) Kind() string {
	if n.Name == While {
		return n.Check
	}
	return n.Name
}
func (n Node) WaitTime() (time.Duration, error) {
	if n.Wait == "" {
		return 0, nil
	}
	return parseSeconds(n.Wait)
}
func (n Node) NeedsValue() bool {
	if n.Kind() == IfElement {
		return false
	}
	switch n.Operator {
	case "存在", "不存在", "为空", "不为空":
		return false
	}
	return true
}
func (n Node) validateBlock() error {
	lanes := 2
	if n.IsLoop() {
		lanes = 1
	}
	if len(n.Branches) != lanes {
		return errors.New("分支结构不完整")
	}
	if n.IsLoop() {
		if _, _, err := n.bounds(); err != nil {
			return err
		}
		if n.Name == Each {
			if n.Text == "" {
				return errors.New("请输入列表内容")
			}
			switch n.Separator {
			case "换行", "逗号":
			case "自定义":
				if n.Delimiter == "" {
					return errors.New("请输入分隔符")
				}
			default:
				return errors.New("请选择分隔方式")
			}
			return nil
		}
		if !reference.MatchString(n.Count) {
			if _, err := ParseCount(n.Count); err != nil {
				return err
			}
		}
		if n.Name == Repeat {
			return nil
		}
	}
	kind := n.Kind()
	if !isCheck(kind) {
		return errors.New("请选择判断类型")
	}
	if _, err := n.WaitTime(); err != nil {
		return err
	}
	if kind == IfVariable && n.Variable == "" {
		return errors.New("请选择目标变量")
	}
	if kind == IfText && n.Subject != "网页文本" && n.Subject != "元素文本" {
		return errors.New("请选择文本来源")
	}
	if kind == IfElement || kind == IfText && n.Subject == "元素文本" {
		if err := n.Element.Validate("read"); err != nil {
			return err
		}
	}
	if kind == IfElement {
		switch n.Operator {
		case "存在", "不存在", "可见", "不可见", "可点击", "不可点击", "已选中", "未选中":
			return nil
		}
	} else {
		switch n.Operator {
		case "等于", "不等于", "包含", "不包含":
			if n.Text == "" {
				return errors.New("请输入比较内容")
			}
			return nil
		case "为空", "不为空":
			if kind == IfText || kind == IfVariable {
				return nil
			}
		case "存在", "不存在":
			if kind == IfVariable {
				return nil
			}
		case "大于", "小于", "大于等于", "小于等于":
			if kind == IfVariable && n.Text != "" {
				return nil
			}
		}
	}
	return errors.New("请检查判断方式和比较内容")
}

func ParseCount(value string) (int, error) {
	count, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || count < 1 || count > MaxIterations {
		return 0, fmt.Errorf("循环次数须为 1 至 %d 的整数", MaxIterations)
	}
	return count, nil
}
func (n Node) Items(value string) ([]string, error) {
	sep := n.Delimiter
	switch n.Separator {
	case "换行":
		value = strings.ReplaceAll(strings.ReplaceAll(value, "\r\n", "\n"), "\r", "\n")
		sep = "\n"
	case "逗号":
		sep = ","
	}
	var items []string
	for part := range strings.SplitSeq(value, sep) {
		if strings.TrimSpace(part) == "" {
			continue
		}
		if len(items) >= MaxIterations {
			return nil, fmt.Errorf("列表最多处理 %d 项", MaxIterations)
		}
		items = append(items, part)
	}
	return items, nil
}

func (n Node) Compare(actual, expected string) (bool, error) {
	switch n.Operator {
	case "等于":
		return actual == expected, nil
	case "不等于":
		return actual != expected, nil
	case "包含":
		return strings.Contains(actual, expected), nil
	case "不包含":
		return !strings.Contains(actual, expected), nil
	case "为空":
		return actual == "", nil
	case "不为空":
		return actual != "", nil
	}
	number := func(label, s string) (float64, error) {
		f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
		if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
			return 0, fmt.Errorf("%s无法转换为有效数字", label)
		}
		return f, nil
	}
	left, err := number("变量「"+n.Variable+"」的内容", actual)
	if err != nil {
		return false, err
	}
	right, err := number("比较内容", expected)
	if err != nil {
		return false, err
	}
	switch n.Operator {
	case "大于":
		return left > right, nil
	case "小于":
		return left < right, nil
	case "大于等于":
		return left >= right, nil
	case "小于等于":
		return left <= right, nil
	}
	return false, errors.New("未知判断方式")
}

func (n Node) MatchVariable(vars Variables, expected string) (bool, error) {
	value, ok := vars[n.Variable]
	switch n.Operator {
	case "存在":
		return ok, nil
	case "不存在":
		return !ok, nil
	}
	if !ok {
		return false, fmt.Errorf("变量「%s」不存在", n.Variable)
	}
	if value == nil {
		return false, fmt.Errorf("变量「%s」尚未获取", n.Variable)
	}
	return n.Compare(*value, expected)
}

// Visit each reachable definition without crossing a terminal in its lane.
func Walk(nodes []Node, visit func(Node)) {
	for _, n := range nodes {
		visit(n)
		for _, lane := range n.Branches {
			Walk(lane.Nodes, visit)
		}
		if n.Name == Stop || n.Name == Break || n.Name == Continue {
			return
		}
	}
}
