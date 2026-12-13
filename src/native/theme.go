// Package native is the adapter that draws the app with MyGo's own toolkit:
// the window, the sky, the confetti and the words on screen. It knows the
// toolkit; the toolkit knows nothing about the app.
package native

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	ink      = s.Hex("#f2f5ff")
	inkMuted = s.RGBA(226, 232, 255, 0.60)
	hairline = s.RGBA(255, 255, 255, 0.13)
	glass    = s.RGBA(255, 255, 255, 0.055)
	glassTop = s.RGBA(255, 255, 255, 0.10)
)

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

	greetingLine = s.Of(s.FontSize(28), s.FontWeight(s.Medium), s.LineHeight(1.25), s.TextColor(s.RGBA(240, 244, 255, 0.93)))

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
