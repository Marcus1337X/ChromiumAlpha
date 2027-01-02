package steps

import (
	"testing"
	"time"
)

func TestVariableReferences(t *testing.T) {
	nodes := []Node{{Name: ReadURL, Variable: "网址"}}
	if _, err := NewVariables([]Preset{{Name: "网址", Value: "example.com"}}, nodes); err == nil {
		t.Fatal("duplicate accepted")
	}
	if _, err := NewVariables([]Preset{{Name: "空白", Value: " \t\n"}}, nil); err == nil {
		t.Fatal("blank preset accepted")
	}
	v, err := NewVariables([]Preset{{Name: "编号", Value: "${网址}"}}, nodes)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = (Inputs{Variables: v}).Expand("${网址}"); err == nil {
		t.Fatal("used pending data")
	}
	if got, err := (Inputs{Variables: v}).Expand("https://example.com/${编号}"); err != nil || got != "https://example.com/${网址}" {
		t.Fatal(got, err)
	}
	if err = (Inputs{Variables: v}).Apply(Node{Name: DeleteVariable, Variable: "编号"}); err != nil {
		t.Fatal(err)
	}
	if _, err = (Inputs{Variables: v}).Expand("${编号}"); err == nil {
		t.Fatal("used deleted data")
	}
}

func TestVariableEdits(t *testing.T) {
	appendNode := Node{Name: AppendVariable, Mode: "append", Variable: "内容", Text: "前缀${其他}${内容}"}
	if Validate([]Node{appendNode}) == nil {
		t.Fatal("accepted append referencing its target")
	}
	appendNode.Text = "${内容2}$[内容]"
	if err := Validate([]Node{appendNode}); err != nil {
		t.Fatal(err)
	}
	v, err := NewVariables([]Preset{{Name: "内容", Value: "a.A.a"}, {Name: "查找", Value: "a"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct{ action, mode, find, text, want string }{
		{AppendVariable, "prepend", "", "前\n", "前\na.A.a"},
		{AppendVariable, "append", "", "${查找} ", "前\na.A.aa "},
		{AppendVariable, "prepend", "a", "X", "前\nXa.A.XaXa "},
		{AppendVariable, "append", "Xa", "!", "前\nXa!.A.Xa!Xa! "},
		{ReplaceVariable, "", ".", "", "前\nXa!AXa!Xa! "},
		{ReplaceVariable, "", "a", "$1", "前\nX$1!AX$1!X$1! "},
		{ReplaceVariable, "", "不存在", "x", "前\nX$1!AX$1!X$1! "},
	} {
		n := Node{Name: tt.action, Variable: "内容", Mode: tt.mode, Partial: tt.action == AppendVariable && tt.find != "", Find: tt.find, Text: tt.text}
		if err := Validate([]Node{n}); err != nil {
			t.Fatal(err)
		}
		if err := (Inputs{Variables: v}).Apply(n); err != nil || *v["内容"] != tt.want {
			t.Fatalf("%s: %q %v", tt.mode, *v["内容"], err)
		}
	}
	if Validate([]Node{{Name: ReplaceVariable, Text: "x"}}) == nil {
		t.Fatal("accepted missing search")
	}
	*v["内容"] = "${查找}$[脚本]"
	n := Node{Name: ReplaceVariable, Variable: "内容", Find: *v["内容"], Text: "${查找}"}
	if UsesScripts([]Node{n}) {
		t.Fatal("literal search triggered script loading")
	}
	if err := (Inputs{Variables: v}).Apply(n); err != nil || *v["内容"] != "a" {
		t.Fatal("expected literal search and expanded replacement", err)
	}
}

func TestDelay(t *testing.T) {
	for _, value := range []string{"", "-1", "0.0001", "NaN", "1e3", "1s"} {
		if _, err := (Node{Mode: "fixed", Seconds: value}).Duration(); err == nil {
			t.Fatal(value)
		}
	}
	fixed := Node{Name: Delay, Mode: "fixed", Seconds: "1.025"}
	if d, err := fixed.Duration(); err != nil || d != 1025*time.Millisecond {
		t.Fatal(d, err)
	}
	interval := Node{Name: Delay, Mode: "range", Minimum: "0.002", Maximum: "0.001"}
	if Validate([]Node{interval}) == nil {
		t.Fatal("inverted bounds")
	}
	interval.Maximum = "0.002"
	if d, err := interval.Duration(); err != nil || d != 2*time.Millisecond {
		t.Fatal(d, err)
	}
	interval.Maximum = "0.030"
	for range 32 {
		if d, err := interval.Duration(); err != nil || d < 2*time.Millisecond || d > 30*time.Millisecond || d%time.Millisecond != 0 {
			t.Fatal(d, err)
		}
	}
}

func TestValidateEnvironmentNodes(t *testing.T) {
	if err := Validate([]Node{{Name: Launch}, {Name: Pause}, {Name: Reset}, {Name: Stop}}); err != nil {
		t.Fatal(err)
	}
	if err := Validate([]Node{{Name: "点击元素"}}); err == nil {
		t.Fatal("removed operation was accepted")
	}
}

func TestKeyboardParameters(t *testing.T) {
	for _, n := range []Node{{Name: TypeText}, {Name: SingleKey}, {Name: SingleKey, Keys: []string{"Unknown"}}, {Name: SingleKey, Keys: []string{"KeyA", "KeyB"}}, {Name: KeyCombo, Keys: []string{"ShiftLeft"}}, {Name: KeyCombo, Keys: []string{"KeyA", "KeyA"}}, {Name: KeyCombo, Keys: []string{"KeyA", "ControlLeft"}}, {Name: KeyCombo, Keys: []string{"ShiftRight", "ShiftLeft", "Digit2"}}, {Name: KeyCombo, Keys: []string{"ControlLeft", "AltRight"}}, {Name: KeyCombo, Keys: []string{"ControlLeft", "AltLeft", "Delete"}}} {
		if Validate([]Node{n}) == nil {
			t.Fatal("accepted", n)
		}
	}
	if err := Validate([]Node{{Name: TypeText, Text: "  "}, {Name: ClearText}, {Name: SingleKey, Keys: []string{"Enter"}}, {Name: KeyCombo, Keys: []string{"ControlLeft", "ShiftRight", "KeyA"}}}); err != nil {
		t.Fatal(err)
	}
}

func TestValidateWebAddress(t *testing.T) {
	for _, addr := range []string{"", "https://", "example", "a..com", "file:///a", "javascript:alert(1)", "ftp://example.com"} {
		if Validate([]Node{{Name: Open, URL: addr}}) == nil {
			t.Errorf("accepted %q", addr)
		}
	}
	for addr, want := range map[string]string{
		"example.com":               "https://example.com",
		" www.example.com/a?q=1#b ": "https://www.example.com/a?q=1#b",
		"https://example.com":       "https://example.com",
		"http://example.com:8080":   "http://example.com:8080",
	} {
		n := Node{Name: Open, URL: addr}
		if got := n.webAddress(); got != want {
			t.Errorf("%q resolved to %q, want %q", addr, got, want)
		}
	}
}

func TestMouseParameters(t *testing.T) {
	for _, n := range []Node{{Name: Click}, {Name: DoubleClick}, {Name: RightClick}, {Name: Drag}, {Name: Hover}, {Name: Scroll, Distance: "120"}, {Name: Scroll, Direction: "down", Distance: "0"}, {Name: Scroll, Direction: "up", Distance: "-1"}} {
		if Validate([]Node{n}) == nil {
			t.Fatal(n)
		}
	}
	for direction, want := range map[string]float64{"up": -120, "down": 120} {
		n := Node{Name: Scroll, Direction: direction, Distance: "120"}
		if d, err := n.wheel(); err != nil || d != want {
			t.Fatal(d, err)
		}
	}
}

func TestNodeTimeLimit(t *testing.T) {
	for input, want := range map[string]time.Duration{"": 15 * time.Second, "0.125": 125 * time.Millisecond, "60": time.Minute} {
		if got, err := (Node{Timeout: input}).TimeLimit(); err != nil || got != want {
			t.Fatal(input, got, err)
		}
	}
	for _, input := range []string{"0", "-1", "0.0001", "x"} {
		if Validate([]Node{{Name: Reload, Timeout: input}}) == nil {
			t.Fatal("accepted invalid timeout", input)
		}
	}
}
