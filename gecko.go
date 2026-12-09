package main

import (
	"math"
	"math/rand/v2"
)

// drawGecko draws a Northland green gecko (Naultinus grayii) from above, curled
// asleep like a koru: a big round head, a plump body and a tail that winds in to
// a pale tip. Stubby legs end in round toe pads. Vivid green, with pale blotches
// in pairs either side of the spine, each edged gold or dark green. Each login
// changes the blotches, the curl and which way it turns.
//
// Markings from the Phil Bendle Collection (CitSciHub) and Wikipedia's Northland
// green gecko page.
func drawGecko(r *rand.Rand) []string {
	const w, h = 40, 34
	p := newPixels(w, h)
	const (
		edge  = "#2f6e24"
		body  = "#5fb83a"
		shine = "#8fd45a"
		tip   = "#d6ecaa" // tail tip, pale like the koru's new growth
		eye   = "#e0b23a"
		pupil = "#141410"
	)
	cx, cy := 20.0, 17.0
	turns := 1.05 + r.Float64()*0.15
	th0 := r.Float64() * 2 * math.Pi
	// pos walks from the head (s=0) round and in to the tail tip (s=1)
	pos := func(s float64) (float64, float64) {
		rad := 2.4 + 10.0*math.Pow(1-s, 1.2)
		a := th0 + s*turns*2*math.Pi
		return cx + rad*math.Cos(a)*1.05, cy + rad*math.Sin(a)
	}
	frame := func(s float64) (fx, fy, nx, ny float64) { // forward (to the head) and the normal
		x0, y0 := pos(s - 0.005)
		x1, y1 := pos(s + 0.005)
		l := math.Hypot(x0-x1, y0-y1)
		fx, fy = (x0-x1)/l, (y0-y1)/l
		return fx, fy, -fy, fx
	}
	thick := func(s float64) float64 {
		switch {
		case s < 0.1:
			return 2.4
		case s < 0.42:
			return 2.4 + 0.7*math.Sin((s-0.1)/0.32*math.Pi)
		default:
			return 2.4 - 1.6*(s-0.42)/0.58
		}
	}
	colour := func(s float64) string {
		if s < 0.5 {
			return body
		}
		return mix(body, tip, (s-0.5)/0.5)
	}
	// ribbon draws s from a down to b in three passes: dark rim, fill, then a
	// sheen along the spine. Passes, not steps, so no rim covers a fill.
	ribbon := func(a, b float64) {
		for pass := 0; pass < 3; pass++ {
			for s := a; s >= b; s -= 0.004 {
				x, y := pos(s)
				t := thick(s)
				switch {
				case pass == 0:
					p.disc(x, y, t, edge)
				case pass == 1:
					p.disc(x-0.15, y-0.15, max(0.35, t-0.75), colour(s))
				case s < 0.55:
					p.disc(x-0.4, y-0.4, max(0.4, t*0.3), mix(shine, colour(s), s/0.55))
				}
			}
		}
	}
	// stubby leg: out from the body, a little forward, toes fanned in round pads
	leg := func(s, side float64) {
		x, y := pos(s)
		fx, fy, nx, ny := frame(s)
		t := thick(s)
		lx, ly := x+side*nx*(t+2.4)+fx*1.0, y+side*ny*(t+2.4)+fy*1.0
		for pass, rr := range []float64{1.3, 0.6} {
			col := []string{edge, body}[pass]
			for u := 0.0; u <= 1; u += 0.1 {
				p.disc(x+(lx-x)*u, y+(ly-y)*u, rr, col)
			}
			for _, k := range []float64{-1, 0, 1} { // three toes, each a round pad
				dx := side*nx*1.3 + fx*k*1.3
				dy := side*ny*1.3 + fy*k*1.3
				p.disc(lx+dx, ly+dy, rr*0.85, col)
			}
		}
	}

	ribbon(1, 0.4)                            // tail first, so the body lies over it
	for _, s := range []float64{0.17, 0.38} { // the outer legs; the inner ones are tucked in
		x, y := pos(s)
		_, _, nx, ny := frame(s)
		if nx*(x-cx)+ny*(y-cy) > 0 {
			leg(s, 1)
		} else {
			leg(s, -1)
		}
	}
	ribbon(0.42, 0.05)

	// blotches in pairs either side of the spine, down the body and tail base
	pale := []string{"#f4f1e2", "#ece59a", "#cdd3c8"}[r.IntN(3)]
	rim := []string{"#d9a830", edge}[r.IntN(2)]
	n := 3 + r.IntN(3)
	for i := 0; i < n; i++ {
		s := 0.16 + (float64(i)+0.3+r.Float64()*0.4)/float64(n)*0.4
		x, y := pos(s)
		_, _, nx, ny := frame(s)
		off := thick(s) * 0.5
		for _, side := range []float64{-1, 1} {
			bx, by := x+side*nx*off, y+side*ny*off
			p.disc(bx, by, 0.9, rim)
			p.set(int(bx), int(by), pale)
		}
	}

	// head: round skull, short blunt snout, and two big eyes on its edges
	hx, hy := pos(0.03)
	fx, fy, nx, ny := frame(0.03)
	p.disc(hx, hy, 4.2, edge)
	p.disc(hx+fx*2.6, hy+fy*2.6, 3.0, edge)
	p.disc(hx-0.15, hy-0.15, 3.4, body)
	p.disc(hx+fx*2.6-0.15, hy+fy*2.6-0.15, 2.2, body)
	p.disc(hx-fx*0.8-0.5, hy-fy*0.8-0.5, 1.2, shine)
	for _, side := range []float64{-1, 1} {
		ex, ey := hx+fx*1.2+side*nx*2.4, hy+fy*1.2+side*ny*2.4
		p.disc(ex, ey, 1.6, edge)
		p.disc(ex, ey, 1.1, eye)
		p.set(int(ex), int(ey), pupil)
	}

	if r.IntN(2) == 0 { // curl the other way
		for _, row := range p.c {
			for i, j := 0, len(row)-1; i < j; i, j = i+1, j-1 {
				row[i], row[j] = row[j], row[i]
			}
		}
	}
	return p.render()
}
