package native

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"hello-mygo/greeting"
	"hello-mygo/hello"
)

// fixedClock pins the hour so the view can be checked at one.
type fixedClock time.Time

func (c fixedClock) Now() time.Time { return time.Time(c) }

func newTestApp(hour int) *App {
	svc := hello.New(fixedClock(time.Date(2026, 12, 13, hour, 30, 0, 0, time.UTC)))
	return New(svc)
}

// The view runs without a window: the tester types, clicks and reads the
// text the way a person would, over the real use cases.
func TestView(t *testing.T) {
	a := newTestApp(20)
	tt := ui.NewTester(a.View, 1120, 760)
	if !tt.HasText("Hello, world.") {
		t.Fatalf("the headline is not on screen: %q", tt.Texts())
	}
	if !tt.HasText("Good evening, world") {
		t.Errorf("the greeting is not on screen: %q", tt.Texts())
	}

	a.name.Set("Sabry")
	if !tt.HasText("Good evening, Sabry") {
		t.Errorf("the greeting did not follow the name: %q", tt.Texts())
	}

	if err := tt.Click("Say hello"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("1 hello said") {
		t.Errorf("the count is not on screen after a click: %q", tt.Texts())
	}
	if len(a.parts) == 0 {
		t.Error("no confetti after the click")
	}

	a.lang.Set(1) // العربية
	if !tt.HasText("مساء الخير، Sabry") {
		t.Errorf("the greeting did not follow the language: %q", tt.Texts())
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once, outside any binding, at %v", u)
	}
}

// The languages the window offers and the languages the domain knows are the
// same list: a new language must not be addable on one side only.
func TestLanguagesMatchTheDomain(t *testing.T) {
	if len(languages) != len(greeting.All) {
		t.Fatalf("the window offers %d languages, the domain knows %d", len(languages), len(greeting.All))
	}
	for i, l := range languages {
		if l.lang != greeting.All[i] {
			t.Errorf("language %d is %q in the window and %q in the domain", i, l.lang, greeting.All[i])
		}
		if l.label == "" {
			t.Errorf("language %q has no label", l.lang)
		}
	}
}
