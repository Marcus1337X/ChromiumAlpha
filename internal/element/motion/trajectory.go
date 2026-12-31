package motion

import (
	"errors"
	"math"
	"math/rand/v2"
)

type State struct{ P, V, A, J Point }

func (s State) scale(t float64) State {
	return State{s.P, s.V.mul(t), s.A.mul(t * t), s.J.mul(t * t * t)}
}

type Trajectory struct {
	Duration float64
	End      Point
	sample   func(float64) State
}

func (m Trajectory) At(seconds float64) State {
	if seconds >= m.Duration {
		return State{P: m.End}
	}
	return m.sample(max(0., seconds) / m.Duration).scale(1 / m.Duration)
}

// Limits in CSS pixels per second, second squared and second cubed.
const speedLimit, accelLimit, jerkLimit = 3100., 21000., 280000.

var infeasible = errors.New("无法在网页可视范围内规划鼠标轨迹")

// Uniform time dilation divides velocity, acceleration and jerk by T, T², T³.
// Solve all three constraints on the full, perturbed reference, with a sampling margin.
func minimum(sample func(float64) State, box Point) float64 {
	var velocity, accel, jerk float64
	for i := 0; i <= 256; i++ {
		s := sample(float64(i) / 256)
		if s.P.margin(box) < -1e-7 {
			return math.Inf(1)
		}
		velocity = max(velocity, s.V.norm())
		accel = max(accel, s.A.norm())
		jerk = max(jerk, s.J.norm())
	}
	return 1.015 * max(velocity/speedLimit, math.Sqrt(accel/accelLimit), math.Cbrt(jerk/jerkLimit))
}

func fitts(delta, size Point) float64 {
	d := delta.norm()
	if d == 0 {
		return .09
	}
	width := max(1., min(size.X*d/math.Abs(delta.X), size.Y*d/math.Abs(delta.Y)))
	return (.085 + .087*math.Log2(1+d/width)) * (.9 + .2*rand.Float64())
}

func Plan(start, end, size, box Point) (Trajectory, error) {
	if start.margin(box) < 0 || end.margin(box) < 0 {
		return Trajectory{}, infeasible
	}
	if start.Distance(end) < 1e-7 {
		return Trajectory{End: end}, nil
	}
	p := newPath(start, end, size, box)
	duration := max(fitts(end.sub(start), size), minimum(p.at, box))
	if math.IsInf(duration, 1) || math.IsNaN(duration) {
		return Trajectory{}, infeasible
	}
	return Trajectory{duration, end, p.at}, nil
}

// Degree-seven Hermite interpolation in Bernstein form. Four repeated end
// controls enforce rest. The first four encode the complete incoming state.
type segment [8]Point

func (b segment) at(t float64) State {
	var s State
	for n := 7; n > 0; n-- {
		switch n {
		case 3:
			s.J = b[3].sub(b[2].mul(3)).add(b[1].mul(3)).sub(b[0]).mul(210)
		case 2:
			s.A = b[2].sub(b[1].mul(2)).add(b[0]).mul(42)
		case 1:
			s.V = b[1].sub(b[0]).mul(7)
		}
		for i := 0; i < n; i++ {
			b[i] = b[i].mul(1 - t).add(b[i+1].mul(t))
		}
	}
	s.P = b[0]
	return s
}

func Correct(from State, end, size, box Point, remaining float64) (Trajectory, bool) {
	base := max(.09, remaining, fitts(end.sub(from.P), size)*.7)
	for _, factor := range []float64{1, .85, 1.15, .7, 1.35, 1.65, 2, 2.5, 3} {
		d := base * factor
		s := from.scale(d)
		b := segment{s.P, s.P.add(s.V.mul(1. / 7)), s.P.add(s.V.mul(2. / 7)).add(s.A.mul(1. / 42)),
			s.P.add(s.V.mul(3. / 7)).add(s.A.mul(3. / 42)).add(s.J.mul(1. / 210)), end, end, end, end}
		inside := true
		for _, p := range b {
			if p.margin(box) < 0 {
				inside = false
				break
			}
		}
		if inside && minimum(b.at, box) <= d {
			return Trajectory{d, end, b.at}, true
		}
	}
	return Trajectory{}, false
}
