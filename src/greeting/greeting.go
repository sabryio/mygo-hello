// Package greeting is the domain: which words greet someone, at an hour,
// in a language. It imports nothing but the standard library and knows
// nothing about windows, the toolkit, or where the hour comes from.
package greeting

import (
	"strings"
	"time"
)

// Language is a language the app greets in.
type Language string

// The languages the app greets in.
const (
	English  Language = "en"
	Arabic   Language = "ar"
	French   Language = "fr"
	Japanese Language = "ja"
)

// All is every language, in the order the app offers them.
var All = []Language{English, Arabic, French, Japanese}

// Direction is how the language is written: "rtl" for right to left, "ltr"
// otherwise. It is a property of the language, not of the screen.
func (l Language) Direction() string {
	if l == Arabic {
		return "rtl"
	}
	return "ltr"
}

// Greeting is a greeting: the words, who they are for, and in what language.
type Greeting struct {
	Text     string
	Name     string
	Language Language
}

// Compose returns the greeting for name in lang at at. An empty name greets
// the world, so the line is never blank.
func Compose(lang Language, name string, at time.Time) Greeting {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "world"
	}
	return Greeting{Text: words(lang, name, at.Hour()), Name: name, Language: lang}
}

// words is the rule itself: the hour's greeting, in the language's own
// words. Each language keeps its own boundaries because the phrases do not
// line up: French has an afternoon, Japanese does not, and Arabic changes
// at noon and at five.
func words(lang Language, name string, hour int) string {
	switch lang {
	case Arabic:
		switch {
		case hour < 12:
			return "صباح الخير، " + name
		case hour < 17:
			return "طاب يومك، " + name
		default:
			return "مساء الخير، " + name
		}
	case French:
		switch {
		case hour < 12:
			return "Bonjour, " + name
		case hour < 18:
			return "Bon après-midi, " + name
		default:
			return "Bonsoir, " + name
		}
	case Japanese:
		switch {
		case hour < 11:
			return "おはようございます、" + name
		case hour < 18:
			return "こんにちは、" + name
		default:
			return "こんばんは、" + name
		}
	default:
		switch {
		case hour < 5:
			return "Hello, " + name + ". It's late."
		case hour < 12:
			return "Good morning, " + name
		case hour < 17:
			return "Good afternoon, " + name
		default:
			return "Good evening, " + name
		}
	}
}
