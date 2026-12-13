package native

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// particle is a piece of confetti: a rectangle or a dot thrown from the
// middle of the window, falling and fading.
type particle struct {
	x, y, vx, vy, rot, spin, size, life, ttl float32
	c                                        s.Color
	round                                    bool
}

// throw adds n pieces of confetti at the middle of the window.
func (a *App) throw(n int) {
	cx, cy := a.last.X+a.last.W/2, a.last.Y+a.last.H*0.46
	colors := []s.Color{
		s.Hex("#8b9dff"), s.Hex("#c084fc"), s.Hex("#5eead4"),
		s.Hex("#fbbf24"), s.Hex("#fb7185"), s.Hex("#f2f5ff"),
	}
	for i := 0; i < n; i++ {
		ang := a.rng.Float64() * math.Pi * 2
		speed := 170 + a.rng.Float64()*690
		ttl := 1.6 + float32(a.rng.Float64())*1.6
		a.parts = append(a.parts, particle{
			x:     cx + float32(a.rng.Float64()*60-30),
			y:     cy + float32(a.rng.Float64()*40-20),
			vx:    float32(math.Cos(ang)) * float32(speed),
			vy:    float32(math.Sin(ang))*float32(speed) - 220,
			rot:   float32(a.rng.Float64() * math.Pi),
			spin:  float32(a.rng.Float64()*10 - 5),
			size:  6 + float32(a.rng.Float64())*11,
			life:  ttl,
			ttl:   ttl,
			c:     colors[a.rng.IntN(len(colors))],
			round: a.rng.Float64() < 0.28,
		})
	}
	if len(a.parts) > 1400 {
		a.parts = a.parts[len(a.parts)-1400:]
	}
}

// step moves the confetti forward by dt seconds.
func (a *App) step(dt float32) {
	if len(a.parts) == 0 {
		return
	}
	live := a.parts[:0]
	for _, p := range a.parts {
		p.vy += 900 * dt
		p.vx *= 1 - 0.9*dt
		p.x += p.vx * dt
		p.y += p.vy * dt
		p.rot += p.spin * dt
		p.life -= dt
		if p.life > 0 && p.y < a.last.Y+a.last.H+80 {
			live = append(live, p)
		}
	}
	a.parts = live
	a.frame.Update(func(n int) int { return n + 1 })
}

// drawConfetti paints the pieces thrown by the button, over the content.
func (a *App) drawConfetti(p *ui.Painter, r ui.Rect) {
	for _, pt := range a.parts {
		alpha := pt.life / pt.ttl
		if alpha > 1 {
			alpha = 1
		}
		c := pt.c.Alpha(alpha * 0.92)
		if pt.round {
			var circle ui.Path
			circle.Circle(pt.x, pt.y, pt.size*0.42)
			p.FillPath(&circle, c)
			continue
		}
		hw, hh := pt.size*0.5, pt.size*0.26
		cos, sin := float32(math.Cos(float64(pt.rot))), float32(math.Sin(float64(pt.rot)))
		corner := func(dx, dy float32) (float32, float32) {
			return pt.x + cos*dx - sin*dy, pt.y + sin*dx + cos*dy
		}
		var path ui.Path
		x0, y0 := corner(-hw, -hh)
		path.MoveTo(x0, y0)
		for _, d := range [][2]float32{{hw, -hh}, {hw, hh}, {-hw, hh}} {
			x, y := corner(d[0], d[1])
			path.LineTo(x, y)
		}
		path.Close()
		p.FillPath(&path, c)
	}
}
