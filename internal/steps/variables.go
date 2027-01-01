package steps

import (
	"fmt"
	"regexp"
	"strings"
)

type Preset struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// An absent entry has been deleted. A nil value is waiting for acquisition.
type Variables map[string]*string

var reference = regexp.MustCompile(`\{\{([^{}\r\n]+)\}\}`)

func NewVariables(presets []Preset, nodes []Node) (Variables, error) {
	vars := Variables{}
	add := func(name string, value *string) error {
		if name == "" || strings.TrimSpace(name) != name || strings.ContainsAny(name, "{}\r\n") {
			return fmt.Errorf("请填写有效的变量名称")
		}
		if _, exists := vars[name]; exists {
			return fmt.Errorf("变量「%s」重名", name)
		}
		vars[name] = value
		return nil
	}
	for _, p := range presets {
		if err := add(p.Name, &p.Value); err != nil {
			return nil, err
		}
	}
	for _, n := range nodes {
		switch n.Name {
		case ReadText, ReadURL, ReadTitle:
			if err := add(n.Variable, nil); err != nil {
				return nil, err
			}
		}
	}
	for i, n := range nodes {
		if n.Name == Stop {
			break
		}
		switch n.Name {
		case AppendVariable, ReplaceVariable, ClearVariable, DeleteVariable:
			if _, ok := vars[n.Variable]; !ok {
				return nil, fmt.Errorf("第 %d 步「%s」：请选择目标变量", i+1, n.DisplayName())
			}
		}
	}
	return vars, nil
}

// Only parse the original template. Browser data may itself contain braces.
func (v Variables) Expand(template string) (string, error) {
	var err error
	result := reference.ReplaceAllStringFunc(template, func(token string) string {
		if err != nil {
			return ""
		}
		name := token[2 : len(token)-2]
		value, ok := v[name]
		if !ok {
			err = fmt.Errorf("变量「%s」不存在", name)
			return ""
		}
		if value == nil {
			err = fmt.Errorf("变量「%s」尚未获取", name)
			return ""
		}
		return *value
	})
	return result, err
}

func (v Variables) Apply(n Node) error {
	name := n.Variable
	current, exists := v[name]
	// Whole replacement can assign a fresh value even after a runtime deletion.
	whole := n.Name == ReplaceVariable && n.Mode == "whole"
	if !exists && !whole {
		return fmt.Errorf("变量「%s」不存在", name)
	}
	switch n.Name {
	case DeleteVariable:
		delete(v, name)
		return nil
	case ClearVariable:
		v[name] = new(string)
		return nil
	}
	if current == nil && !whole {
		return fmt.Errorf("变量「%s」尚未获取", name)
	}
	var find string
	if n.Name == ReplaceVariable && !whole {
		var err error
		find, err = v.Expand(n.Find)
		if err != nil {
			return err
		}
		if find == "" {
			return fmt.Errorf("查找内容不能为空")
		}
		if !strings.Contains(*current, find) {
			return nil
		}
	}
	value, err := v.Expand(n.Text)
	if err != nil {
		return err
	}
	switch n.Mode {
	case "prepend":
		value += *current
	case "append":
		value = *current + value
	case "first":
		value = strings.Replace(*current, find, value, 1)
	case "all":
		value = strings.ReplaceAll(*current, find, value)
	}
	v[name] = &value
	return nil
}
