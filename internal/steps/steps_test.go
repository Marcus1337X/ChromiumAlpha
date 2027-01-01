package steps

import (
	"testing"
	"time"
)

func TestVariableReferences(t *testing.T) {
	nodes := []Node{{Name: ReadURL, Variable: "网址"}}
	if _, err := NewVariables([]Preset{{Name: "网址"}}, nodes); err == nil {
		t.Fatal("duplicate accepted")
	}
	v, err := NewVariables([]Preset{{Name: "编号", Value: "{{网址}}"}}, nodes)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = v.Expand("{{网址}}"); err == nil {
		t.Fatal("used pending data")
	}
	if got, err := v.Expand("https://example.com/{{编号}}"); err != nil || got != "https://example.com/{{网址}}" {
		t.Fatal(got, err)
	}
	if err = v.Apply(Node{Name: DeleteVariable, Variable: "编号"}); err != nil {
		t.Fatal(err)
	}
	if _, err = v.Expand("{{编号}}"); err == nil {
		t.Fatal("used deleted data")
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
