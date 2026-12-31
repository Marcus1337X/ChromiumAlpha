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
	for _, addr := range []string{"", "https://", "example.com", "file:///a", "javascript:alert(1)"} {
		if Validate([]Node{{Name: Open, URL: addr}}) == nil {
			t.Errorf("accepted %q", addr)
		}
	}
	if err := Validate([]Node{{Name: Open, URL: "https://example.com/a?q=1#b"}}); err != nil {
		t.Fatal(err)
	}
}
