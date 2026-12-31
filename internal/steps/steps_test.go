package steps

import "testing"

func TestValidateEnvironmentNodes(t *testing.T) {
	if err := Validate([]Node{{Name: Launch}, {Name: Pause}, {Name: Reset}, {Name: Terminate}}); err != nil {
		t.Fatal(err)
	}
	if err := Validate([]Node{{Name: "打开网页"}}); err == nil {
		t.Fatal("removed operation was accepted")
	}
}
