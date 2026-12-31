package main

import (
	"math"
	"strconv"
	"strings"
)

const (
	growTime  = 1.2 // seconds for the stem to rise
	bloomTime = 2.6 // seconds until the flower is fully open

	ramp = " .:-=+*#%@"
)

// Options controls the size and color of a rendered flower.
type Options struct {
	Width, Height int
	Color         string
}

// palette lists 256-color codes from dark to light.
type palette struct{ petal, center []int }

var palettes = map[string]palette{
	"pink":   {[]int{89, 125, 162, 198, 205, 212, 218}, []int{130, 172, 214, 220, 227}},
	"red":    {[]int{52, 88, 124, 160, 196, 203, 210}, []int{130, 172, 214, 220, 227}},
	"yellow": {[]int{136, 172, 178, 214, 220, 226, 228}, []int{52, 88, 94, 130, 136}},
	"blue":   {[]int{25, 26, 27, 33, 39, 75, 117}, []int{130, 172, 214, 220, 227}},
}

var greens = []int{22, 28, 34, 40, 76}

// Render draws the flower at t seconds: Height lines of Width characters,
// joined by newlines. It is deterministic.
//
// A terminal cell is about twice as tall as it is wide, so one unit here is one
// column wide and each row is two units tall.
func Render(o Options, t float64) string {
	pal := palettes[o.Color]
	w, h := float64(o.Width), float64(o.Height)*2

	grow := ease(t / growTime)
	bloom := ease((t - growTime*0.6) / (bloomTime - growTime*0.6))
	// Sway starts at zero when the bloom ends, so the motion has no jump.
	st := math.Max(0, t-bloomTime)
	sway := math.Sin(st * 1.5)

	full := math.Min(w*0.42, h*0.33)
	R := full * bloom
	restY := full + 2
	headY := h - (h-restY)*grow
	bend := w * 0.06 * sway
	headX := w/2 + bend
	rot := 0.15*sway + 0.04*math.Sin(st*2.3)

	// The bend eases to zero at the ground, where the stem is upright.
	stemX := func(y float64) float64 {
		k := (h - y) / (h - restY)
		return w/2 + bend*k*k
	}
	stemHalf := math.Max(1, full*0.05)

	var sb strings.Builder
	sb.Grow(o.Width * o.Height * 3)
	for row := range o.Height {
		if row > 0 {
			sb.WriteByte('\n')
		}
		y := float64(row)*2 + 1
		last := -1
		for col := range o.Width {
			x := float64(col) + 0.5
			light, colors := head(x-headX, y-headY, R, rot, pal)
			if colors == nil && y >= headY {
				light, colors = stem(x-stemX(y), stemHalf)
			}
			if colors == nil {
				for i, side := range []float64{-1, 1} {
					ly := h - (h-restY)*(0.22+0.13*float64(i))
					if ly < headY {
						continue
					}
					size := full * 0.75 * ease((h-headY)/(h-restY)*2-1)
					angle := 0.5 + 0.08*math.Sin(st*2+float64(i))
					light, colors = leaf((x-stemX(ly))*side, ly-y, size, angle)
					if colors != nil {
						break
					}
				}
			}
			if colors == nil {
				sb.WriteByte(' ')
				continue
			}
			if c := pick(colors, light); c != last {
				sb.WriteString("\x1b[38;5;")
				sb.WriteString(strconv.Itoa(c))
				sb.WriteByte('m')
				last = c
			}
			// Skip the blank end of the ramp so shapes have no holes.
			sb.WriteByte(ramp[1+int(clamp(light)*float64(len(ramp)-2)+0.5)])
		}
		if last != -1 {
			sb.WriteString("\x1b[0m")
		}
	}
	return sb.String()
}

// head shades a point relative to the flower's center. Nil colors mean a miss.
func head(dx, dy, R, rot float64, pal palette) (float64, []int) {
	r := math.Hypot(dx, dy)
	if R < 1 || r > R {
		return 0, nil
	}
	theta := math.Atan2(dy, dx) - rot
	if disc := R * 0.24; r < disc {
		seeds := 0.5 + 0.5*math.Sin(r*2.4+theta*5)
		return (1-0.5*r/disc)*0.6 + 0.4*seeds, pal.center
	}
	if light, ok := petals(r, theta, R*0.86); ok {
		return light, pal.petal
	}
	if light, ok := petals(r, theta+math.Pi/8, R); ok {
		return light * 0.5, pal.petal
	}
	return 0, nil
}

// petals shades one ring of eight petals bounded by a polar rose.
func petals(r, theta, R float64) (float64, bool) {
	across := math.Abs(math.Cos(4 * theta)) // 1 on a petal's midline, 0 between petals
	edge := R * (0.42 + 0.58*math.Pow(across, 0.55))
	if r > edge {
		return 0, false
	}
	p := r / edge
	return (0.3 + 0.7*r/R) * (0.35 + 0.65*across) * (1 - 0.45*math.Pow(p, 8)), true
}

func stem(dx, half float64) (float64, []int) {
	if math.Abs(dx) > half {
		return 0, nil
	}
	return 0.6 - 0.3*dx/half, greens
}

// leaf shades a leaf that starts at the origin and points right and up.
func leaf(dx, up, size, angle float64) (float64, []int) {
	if size < 1 {
		return 0, nil
	}
	sin, cos := math.Sincos(angle)
	u := (dx*cos + up*sin) / size
	v := (up*cos - dx*sin) / size
	if u < 0 || u > 1 {
		return 0, nil
	}
	half := 0.2 * math.Sin(math.Pi*math.Pow(u, 0.8))
	if math.Abs(v) > half {
		return 0, nil
	}
	if math.Abs(v) < 0.025 {
		return 0.95, greens // midrib
	}
	return 0.3 + 0.35*u, greens
}

func pick(colors []int, light float64) int {
	return colors[int(clamp(light)*float64(len(colors)-1)+0.5)]
}

func clamp(v float64) float64 { return math.Max(0, math.Min(1, v)) }

func ease(v float64) float64 {
	v = clamp(v)
	return v * v * (3 - 2*v)
}
