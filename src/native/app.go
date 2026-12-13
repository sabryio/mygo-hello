package native

import (
	"fmt"
	"math"
	"math/rand/v2"
	"runtime/debug"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"hello-mygo/greeting"
	"hello-mygo/hello"
)

// starCount is how many stars the sky keeps.
const starCount = 150

// languages are the app's languages, in the order the window offers them,
// with the labels it shows. The labels are the view's business, not the
// domain's.
var languages = []struct {
	lang  greeting.Language
	label string
}{
	{greeting.English, "English"},
	{greeting.Arabic, "العربية"},
	{greeting.French, "Français"},
	{greeting.Japanese, "日本語"},
}

// App is the window: the use cases, and the state the window itself keeps
// (what is typed, which language is chosen, how the sky is drawn so far).
type App struct {
	svc *hello.Service

	name     *ui.Signal[string]
	lang     *ui.Signal[int]
	revision *ui.Signal[int]
	clock    *ui.Signal[string]
	phase    *ui.Signal[float64]
	frame    *ui.Signal[int]

	// greeting is what the use cases say, recomputed when the name, the
	// language or the count changes, and read by the view.
	greeting *ui.Memo[hello.Greeting]
	facts    hello.Facts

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

// New returns the window's adapter over the use cases.
func New(svc *hello.Service) *App {
	a := &App{
		svc:      svc,
		name:     ui.NewSignal(""),
		lang:     ui.NewSignal(0),
		revision: ui.NewSignal(0),
		clock:    ui.NewSignal(""),
		phase:    ui.NewSignal(0.0),
		frame:    ui.NewSignal(0),
		rng:      rand.New(rand.NewPCG(0x5eed, 0x1)),
		facts:    svc.Facts(),
	}
	a.greeting = ui.NewMemo(func() hello.Greeting {
		a.revision.Get() // the count is the service's; this says when to ask again
		return svc.Greet(a.name.Get(), languages[a.lang.Get()].lang)
	})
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

// View makes the window's interface. It runs once, as the window opens.
func (a *App) View() {
	// One frame loop drives everything that moves: the stars, the confetti
	// and the clock's seconds.
	ui.OnFrame(func(f ui.Frame) bool {
		dt := float32(f.Delta.Seconds())
		if dt > 0.1 {
			dt = 0.1
		}
		a.phase.Update(func(p float64) float64 { return p + f.Delta.Seconds() })
		a.step(dt)
		if now := a.svc.Now().Format("15:04:05"); now != a.clock.Peek() {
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
func (a *App) topBar() {
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Auto), s.Gap(10), s.Align(s.Center)).Children(func() {
		ui.Box().Style(dot)
		ui.Text("NATIVE UI · NO WEBVIEW").Style(kicker)
		ui.Spacer()
		ui.Text(func() string { return a.clock.Get() + " CAIRO" }).Style(clockFace)
	})
}

// footer names what drew the window, quietly.
func (a *App) footer() {
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Auto), s.Align(s.Center), s.Gap(10)).Children(func() {
		ui.Text(frameworkVersion()).Style(footerNote)
		ui.Text("native renderer").Style(footerNote)
		ui.Spacer()
		ui.Text(a.facts.GoVersion+" · "+a.facts.OS+"/"+a.facts.Arch).Style(footerNote)
	})
}

// hero is the middle of the window: the greeting, the field that changes
// it, and the facts the app put on screen.
func (a *App) hero() {
	ui.Column().Style(s.Gap(18), s.Align(s.Center), s.MaxWidth(780), s.Padding(0, 0, 24, 0)).Children(func() {
		ui.Text("Hello, world.").Style(headline)
		ui.Text(func() string { return a.greeting.Get().Text }).Style(greetingLine)

		ui.Row().Style(card, s.MarginTop(8)).Children(func() {
			ui.TextInput(a.name).Placeholder("Type your name").Label("Your name").Style(field)
			ui.PrimaryButton("Say hello").Style(helloButton).OnClick(func() { a.sayHello() })
		})

		ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Justify(s.Center), s.MarginTop(6)).Children(func() {
			ui.Segmented(a.lang, labels()...).Label("Language")
		})

		ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Justify(s.Center), s.MarginTop(2)).Children(func() {
			ui.Text(a.facts.GoVersion).Style(chip)
			ui.Text(frameworkVersion()).Style(chip)
			ui.Text("cairo + gtk4").Style(chip)
			ui.Show(func() bool { return a.greeting.Get().Said > 0 }, func() {
				ui.Text(func() string {
					n := a.greeting.Get().Said
					return fmt.Sprintf("%d hello%s said", n, plural(n))
				}).Style(chip)
			})
		})

		ui.Row().Style(s.Width(420), s.Height(1), s.Background(hairline), s.MarginTop(16))
		ui.Text("Every pixel here is drawn by MyGo from Go: the sky, the stars, the confetti, the text.").
			Style(caption, s.TextAlign(s.Center), s.MaxWidth(560))
	})
}

// sayHello runs the use case, then does what only a window can do about it:
// throw confetti and say so in a toast.
func (a *App) sayHello() {
	g := a.svc.SayHello(a.name.Peek(), languages[a.lang.Peek()].lang)
	a.revision.Update(func(n int) int { return n + 1 })
	a.throw(170)
	if c := ui.Current(); c != nil {
		c.Toast("Hello, " + g.Name + "!")
	}
}

func labels() []string {
	out := make([]string, len(languages))
	for i, l := range languages {
		out[i] = l.label
	}
	return out
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

// frameworkVersion is the version of the toolkit the binary was built with,
// read from the build's own dependencies. It belongs here, in the adapter:
// the application does not know what draws it.
func frameworkVersion() string {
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
