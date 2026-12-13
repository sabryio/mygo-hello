// Package hello is the application: what the app can do, in terms of the
// domain. It imports the standard library and package greeting, and nothing
// else: no window, no toolkit, no clock of its own.
package hello

import (
	"os"
	"runtime"
	"sync"
	"time"

	"hello-mygo/greeting"
)

// Clock is where the hour comes from. It is the one seam the use cases need
// to be driven by a test: everything else here is a concrete type.
type Clock interface {
	Now() time.Time
}

// Service is the app's use cases: greet, count a hello, and report what it
// runs on. It owns the count; nothing above it has to.
type Service struct {
	clock Clock

	mu   sync.Mutex
	said int
}

// New returns a service reading the hour from clock.
func New(clock Clock) *Service { return &Service{clock: clock} }

// InZone returns a clock that reads the system's time in loc, so the app
// shows one zone whatever the machine's own is.
func InZone(loc *time.Location) Clock { return zoneClock{loc: loc} }

type zoneClock struct{ loc *time.Location }

func (c zoneClock) Now() time.Time { return time.Now().In(c.loc) }

// Greeting is what a greeting looks like at the edge: the domain's words,
// the moment it was said at, and how many hellos have been said. It is
// defined here, on the application side, so a window, a web frontend or a
// test all receive the same shape.
type Greeting struct {
	Text     string
	Name     string
	Language greeting.Language
	// Direction is how the language is written: "rtl" or "ltr".
	Direction string
	// At is the moment it was said at, in the app's own zone. Whoever shows
	// it decides how to format it.
	At   time.Time
	Said int
}

// Facts is what the app can say about the process it runs in.
type Facts struct {
	GoVersion  string
	OS         string
	Arch       string
	Goroutines int
	Pid        int
}

// Greet returns the greeting for name in lang at the current hour.
func (s *Service) Greet(name string, lang greeting.Language) Greeting {
	return s.greeting(name, lang)
}

// SayHello counts a hello and returns the greeting that goes with it.
func (s *Service) SayHello(name string, lang greeting.Language) Greeting {
	s.mu.Lock()
	s.said++
	s.mu.Unlock()
	return s.greeting(name, lang)
}

// Now is the current time in the app's zone, for whoever shows a clock.
func (s *Service) Now() time.Time { return s.clock.Now() }

// Facts returns what the process runs on.
func (s *Service) Facts() Facts {
	return Facts{
		GoVersion:  runtime.Version(),
		OS:         runtime.GOOS,
		Arch:       runtime.GOARCH,
		Goroutines: runtime.NumGoroutine(),
		Pid:        os.Getpid(),
	}
}

func (s *Service) greeting(name string, lang greeting.Language) Greeting {
	now := s.clock.Now()
	g := greeting.Compose(lang, name, now)
	s.mu.Lock()
	said := s.said
	s.mu.Unlock()
	return Greeting{
		Text:      g.Text,
		Name:      g.Name,
		Language:  g.Language,
		Direction: g.Language.Direction(),
		At:        now,
		Said:      said,
	}
}
