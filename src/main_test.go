package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// The greeting is a plain function of the hour, the language and the name,
// so it is checked at hours the test chooses rather than at the one it runs.
func TestGreetingFor(t *testing.T) {
	evening := time.Date(2026, 12, 13, 20, 0, 0, 0, time.UTC)
	morning := time.Date(2026, 12, 13, 8, 0, 0, 0, time.UTC)

	cases := []struct {
		lang int
		name string
		at   time.Time
		want string
	}{
		{0, "Sabry", evening, "Good evening, Sabry"},
		{0, "", evening, "Good evening, world"},
		{0, "  Sabry  ", morning, "Good morning, Sabry"},
		{1, "Sabry", evening, "مساء الخير، Sabry"},
		{1, "Sabry", morning, "صباح الخير، Sabry"},
		{2, "Sabry", evening, "Bonsoir, Sabry"},
		{2, "Sabry", morning, "Bonjour, Sabry"},
		{3, "Sabry", evening, "こんばんは、Sabry"},
	}
	for _, c := range cases {
		if got := greetingFor(c.lang, c.name, c.at); got != c.want {
			t.Errorf("greetingFor(%d, %q, %s) = %q, want %q", c.lang, c.name, c.at.Format(time.Kitchen), got, c.want)
		}
	}
}

// The view runs without a window, as a user would drive it: the greeting
// follows the name, and the button counts the hello and throws confetti.
func TestView(t *testing.T) {
	a := newApp()
	tt := ui.NewTester(a.view, winW, winH)
	if !tt.HasText("Hello, world.") {
		t.Fatalf("the headline is not on screen: %q", tt.Texts())
	}

	a.name.Set("Sabry")
	if want := greetingFor(0, "Sabry", time.Now().In(cairo)); !tt.HasText(want) {
		t.Errorf("greeting %q is not on screen after typing a name: %q", want, tt.Texts())
	}

	if err := tt.Click("Say hello"); err != nil {
		t.Fatal(err)
	}
	if a.said.Peek() != 1 {
		t.Errorf("said %d after one click, want 1", a.said.Peek())
	}
	if len(a.parts) == 0 {
		t.Error("no confetti after the click")
	}
	if !tt.HasText("1 hello said") {
		t.Errorf("the count is not on screen: %q", tt.Texts())
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once, outside any binding, at %v", u)
	}
}
