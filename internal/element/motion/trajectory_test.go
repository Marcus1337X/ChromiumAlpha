package motion

import (
	"math"
	"testing"
)

func TestArcAndLimits(t *testing.T) {
	box := Point{1920, 1080}
	for _, pair := range [][2]Point{{{0, 0}, box}, {{0, 1}, {0, 8}}, {{800, 600}, {799, 601}}, {{1200, 100}, {25, 910}}, {{1800, 1000}, {20, 1000}}} {
		a, b := pair[0], pair[1]
		size := Point{23, 12}
		p := newPath(a, b, size, box)
		for i := 1; i < 100; i++ {
			length := p.lengths[16] * float64(i) / 100
			u := p.inverse(length)
			k := int(u * 16)
			if math.Abs(p.lengths[k]+p.arc(float64(k)/16, u)-length) > 1e-8 {
				t.Fatal("arc inverse", u)
			}
		}
		m, err := Plan(a, b, size, box)
		if err != nil {
			t.Fatal(err)
		}
		for i := 0; i <= 1024; i++ {
			s := m.At(m.Duration * float64(i) / 1024)
			if s.P.margin(box) < -1e-6 || s.V.norm() > speedLimit || s.A.norm() > accelLimit || s.J.norm() > jerkLimit {
				t.Fatal("bounds", i, s)
			}
		}
		for i, pos := range []Point{a, b} {
			s := m.sample(float64(i))
			if s.P.Distance(pos) > 1e-7 || s.V.norm()+s.A.norm()+s.J.norm() > 1e-6 {
				t.Fatal("endpoint", s)
			}
		}
	}
	if _, err := Plan(Point{}, Point{-1, 5}, Point{10, 10}, box); err == nil {
		t.Fatal("outside viewport")
	}
}
func TestCorrectionContinuity(t *testing.T) {
	from := State{Point{500, 350}, Point{700, -160}, Point{-72, 120}, Point{800, 11}}
	goal := Point{740, 285}
	m, ok := Correct(from, goal, Point{30, 20}, Point{900, 700}, .5)
	if !ok {
		t.Fatal("no correction")
	}
	s := m.At(0)
	if s.P != from.P || s.V.Distance(from.V) > 1e-6 || s.A.Distance(from.A) > 1e-6 || s.J.Distance(from.J) > 1e-6 {
		t.Fatal("discontinuous", s)
	}
	if m.sample(1) != (State{P: goal}) {
		t.Fatal("not at rest")
	}
}
