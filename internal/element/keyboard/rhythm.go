package keyboard

import (
	"math"
	"math/rand/v2"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Rejection sampling preserves the conditional distribution, without point masses at the bounds.
func sample(median, sigma, low, high float64) time.Duration {
	for {
		ms := median * math.Exp(sigma*rand.NormFloat64())
		if ms >= low && ms <= high {
			return time.Duration(ms * float64(time.Millisecond))
		}
	}
}

func dwell() time.Duration      { return sample(82, .29, 38, 175) }
func transition() time.Duration { return sample(62, .33, 24, 155) }

type rhythm struct {
	base, local float64
	run         time.Duration
	last        time.Time
}

func newRhythm() rhythm {
	return rhythm{base: float64(sample(139, .21, 87, 212)) / float64(time.Millisecond)}
}

func (r *rhythm) interval(previous, current string, index, total int, commit bool) time.Duration {
	now := time.Now()
	dt := now.Sub(r.last)
	r.last = now
	if dt > 3*time.Second {
		dt = 0
		r.run = 0
	}
	r.run += dt
	// Exact OU transition in log-rate space, with a 2.4 s relaxation time.
	decay := math.Exp(-dt.Seconds() / 2.4)
	r.local = decay*r.local + .16*math.Sqrt(1-decay*decay)*rand.NormFloat64()
	a, _ := utf8.DecodeRuneInString(previous)
	b, _ := utf8.DecodeRuneInString(current)
	pace := r.base * math.Exp(-r.local)
	switch {
	case previous == current:
		pace *= .81
	case unicode.IsSpace(b):
		pace *= .84
	case unicode.IsPunct(b) || unicode.IsSymbol(b):
		pace *= 1.24
	case unicode.IsDigit(a) != unicode.IsDigit(b) || unicode.IsLetter(a) != unicode.IsLetter(b):
		pace *= 1.16
	case strings.Contains(" th he in er an re on at en nd ", " "+strings.ToLower(previous+current)+" "):
		pace *= .85
	}
	low, high := 52., 345.
	if commit {
		pace *= 1.22
		low, high = 75, 445
	}
	ordinary := sample(max(low, min(high, pace)), .26, low, high)
	// One categorical draw per boundary: burst, hesitation, or a thinking pause.
	fatigue := min(1., r.run.Seconds()/14) * min(1., float64(total)/50)
	hesitation, think := .018+.07*fatigue, .003+.04*fatigue
	switch {
	case strings.ContainsAny(previous, "\r\n\u2028\u2029"):
		think = .62
		if strings.ContainsAny(current, "\r\n\u2028\u2029") {
			think = .04
		}
		hesitation = .23
	case strings.ContainsRune("。！？.!?；;", a):
		think = .22
		hesitation = .32
	case unicode.IsPunct(a):
		hesitation = .27
	case unicode.IsSpace(a):
		hesitation = .14
	}
	if index < 3 {
		think *= .6
	}
	draw := rand.Float64()
	if draw < think {
		r.run = 0
		return ordinary + sample(690, .46, 360, 1850)
	}
	if draw < think+hesitation {
		return ordinary + sample(178, .36, 80, 355)
	}
	return ordinary
}
