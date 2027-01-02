package element

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

type Rule struct {
	Kind     string   `json:"kind"`
	Order    int      `json:"order"`
	Segments []string `json:"segments"`
}
type Anchor struct {
	Tag   string `json:"tag"`
	Name  string `json:"name"`
	Value string `json:"value"`
}
type Host struct {
	Anchor
	Container *Anchor `json:"container,omitempty"`
	Kind      string  `json:"kind"`
	Origin    string  `json:"origin"`
	Path      string  `json:"path"`
}
type Position struct {
	Index int `json:"index"`
	Count int `json:"count"`
}

type Spec struct {
	Position  *Position `json:"position,omitempty"`
	Version   int       `json:"version"`
	Generator struct {
		Source   string `json:"source"`
		Revision string `json:"revision"`
		Adapter  int    `json:"adapterVersion"`
	} `json:"generator"`
	Intent string `json:"intent"`
	Name   string `json:"name"`
	Page   struct {
		Origin string `json:"origin"`
		Path   string `json:"path"`
	} `json:"page"`
	ContextPath []Host   `json:"contextPath"`
	Scope       []Anchor `json:"scope"`
	Identity    struct {
		Tag   string `json:"tag"`
		Type  string `json:"type"`
		Role  string `json:"role"`
		Label string `json:"label"`
		Name  string `json:"name"`
		Key   string `json:"key"`
		Hint  string `json:"hint,omitempty"`
		DomID string `json:"domId,omitempty"`
	} `json:"identity"`
	Confidence string `json:"confidence,omitempty"`
	Primary    Rule   `json:"primary"`
	Fallbacks  []Rule `json:"fallbacks"`
}

func (s *Spec) Validate(intent string) error {
	if s != nil && s.Confidence == "pending" {
		if s.Position != nil {
			return fmt.Errorf("请先测试并确认第 %d 个元素", s.Position.Index)
		}
		return reason("UNCONFIRMED")
	}
	return s.validateSaved(intent)
}

func (s *Spec) validateSaved(intent string) error {
	if s == nil {
		return errors.New("请选择网页元素")
	}
	if s.Version != 2 || s.Generator.Adapter != 1 || s.Generator.Source != "devtools-recorder" {
		return errors.New("不支持此元素版本，请重新拾取")
	}
	if p := s.Position; p != nil && (p.Count < 2 || p.Index < 1 || p.Index > p.Count || (s.Confidence != "pending" && s.Confidence != "weak")) {
		return reason("INVALID_RULE")
	}
	if s.ContextPath == nil || len(s.ContextPath) > 16 {
		return reason("PATH_DEPTH")
	}
	for _, host := range s.ContextPath {
		if c := host.Container; c != nil && (c.Tag == "" || len(c.Tag) > 80 || c.Name == "" || len(c.Name) > 64 || c.Value == "" || len(c.Value) > 512) {
			return reason("INVALID_RULE")
		}
		if (host.Kind != "frame" && host.Kind != "shadow") || host.Tag == "" || len(host.Tag) > 80 || len(host.Name) > 64 || len(host.Value) > 512 || host.Origin == "" || host.Path == "" {
			return reason("INVALID_RULE")
		}
	}
	u, err := url.Parse(s.Page.Origin)
	id := s.Identity
	embedded := s.Page.Path == "about:srcdoc" || s.Page.Path == "about:blank"
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || (!embedded && !strings.HasPrefix(s.Page.Path, "/")) {
		return reason("INVALID_RULE")
	}
	if s.Intent != intent || s.Scope == nil || len(s.Scope) > 6 || s.Fallbacks == nil || len(s.Fallbacks) > 11 {
		return reason("INVALID_RULE")
	}
	if s.Confidence != "" && s.Confidence != "weak" && s.Confidence != "pending" && s.Confidence != "high" && s.Confidence != "medium" {
		return reason("INVALID_RULE")
	}
	if id.Tag == "" || (s.Confidence != "weak" && s.Confidence != "pending" && id.Name == "" && id.Label == "" && id.Key == "") || len(id.Label) > 512 || len(id.Name) > 512 || len(id.Key) > 512 || len(id.Hint) > 512 || len(id.DomID) > 512 {
		return reason("INVALID_RULE")
	}
	for _, a := range s.Scope {
		if a.Tag == "" || a.Value == "" || len(a.Value) > 512 || len(a.Tag) > 80 || len(a.Name) > 80 {
			return reason("INVALID_RULE")
		}
	}
	for _, r := range append([]Rule{s.Primary}, s.Fallbacks...) {
		if len(r.Segments) == 0 || len(r.Segments) > 16 {
			return reason("INVALID_RULE")
		}
		switch r.Kind {
		case "css":
			depth := 1
			for _, host := range s.ContextPath {
				if host.Kind == "frame" {
					depth = 1
				} else {
					depth++
				}
			}
			if len(r.Segments) != depth {
				return reason("INVALID_RULE")
			}
		case "xpath", "text", "relative":
			if len(r.Segments) != 1 {
				return reason("INVALID_RULE")
			}
		case "aria", "pierce":
		default:
			return reason("INVALID_RULE")
		}
		for _, part := range r.Segments {
			if len(part) == 0 || len(part) > 4096 {
				return reason("INVALID_RULE")
			}
		}
	}
	return nil
}

type Report struct {
	Checked     *bool    `json:"checked,omitempty"`
	Value       string   `json:"value,omitempty"`
	Conflicts   []string `json:"conflicts,omitempty"`
	Width       float64  `json:"width"`
	Height      float64  `json:"height"`
	Suggestions []struct {
		Evidence []string `json:"evidence"`
		Position string   `json:"position"`
	} `json:"suggestions,omitempty"`
	X         float64 `json:"x"`
	Y         float64 `json:"y"`
	Code      string  `json:"code"`
	Count     int     `json:"count"`
	Rule      string  `json:"rule"`
	Visible   bool    `json:"visible"`
	Viewport  bool    `json:"viewport"`
	Readiness string  `json:"readiness"`
	Spec      *Spec   `json:"spec,omitempty"`
}

var messages = map[string]string{
	"COUNT_CHANGED":         "相似元素数量已变化，请重新拾取",
	"UNCONFIRMED":           "目标待确认，请重新拾取可区分的元素",
	"NOT_READY":             "目标当前不可操作，请检查禁用、只读或可见状态",
	"BLOCKED":               "目标被其他内容遮挡，请检查弹窗或加载遮罩",
	"REPLACED":              "目标已被替换，请重新定位",
	"ARIA_UNAVAILABLE":      "当前浏览器无法验证无障碍定位规则",
	"ACTION_UNCERTAIN":      "操作可能已经生效，请核实后再继续",
	"RECORDER_UNAVAILABLE":  unavailable.Error(),
	"PAGE_CHANGED":          changed.Error(),
	"PAGE_BACKGROUND":       "选中了页面背景，请指向具体控件",
	"FRAME_HOST":            "选中了框架边缘，请指向框架内的元素",
	"EMBEDDED_CONTENT":      "无法拾取嵌入内容中的元素",
	"CANVAS_CONTENT":        "画布内部没有可单独拾取的网页元素",
	"CLOSED_SHADOW":         "无法拾取封闭组件的内部元素",
	"HOST_AMBIGUOUS":        "无法区分多个相同组件，请选择有独立标识的控件",
	"PATH_DEPTH":            "目标嵌套层级过深，请选择外层控件",
	"NO_SUPPORTED_SELECTOR": "无法可靠识别此目标，请选择更具体的控件",
	"INVALID_RULE":          "元素规则无效，请重新拾取",
	"SCOPE_MISSING":         "找不到原来的表单或数据行，请检查页面内容",
	"NOT_FOUND":             "未找到目标元素，请检查当前页面",
	"AMBIGUOUS":             "找到多个相似目标，请选择更具体的控件",
	"IDENTITY_CONFLICT":     "目标与拾取时的信息不一致，请重新拾取",
	"SESSION_LOST":          "浏览器连接已断开，当前步骤未完成",
	"STILL_PRESENT":         "等待超时，目标仍在页面中",
}

func reason(code string) error {
	if msg, ok := messages[code]; ok {
		return errors.New(msg)
	}
	return fmt.Errorf("无法确认目标，请重新拾取（%s）", code)
}
