// Package motion builds a continuous pointer reference in CSS pixels and seconds.
package motion

import (
	"math"
	"math/rand/v2"
)

type Point struct{ X, Y float64 }

func (p Point) add(q Point) Point        { return Point{p.X + q.X, p.Y + q.Y} }
func (p Point) sub(q Point) Point        { return Point{p.X - q.X, p.Y - q.Y} }
func (p Point) mul(k float64) Point      { return Point{p.X * k, p.Y * k} }
func (p Point) dot(q Point) float64      { return p.X*q.X + p.Y*q.Y }
func (p Point) norm() float64            { return math.Hypot(p.X, p.Y) }
func (p Point) Distance(q Point) float64 { return p.sub(q).norm() }
func (p Point) margin(box Point) float64 { return min(p.X, p.Y, box.X-p.X, box.Y-p.Y) }

type cubic struct {
	a, b, c, d Point
	lengths    [17]float64
}

func curve(a, b, c, d Point) cubic {
	// Power basis for Horner evaluation.
	p := cubic{a: a, b: b.sub(a).mul(3), c: c.sub(b.mul(2)).add(a).mul(3), d: d.sub(c.mul(3)).add(b.mul(3)).sub(a)}
	for i := 1; i < len(p.lengths); i++ {
		p.lengths[i] = p.lengths[i-1] + p.arc(float64(i-1)/16, float64(i)/16)
	}
	return p
}
func (p *cubic) velocity(u float64) Point { return p.d.mul(3 * u).add(p.c.mul(2)).mul(u).add(p.b) }

// Eight-point Gauss-Legendre quadrature in each bracket.
func (p *cubic) arc(a, b float64) float64 {
	mid, h := (a+b)/2, (b-a)/2
	sum := 0.
	for i, x := range [...]float64{.1834346424956498, .525532409916329, .7966664774136267, .9602898564975363} {
		w := [...]float64{.362683783378362, .3137066458778873, .2223810344533745, .1012285362903763}
		sum += w[i] * (p.velocity(mid-h*x).norm() + p.velocity(mid+h*x).norm())
	}
	return h * sum
}
func (p *cubic) inverse(length float64) float64 {
	if length <= 0 {
		return 0
	}
	if length >= p.lengths[16] {
		return 1
	}
	i := 0
	for p.lengths[i+1] < length {
		i++
	}
	left, right := float64(i)/16, float64(i+1)/16
	base := left
	u := left + (right-left)*(length-p.lengths[i])/(p.lengths[i+1]-p.lengths[i])
	for range 32 {
		err := p.lengths[i] + p.arc(base, u) - length
		if math.Abs(err) < 1e-12*p.lengths[16] {
			break
		}
		if err < 0 {
			left = u
		} else {
			right = u
		}
		u -= err / p.velocity(u).norm()
		if u <= left || u >= right {
			u = (left + right) / 2
		}
	}
	return u
}

// Carry value and three derivatives, avoiding finite differencing near rest.
type jet struct{ p, v, a, j float64 }

func (x jet) add(y jet) jet       { return jet{x.p + y.p, x.v + y.v, x.a + y.a, x.j + y.j} }
func (x jet) scale(k float64) jet { return jet{x.p * k, x.v * k, x.a * k, x.j * k} }
func (x jet) mul(y jet) jet {
	return jet{x.p * y.p, x.v*y.p + x.p*y.v, x.a*y.p + 2*x.v*y.v + x.p*y.a, x.j*y.p + 3*x.a*y.v + 3*x.v*y.a + x.p*y.j}
}
func (x jet) fourth() jet { y := x.mul(x); return y.mul(y) }
func progress(t jet, skew float64) jet {
	// w=t+k*t*(1-t), w' >= 1-|k|. Minimum-snap endpoints remain at rest.
	w := t.add(t.mul(jet{p: 1}.add(t.scale(-1))).scale(skew))
	return w.fourth().mul(jet{p: 35}.add(w.mul(jet{p: -84}.add(w.mul(jet{p: 70}.add(w.scale(-20)))))))
}

type path struct {
	cubic
	skew   float64
	noise  [13]float64
	normal Point
}

func newPath(start, end, size, box Point) *path {
	delta := end.sub(start)
	dist := delta.norm()
	normal := Point{-delta.Y / dist, delta.X / dist}
	// Strictly ordered longitudinal projections guarantee nonzero tangent.
	bend := (rand.Float64() - .5) * min(.33*dist, 150+size.norm()*.1)
	control := func(f float64) Point {
		base := start.add(delta.mul(f))
		offset := bend + (rand.Float64()-.5)*dist*.085
		limit := max(0., base.margin(box)) * .9
		return base.add(normal.mul(max(-limit, min(limit, offset))))
	}
	b, c := control(.22+.16*rand.Float64()), control(.62+.16*rand.Float64())
	p := &path{cubic: curve(start, b, c, end), skew: .56 * (rand.Float64() - .5)}
	// Both interior Bernstein weights sum to 3u(1-u). This provides a
	// continuous lower bound on viewport clearance even at an edge.
	amplitude := min(2.8, dist*.012, .7*max(0., min(b.margin(box), c.margin(box))))
	p.normal = normal.mul(amplitude)
	z := rand.NormFloat64()
	const rho = .62
	for i := range p.noise {
		z = rho*z + math.Sqrt(1-rho*rho)*rand.NormFloat64()
		signal := progress(jet{p: float64(i) / 12, v: 1}, p.skew)
		p.noise[i] = math.Tanh(z*.65) * min(1., math.Abs(signal.v)/2+math.Abs(signal.a)/18)
	}
	return p
}

func (p *path) at(t float64) State {
	s := progress(jet{p: t, v: 1}, p.skew).scale(p.lengths[16])
	u := p.inverse(s.p)
	v, a, j := p.velocity(u), p.c.mul(2).add(p.d.mul(6*u)), p.d.mul(6)
	// Differentiate L(u(t))=s(t) three times. The normal acceleration
	// and jerk include curvature and its arc-length derivative.
	speed := v.norm()
	ds := v.dot(a) / speed
	dds := (a.dot(a) + v.dot(j) - ds*ds) / speed
	du := s.v / speed
	ddu := (s.a - ds*du*du) / speed
	dddu := (s.j - dds*du*du*du - 3*ds*du*ddu) / speed
	// Symmetric low-pass convolution with a compact C3 kernel (1-x²)^4.
	var filtered jet
	for i, z := range p.noise {
		x := jet{p: (12*t - float64(i)) / 3, v: 4}
		if math.Abs(x.p) < 1 {
			filtered = filtered.add(jet{p: 1}.add(x.mul(x).scale(-1)).fourth().scale(z / 6))
		}
	}
	q := jet{u, du, ddu, dddu}
	envelope := q.mul(jet{p: 1}.add(q.scale(-1))).scale(4).fourth()
	n := filtered.mul(envelope)
	return State{
		P: p.d.mul(u).add(p.c).mul(u).add(p.b).mul(u).add(p.a).add(p.normal.mul(n.p)),
		V: v.mul(du).add(p.normal.mul(n.v)),
		A: a.mul(du * du).add(v.mul(ddu)).add(p.normal.mul(n.a)),
		J: j.mul(du * du * du).add(a.mul(3 * du * ddu)).add(v.mul(dddu)).add(p.normal.mul(n.j)),
	}
}
