package native

import (
	"log"
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// star is a fixed point of the sky that breathes, each at its own pace.
type star struct {
	x, y, radius, phase, speed, glow float32
}

// drawSky shows the night sky: the aurora, painted once into an image, and
// the stars over it, breathing at their own pace.
func (a *App) drawSky(p *ui.Painter, r ui.Rect) {
	started := time.Now()
	a.last = r
	w, h := int(math.Round(float64(r.W))), int(math.Round(float64(r.H)))
	if a.sky == nil || a.skySize != [2]int{w, h} {
		a.sky = ui.NewCanvas(w, h)
		a.skySize = [2]int{w, h}
		a.sky.Draw(p, func(cp *ui.Painter) { paintNight(cp, ui.Rect{W: r.W, H: r.H}) })
	}
	p.Image(a.sky.Bitmap(), r, ui.FillBox)

	ph := a.phase.Peek()
	for _, st := range a.stars {
		alpha := 0.20 + 0.62*st.glow*float32(0.5+0.5*math.Sin(ph*float64(st.speed)+float64(st.phase)))
		c := s.RGBA(255, 255, 255, float32(alpha))
		x, y := r.X+st.x*r.W, r.Y+st.y*r.H
		var dot ui.Path
		dot.Circle(x, y, st.radius)
		p.FillPath(&dot, c)
	}

	a.painted += time.Since(started)
	a.frames++
	if time.Since(a.lastLog) > time.Second {
		if a.frames > 0 {
			log.Printf("paint: %.2f ms/frame over %d frames/s, %d confetti",
				float64(a.painted.Microseconds())/float64(a.frames)/1000, a.frames, len(a.parts))
		}
		a.frames, a.painted, a.lastLog = 0, 0, time.Now()
	}
}

// paintNight is the part of the sky that never moves: the night gradient,
// three aurora glows and a vignette, painted once into the sky's image.
func paintNight(p *ui.Painter, r ui.Rect) {
	p.Fill(r, s.Hex("#05060f"), 0)
	p.FillGradient(r, ui.LinearGradient{Angle: 160, Oklab: true, Stops: []ui.GradientStop{
		{Color: s.Hex("#0a1030"), At: 0},
		{Color: s.Hex("#170b33"), At: 0.52},
		{Color: s.Hex("#04050d"), At: 1},
	}}, 0)

	glows := []struct {
		x, y, radius float32
		c            s.Color
	}{
		{0.20, 0.16, 620, s.Hex("#4f46e5")},
		{0.82, 0.24, 560, s.Hex("#a855f7")},
		{0.52, 0.95, 600, s.Hex("#0e9fb7")},
	}
	for _, g := range glows {
		p.FillRadialGradient(r, ui.RadialGradient{
			Center: ui.Point{X: g.x, Y: g.y},
			Radius: g.radius,
			Stops: []ui.GradientStop{
				{Color: g.c.Alpha(0.40), At: 0},
				{Color: g.c.Alpha(0.13), At: 0.45},
				{Color: g.c.Alpha(0), At: 1},
			},
		}, 0)
	}

	// A halo behind the headline, and a vignette that keeps the corners
	// dark.
	p.FillRadialGradient(r, ui.RadialGradient{
		Center: ui.Point{X: 0.5, Y: 0.46},
		Radius: 420,
		Stops: []ui.GradientStop{
			{Color: s.Hex("#c3cdff").Alpha(0.13), At: 0},
			{Color: s.Hex("#c3cdff").Alpha(0), At: 1},
		},
	}, 0)
	p.FillRadialGradient(r, ui.RadialGradient{
		Center: ui.Point{X: 0.5, Y: 0.5},
		Radius: float32(math.Max(float64(r.W), float64(r.H))) * 0.80,
		Stops: []ui.GradientStop{
			{Color: s.RGBA(0, 0, 0, 0), At: 0.42},
			{Color: s.RGBA(0, 0, 0, 0.58), At: 1},
		},
	}, 0)
}
