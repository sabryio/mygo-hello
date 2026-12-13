package hello

import (
	"testing"
	"time"

	"hello-mygo/greeting"
)

// fixedClock is the seam: the use cases read the hour from it, so a test
// drives them at any hour it likes, with no window and no real clock.
type fixedClock time.Time

func (c fixedClock) Now() time.Time { return time.Time(c) }

func at(hour int) Clock {
	return fixedClock(time.Date(2026, 12, 13, hour, 30, 0, 0, time.UTC))
}

// The use case runs with nothing but a clock: no window, no toolkit, no
// rendering. That is what makes the seam real rather than described.
func TestGreetNeedsNoWindow(t *testing.T) {
	svc := New(at(20))
	g := svc.Greet("Sabry", greeting.English)
	if g.Text != "Good evening, Sabry" {
		t.Errorf("Text = %q, want %q", g.Text, "Good evening, Sabry")
	}
	if g.Said != 0 {
		t.Errorf("Said = %d before any hello, want 0", g.Said)
	}
	if g.Direction != "ltr" {
		t.Errorf("Direction = %q for English, want ltr", g.Direction)
	}
	if got := g.At.Hour(); got != 20 {
		t.Errorf("At.Hour() = %d, want the clock's 20", got)
	}

	ar := New(at(20)).Greet("Sabry", greeting.Arabic)
	if ar.Text != "مساء الخير، Sabry" || ar.Direction != "rtl" {
		t.Errorf("Arabic = %q dir %q, want the Arabic evening greeting, rtl", ar.Text, ar.Direction)
	}
}

// The service owns the count, so every caller sees the same one.
func TestSayHelloCounts(t *testing.T) {
	svc := New(at(9))
	if g := svc.SayHello("Sabry", greeting.English); g.Said != 1 || g.Text != "Good morning, Sabry" {
		t.Fatalf("first hello = %d %q, want 1 and the morning greeting", g.Said, g.Text)
	}
	if g := svc.SayHello("", greeting.French); g.Said != 2 || g.Name != "world" {
		t.Fatalf("second hello = %d %q, want 2 and the world", g.Said, g.Name)
	}
	if g := svc.Greet("Sabry", greeting.English); g.Said != 2 {
		t.Errorf("Greet after two hellos = %d, want 2", g.Said)
	}
}

// Facts answers about the process, without the framework being involved.
func TestFacts(t *testing.T) {
	f := New(at(9)).Facts()
	if f.GoVersion == "" || f.OS == "" || f.Arch == "" || f.Pid == 0 {
		t.Errorf("Facts = %+v, want a version, an os, an arch and a pid", f)
	}
	if f.Goroutines < 1 {
		t.Errorf("Goroutines = %d, want at least 1", f.Goroutines)
	}
}
