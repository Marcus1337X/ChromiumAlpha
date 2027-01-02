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

type Inputs struct {
	Variables
	Script func(string) (string, error)
}

func UsesScripts(nodes []Node) bool {
	found := false
	Walk(nodes, func(n Node) {
		if strings.Contains(n.Text, "$[") || strings.Contains(n.URL, "$[") || strings.Contains(n.Count, "$[") {
			found = true
		}
	})
	return found
}

var reference = regexp.MustCompile(`\$\{[^{}\r\n]+\}|\{\{[^{}\r\n]+\}\}|\$\[[^\[\]\r\n]+\]`)

func variableName(token string) string {
	if token[0] == '{' {
		return token[2 : len(token)-2]
	}
	return token[2 : len(token)-1]
}

func NewVariables(presets []Preset, nodes []Node) (Variables, error) {
	vars := Variables{}
	var all []Node
	loop := false
	Walk(nodes, func(n Node) { all = append(all, n); loop = loop || n.IsLoop() })
	add := func(name string, value *string) error {
		if loop && IsLoopName(name) {
			return fmt.Errorf("「%s」是循环内置变量，请修改变量名称", name)
		}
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
		if strings.TrimSpace(p.Value) == "" {
			return nil, fmt.Errorf("变量「%s」的内容不能为空", p.Name)
		}
		if err := add(p.Name, &p.Value); err != nil {
			return nil, err
		}
	}
	for _, n := range all {
		switch n.Name {
		case ReadText, ReadURL, ReadTitle:
			if err := add(n.Variable, nil); err != nil {
				return nil, err
			}
		}
	}
	for i, n := range all {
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
func (in Inputs) Expand(template string) (string, error) {
	var err error
	result := reference.ReplaceAllStringFunc(template, func(token string) string {
		if err != nil {
			return ""
		}
		name := variableName(token)
		if token[1] == '[' {
			var output string
			output, err = in.Script(name)
			return output
		}
		value, ok := in.Variables[name]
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

func (in Inputs) Apply(n Node) error {
	v := in.Variables
	name := n.Variable
	current, exists := v[name]
	if !exists {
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
	if current == nil {
		return fmt.Errorf("变量「%s」尚未获取", name)
	}
	var find string
	if n.Name == ReplaceVariable || n.Partial {
		find = n.Find
		if find == "" {
			return fmt.Errorf("匹配内容不能为空")
		}
		if !strings.Contains(*current, find) {
			return nil
		}
	}
	value, err := in.Expand(n.Text)
	if err != nil {
		return err
	}
	if n.Name == AppendVariable {
		part := *current
		if n.Partial {
			part = find
		}
		if n.Mode == "prepend" {
			value += part
		} else {
			value = part + value
		}
	}
	if find != "" {
		value = strings.ReplaceAll(*current, find, value)
	}
	v[name] = &value
	return nil
}
