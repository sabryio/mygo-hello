package greeting

import (
	"testing"
	"time"
)

// The rule is a function of the hour, the language and the name, so it is
// checked at hours the test chooses rather than at the one it runs.
func TestCompose(t *testing.T) {
	late := time.Date(2026, 12, 13, 3, 0, 0, 0, time.UTC)
	morning := time.Date(2026, 12, 13, 8, 0, 0, 0, time.UTC)
	afternoon := time.Date(2026, 12, 13, 13, 0, 0, 0, time.UTC)
	evening := time.Date(2026, 12, 13, 20, 0, 0, 0, time.UTC)

	cases := []struct {
		lang Language
		name string
		at   time.Time
		want string
	}{
		{English, "Sabry", evening, "Good evening, Sabry"},
		{English, "Sabry", morning, "Good morning, Sabry"},
		{English, "Sabry", afternoon, "Good afternoon, Sabry"},
		{English, "Sabry", late, "Hello, Sabry. It's late."},
		{English, "", evening, "Good evening, world"},
		{English, "  Sabry  ", morning, "Good morning, Sabry"},
		{Arabic, "Sabry", evening, "مساء الخير، Sabry"},
		{Arabic, "Sabry", morning, "صباح الخير، Sabry"},
		{French, "Sabry", evening, "Bonsoir, Sabry"},
		{French, "Sabry", afternoon, "Bon après-midi, Sabry"},
		{Japanese, "Sabry", evening, "こんばんは、Sabry"},
		{Japanese, "Sabry", morning, "おはようございます、Sabry"},
	}
	for _, c := range cases {
		if got := Compose(c.lang, c.name, c.at).Text; got != c.want {
			t.Errorf("Compose(%q, %q, %s) = %q, want %q", c.lang, c.name, c.at.Format(time.Kitchen), got, c.want)
		}
	}
}

// The name a greeting carries is the name it used, trimmed, and the world's
// when none was given: the caller does not have to repeat the rule.
func TestComposeName(t *testing.T) {
	at := time.Date(2026, 12, 13, 20, 0, 0, 0, time.UTC)
	if g := Compose(English, "  Sabry ", at); g.Name != "Sabry" {
		t.Errorf("Name = %q, want %q", g.Name, "Sabry")
	}
	if g := Compose(English, "", at); g.Name != "world" {
		t.Errorf("Name = %q for an empty name, want %q", g.Name, "world")
	}
}

func TestDirection(t *testing.T) {
	if got := Arabic.Direction(); got != "rtl" {
		t.Errorf("Arabic.Direction() = %q, want rtl", got)
	}
	for _, l := range All {
		if l != Arabic && l.Direction() != "ltr" {
			t.Errorf("%q.Direction() = %q, want ltr", l, l.Direction())
		}
	}
}
