// Hello, MyGo is a native MyGo window: the whole interface is drawn by
// MyGo from Go, with no HTML and no webview. A night sky with an aurora
// and slow stars sits behind the greeting, the greeting follows the name
// typed in the field and the language chosen, the clock reads Cairo time,
// and the button throws confetti the toolkit paints itself.
package main

import (
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"runtime"
	"runtime/debug"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	winW, winH = 1120, 760
	starCount  = 150
)

// cairo is the clock the window shows, whatever the machine's own zone is.
var cairo = func() *time.Location {
	loc, err := time.LoadLocation("Africa/Cairo")
	if err != nil {
		return time.Local
	}
	return loc
}()

var (
	ink      = s.Hex("#f2f5ff")
	inkMuted = s.RGBA(226, 232, 255, 0.60)
	hairline = s.RGBA(255, 255, 255, 0.13)
	glass    = s.RGBA(255, 255, 255, 0.055)
	glassTop = s.RGBA(255, 255, 255, 0.10)
)

// particle is a piece of confetti: a rectangle or a dot thrown from the
// middle of the window, falling and fading.
type particle struct {
	x, y, vx, vy, rot, spin, size, life, ttl float32
	c                                        s.Color
	round                                    bool
}

// star is a fixed point of the sky that breathes, each at its own pace.
type star struct {
	x, y, radius, phase, speed, glow float32
}

type app struct {
	name  *ui.Signal[string]
	lang  *ui.Signal[int]
	clock *ui.Signal[string]
	phase *ui.Signal[float64]
	frame *ui.Signal[int]
	said  *ui.Signal[int]

	bg ui.Element

	// sky holds what never moves: the night gradient, the aurora, the
	// vignette. It is painted once and shown as an image every frame,
	// which is what keeps the animation cheap.
	sky     *ui.Canvas
	skySize [2]int

	stars []star
	parts []particle
	rng   *rand.Rand

	// last is the window's size at the last paint, so a burst thrown by a
	// click starts where the window is.
	last ui.Rect
	// paint stats, logged once a second: what a second of frames costs.
	frames  int
	painted time.Duration
	lastLog time.Time
}

func newApp() *app {
	a := &app{
		name:  ui.NewSignal(""),
		lang:  ui.NewSignal(0),
		clock: ui.NewSignal(""),
		phase: ui.NewSignal(0.0),
		frame: ui.NewSignal(0),
		said:  ui.NewSignal(0),
		rng:   rand.New(rand.NewPCG(0x5eed, 0x1)),
	}
	for i := 0; i < starCount; i++ {
		a.stars = append(a.stars, star{
			x:      float32(a.rng.Float64()),
			y:      float32(a.rng.Float64()),
			radius: 0.5 + float32(a.rng.Float64())*1.4,
			phase:  float32(a.rng.Float64() * math.Pi * 2),
			speed:  0.25 + float32(a.rng.Float64())*0.85,
			glow:   0.25 + float32(a.rng.Float64())*0.75,
		})
	}
	return a
}

// theme is the window's dark theme, in the app's violet.
func theme() *ui.Theme {
	t := ui.DarkTheme()
	t.Accent = s.Hex("#7c5cff")
	t.AccentHover = s.Hex("#8f74ff")
	t.AccentPressed = s.Hex("#6a4bf0")
	t.AccentText = s.Hex("#ffffff")
	t.Focus = s.Hex("#a78bfa")
	t.FontSize = 14
	return t
}

var (
	page = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Padding(40, 52), s.Gap(0))

	kicker    = s.Of(s.FontSize(11.5), s.FontWeight(s.Semibold), s.LetterSpacing(1.7), s.TextColor(inkMuted))
	clockFace = s.Of(s.FontSize(13), s.FontWeight(s.Medium), s.LetterSpacing(0.8), s.TextColor(inkMuted))

	headline = s.Of(s.FontSize(88), s.FontWeight(s.Black), s.LineHeight(1.02), s.LetterSpacing(-2.8), s.TextColor(ink),
		ui.TextShadow(0, 16, 48, s.RGBA(0, 0, 0, 0.5)))

	greeting = s.Of(s.FontSize(28), s.FontWeight(s.Medium), s.LineHeight(1.25), s.TextColor(s.RGBA(240, 244, 255, 0.93)))

	caption = s.Of(s.FontSize(13), s.FontWeight(s.Regular), s.LineHeight(1.55), s.TextColor(inkMuted))

	card = s.Of(s.Direction(s.Horizontal), s.Gap(10), s.Padding(12), s.Radius(18), s.Background(glass),
		s.BorderWidth(1), s.BorderColor(glassTop),
		s.Shadow(s.BoxShadow{Y: 20, Blur: 50, Color: s.RGBA(0, 0, 0, 0.38)},
			s.BoxShadow{Y: 1, Color: s.RGBA(255, 255, 255, 0.10), Inset: true}))

	chip = s.Of(s.Padding(7, 12), s.Radius(999), s.Background(s.RGBA(255, 255, 255, 0.035)),
		s.BorderWidth(1), s.BorderColor(s.RGBA(255, 255, 255, 0.09)),
		s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(s.RGBA(232, 238, 255, 0.72)))

	dot = s.Of(s.Width(7), s.Height(7), s.Radius(4), s.Background(s.Hex("#5eead4")),
		s.Shadow(s.BoxShadow{Blur: 12, Spread: 2, Color: s.RGBA(94, 234, 212, 0.7)}))

	field = s.Of(s.Width(330), s.Height(38), s.Radius(11), s.FontSize(14.5), s.TextColor(ink),
		s.Background(s.RGBA(255, 255, 255, 0.07)), s.BorderWidth(1), s.BorderColor(s.RGBA(255, 255, 255, 0.14)))

	helloButton = s.Of(s.Height(38), s.Padding(0, 24), s.Radius(11), s.FontSize(14.5), s.FontWeight(s.Semibold),
		s.Cursor(s.CursorPointer))

	footerNote = s.Of(s.FontSize(12), s.FontWeight(s.Medium), s.LetterSpacing(0.3), s.TextColor(s.RGBA(226, 232, 255, 0.42)))
)

// greetingFor is the line under the headline: the hour's greeting in the
// language chosen, with the name typed, or the world's when none is.
func greetingFor(lang int, name string, at time.Time) string {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "world"
	}
	h := at.Hour()
	switch lang {
	case 1: // العربية
		if h < 12 {
			return "صباح الخير، " + name
		}
		if h < 17 {
			return "طاب يومك، " + name
		}
		return "مساء الخير، " + name
	case 2: // Français
		if h < 12 {
			return "Bonjour, " + name
		}
		if h < 18 {
			return "Bon après-midi, " + name
		}
		return "Bonsoir, " + name
	case 3: // 日本語
		if h < 11 {
			return "おはようございます、" + name
		}
		if h < 18 {
			return "こんにちは、" + name
		}
		return "こんばんは、" + name
	}
	if h < 5 {
		return "Hello, " + name + ". It's late."
	}
	if h < 12 {
		return "Good morning, " + name
	}
	if h < 17 {
		return "Good afternoon, " + name
	}
	return "Good evening, " + name
}

// mygoVersion is the version of the framework the binary was built with,
// read from the build's own dependencies.
func mygoVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "MyGo"
	}
	for _, d := range info.Deps {
		if d.Path == "github.com/egoist/mygo" {
			return "MyGo " + strings.TrimPrefix(d.Version, "v")
		}
	}
	return "MyGo"
}

func (a *app) view() {
	// One frame loop drives everything that moves: the stars, the confetti
	// and the clock's seconds.
	ui.OnFrame(func(f ui.Frame) bool {
		dt := float32(f.Delta.Seconds())
		if dt > 0.1 {
			dt = 0.1
		}
		a.phase.Update(func(p float64) float64 { return p + f.Delta.Seconds() })
		a.step(dt)
		if now := f.Now.In(cairo).Format("15:04:05"); now != a.clock.Peek() {
			a.clock.Set(now)
		}
		return true
	})
	// The sky paints what the loop changes; a repaint per frame is all it
	// needs, with no binding and no layout.
	ui.Effect(func() {
		a.phase.Get()
		a.frame.Get()
		a.bg.Repaint()
	})

	ui.Themed(theme()).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Transparent)).Children(func() {
		ui.Box().Ref(&a.bg).Style(s.Width(s.Fill), s.Height(s.Fill)).
			Draw(a.drawSky).
			DrawOver(a.drawConfetti).
			Children(func() {
				ui.Column().Style(page).Children(func() {
					a.topBar()
					ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						a.hero()
					})
					a.footer()
				})
			})
	})
}

// topBar is the window's header: what this window is, and the time in
// Cairo.
func (a *app) topBar() {
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Auto), s.Gap(10), s.Align(s.Center)).Children(func() {
		ui.Box().Style(dot)
		ui.Text("NATIVE UI · NO WEBVIEW").Style(kicker)
		ui.Spacer()
		ui.Text(func() string { return a.clock.Get() + " CAIRO" }).Style(clockFace)
	})
}

// footer names what drew the window, quietly.
func (a *app) footer() {
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Auto), s.Align(s.Center), s.Gap(10)).Children(func() {
		ui.Text(mygoVersion()).Style(footerNote)
		ui.Text("native renderer").Style(footerNote)
		ui.Spacer()
		ui.Text(runtime.Version() + " · " + runtime.GOOS + "/" + runtime.GOARCH).Style(footerNote)
	})
}

// hero is the middle of the window: the greeting, the field that changes
// it, and the facts the Go side put on screen.
func (a *app) hero() {
	ui.Column().Style(s.Gap(18), s.Align(s.Center), s.MaxWidth(780), s.Padding(0, 0, 24, 0)).Children(func() {
		ui.Text("Hello, world.").Style(headline)
		ui.Text(func() string {
			return greetingFor(a.lang.Get(), a.name.Get(), time.Now().In(cairo))
		}).Style(greeting)

		ui.Row().Style(card, s.MarginTop(8)).Children(func() {
			ui.TextInput(a.name).Placeholder("Type your name").Label("Your name").Style(field)
			ui.PrimaryButton("Say hello").Style(helloButton).OnClick(func() { a.sayHello() })
		})

		ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Justify(s.Center), s.MarginTop(6)).Children(func() {
			ui.Segmented(a.lang, "English", "العربية", "Français", "日本語").Label("Language")
		})

		ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Justify(s.Center), s.MarginTop(2)).Children(func() {
			ui.Text(runtime.Version()).Style(chip)
			ui.Text(mygoVersion()).Style(chip)
			ui.Text("cairo + gtk4").Style(chip)
			ui.Show(func() bool { return a.said.Get() > 0 }, func() {
				ui.Text(func() string {
					n := a.said.Get()
					return fmt.Sprintf("%d hello%s said", n, plural(n))
				}).Style(chip)
			})
		})

		ui.Row().Style(s.Width(420), s.Height(1), s.Background(hairline), s.MarginTop(16))
		ui.Text("Every pixel here is drawn by MyGo from Go: the sky, the stars, the confetti, the text.").
			Style(caption, s.TextAlign(s.Center), s.MaxWidth(560))
	})
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

// sayHello throws the confetti and tells the window what happened.
func (a *app) sayHello() {
	a.said.Update(func(n int) int { return n + 1 })
	a.throw(170)
	name := strings.TrimSpace(a.name.Peek())
	if name == "" {
		name = "world"
	}
	if c := ui.Current(); c != nil {
		c.Toast("Hello, " + name + "!")
	}
}

// throw adds n pieces of confetti at the middle of the window.
func (a *app) throw(n int) {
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
func (a *app) step(dt float32) {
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

// drawSky shows the night sky: the aurora, painted once into an image, and
// the stars over it, breathing at their own pace.
func (a *app) drawSky(p *ui.Painter, r ui.Rect) {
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
		a := 0.20 + 0.62*st.glow*float32(0.5+0.5*math.Sin(ph*float64(st.speed)+float64(st.phase)))
		c := s.RGBA(255, 255, 255, float32(a))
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

// drawConfetti paints the pieces thrown by the button, over the content.
func (a *app) drawConfetti(p *ui.Painter, r ui.Rect) {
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

func main() {
	a := newApp()
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:     "Hello, MyGo",
			Width:     winW,
			Height:    winH,
			MinWidth:  760,
			MinHeight: 560,
			StateKey:  "main",
			Content:   ui.View(a.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
