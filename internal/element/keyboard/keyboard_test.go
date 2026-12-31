package keyboard

import (
	"testing"
	"time"
)

func TestUSLayout(t *testing.T) {
	if len(layout) != 104 {
		t.Fatal(len(layout))
	}
	for _, text := range []string{"\t", "\n", "\x00", "\u200b", "e\u0301", "👨‍👧", "A", "!"} {
		if textKey(text) != "" {
			t.Fatalf("unsafe physical input: %q", text)
		}
	}
	if textKey("a") != "KeyA" || textKey(" ") != "Space" || keyEvent("Digit1", 8).Text != "!" || keyEvent("ControlRight", 0).Location != 2 {
		t.Fatal("incorrect US layout")
	}
}
func TestTimingBounds(t *testing.T) {
	r := newRhythm()
	for i := 0; i < 500; i++ {
		if d := dwell(); d < 38*time.Millisecond || d > 175*time.Millisecond {
			t.Fatal(d)
		}
		if d := transition(); d < 24*time.Millisecond || d > 155*time.Millisecond {
			t.Fatal(d)
		}
		if d := r.interval("\n", "文", i, 500, true); d < 75*time.Millisecond || d > 2295*time.Millisecond {
			t.Fatal(d)
		}
		if d := r.interval("a", "a", i, 500, false); d < 52*time.Millisecond || d > 2195*time.Millisecond {
			t.Fatal(d)
		}
	}
}
