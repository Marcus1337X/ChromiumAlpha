package steps

import "testing"

func TestValidateEnvironmentNodes(t *testing.T) {
	if err := Validate([]Node{{Name: Launch}, {Name: Pause}, {Name: Reset}, {Name: Stop}}); err != nil {
		t.Fatal(err)
	}
	if err := Validate([]Node{{Name: "点击元素"}}); err == nil {
		t.Fatal("removed operation was accepted")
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
