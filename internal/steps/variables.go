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
		case SetVariable, ClearVariable, DeleteVariable:
			if _, ok := vars[n.Variable]; !ok {
				return nil, fmt.Errorf("第 %d 步「%s」：请选择已有变量或新建变量", i+1, n.DisplayName())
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
	_, exists := v[name]
	switch n.Name {
	case SetVariable:
		value, err := v.Expand(n.Text)
		if err != nil {
			return err
		}
		v[name] = &value
	case ClearVariable, DeleteVariable:
		if !exists {
			return fmt.Errorf("变量「%s」不存在", name)
		}
		if n.Name == DeleteVariable {
			delete(v, name)
		} else {
			v[name] = new(string)
		}
	}
	return nil
}
