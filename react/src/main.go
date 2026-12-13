package main

import (
	"embed"
	"io/fs"
	"log"
	"os"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
	"time"
	_ "time/tzdata"

	"github.com/egoist/mygo"
)

// cairo is the clock the window shows, whatever the machine's own zone is.
var cairo = func() *time.Location {
	loc, err := time.LoadLocation("Africa/Cairo")
	if err != nil {
		return time.Local
	}
	return loc
}()

// Greeting is what the page shows under the headline. Go decides the words:
// the hour in Cairo, the language, the name, and the direction to lay them
// out in.
type Greeting struct {
	Text      string `json:"text"`      // "Good evening, Sabry"
	Name      string `json:"name"`      // the name as typed, trimmed
	Lang      string `json:"lang"`      // "en", "ar", "fr", "ja"
	Dir       string `json:"dir"`       // "ltr" or "rtl"
	Hour      int    `json:"hour"`      // the hour in Cairo
	CairoTime string `json:"cairoTime"` // "20:31:07"
	CairoDate string `json:"cairoDate"` // "Sun 13 Dec"
	Said      int    `json:"said"`      // how many hellos the button has said
}

// Facts is what the Go side knows about the process and the framework.
type Facts struct {
	GoVersion   string `json:"goVersion"`
	MyGoVersion string `json:"mygoVersion"`
	OS          string `json:"os"`
	Arch        string `json:"arch"`
	Goroutines  int    `json:"goroutines"`
	Pid         int    `json:"pid"`
}

// Tick is pushed to the page every second: the clock the page shows, and
// the number of goroutines, which the page could not know by itself.
type Tick struct {
	CairoTime  string `json:"cairoTime"`
	CairoDate  string `json:"cairoDate"`
	Goroutines int    `json:"goroutines"`
}

// frontend is the built page, embedded so the app is one file: `bun run
// build:web` writes dist, and the binary carries it.
//
//go:embed all:dist
var frontend embed.FS

// Clock is the event the page listens on, once a second.
var Clock = mygo.NewEvent[Tick]("clock")

// Studio is the service the page calls: every exported method becomes a
// typed function in src/mygo.ts.
type Studio struct {
	mu   sync.Mutex
	said int
}

// Greet returns the greeting for name in lang, at this hour in Cairo.
func (s *Studio) Greet(name, lang string) Greeting {
	s.mu.Lock()
	said := s.said
	s.mu.Unlock()
	return greeting(name, lang, said)
}

// SayHello counts a hello and returns the greeting that goes with it.
func (s *Studio) SayHello(name, lang string) Greeting {
	s.mu.Lock()
	s.said++
	said := s.said
	s.mu.Unlock()
	return greeting(name, lang, said)
}

// Facts returns what Go knows about the process the page runs in.
func (s *Studio) Facts() Facts {
	return Facts{
		GoVersion:   runtime.Version(),
		MyGoVersion: mygoVersion(),
		OS:          runtime.GOOS,
		Arch:        runtime.GOARCH,
		Goroutines:  runtime.NumGoroutine(),
		Pid:         os.Getpid(),
	}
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
			return strings.TrimPrefix(d.Version, "v")
		}
	}
	return "MyGo"
}

// greeting is the line under the headline, in the language chosen.
func greeting(name, lang string, said int) Greeting {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "world"
	}
	now := time.Now().In(cairo)
	h := now.Hour()

	var text, dir string
	switch lang {
	case "ar":
		dir = "rtl"
		switch {
		case h < 12:
			text = "صباح الخير، " + name
		case h < 17:
			text = "طاب يومك، " + name
		default:
			text = "مساء الخير، " + name
		}
	case "fr":
		dir = "ltr"
		switch {
		case h < 12:
			text = "Bonjour, " + name
		case h < 18:
			text = "Bon après-midi, " + name
		default:
			text = "Bonsoir, " + name
		}
	case "ja":
		dir = "ltr"
		switch {
		case h < 11:
			text = "おはようございます、" + name
		case h < 18:
			text = "こんにちは、" + name
		default:
			text = "こんばんは、" + name
		}
	default:
		dir = "ltr"
		switch {
		case h < 5:
			text = "Hello, " + name + ". It's late."
		case h < 12:
			text = "Good morning, " + name
		case h < 17:
			text = "Good afternoon, " + name
		default:
			text = "Good evening, " + name
		}
	}

	return Greeting{
		Text:      text,
		Name:      name,
		Lang:      lang,
		Dir:       dir,
		Hour:      h,
		CairoTime: now.Format("15:04:05"),
		CairoDate: now.Format("Mon 2 Jan"),
		Said:      said,
	}
}

func main() {
	if dist, err := fs.Sub(frontend, "dist"); err == nil {
		mygo.SetFrontend(dist)
	}
	mygo.Bind(&Studio{})

	mygo.App.WhenReady(func() {
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:           "Hello, React",
			Width:           1120,
			Height:          760,
			MinWidth:        760,
			MinHeight:       560,
			BackgroundColor: "#05060f",
			StateKey:        "main",
			URL:             "/",
		})
		go func() {
			for range time.Tick(time.Second) {
				now := time.Now().In(cairo)
				err := Clock.Emit(win, Tick{
					CairoTime:  now.Format("15:04:05"),
					CairoDate:  now.Format("Mon 2 Jan"),
					Goroutines: runtime.NumGoroutine(),
				})
				if err != nil {
					return // the window is gone
				}
			}
		}()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
