package themes

import (
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
)

// Style holds the individual style points that can be applied to an object.
type Style struct {
	Bg        color.Color
	Fg        color.Color
	Underline color.Color
	italic    bool
	bold      bool
}

// merge replaces fields from the old style with fields from the new
// style if they are set. consider boolean as once set to true they can't be
// made false.
func (s *Style) merge(new Style) {
	if new.Bg != nil {
		s.Bg = new.Bg
	}

	if new.Fg != nil {
		s.Fg = new.Fg
	}

	if new.Underline != nil {
		s.Underline = new.Underline
	}

	if new.italic {
		s.italic = true
	}

	if new.bold {
		s.bold = true
	}
}

// StyleOpt holds the options for styling. We need to look at more than just the
// capture to return the correct styling.
type StyleOpt struct {
	Capture       string
	SelectionHead bool
	SelectionTail bool
	Error         bool
	Warning       bool
}

type Theme struct {
	Default    Style
	WrapMarker Style

	SelectionHead Style
	SelectionTail Style

	Warning Style
	Error   Style

	Headerline       Style
	HeaderlineWinNum Style

	Gutter Style

	WhichKey       Style
	WhichKeyBorder Style
	WhichKeyTitle  Style
	WhichKeyKey    Style
	WhichKeyGroup  Style

	// maps tree-sitter captures to a style
	captures map[string]Style
}

// Style returns a lipgloss.Style ready for rendering for the given options.
// My thinking right now is that the things that change a style errors, selections, etc.
// should layer ontop of each other. So start with the capture and just apply what's
// available on top of that.
//
// Apply in this order:
// capture -> warnings -> errors -> selections
func (t *Theme) Style(opt StyleOpt) lipgloss.Style {
	style := t.captureStyle(opt.Capture)

	if opt.Warning {
		style.merge(t.Warning)
	}

	if opt.Error {
		style.merge(t.Error)
	}

	if opt.SelectionHead {
		style.merge(t.SelectionHead)
	}

	if opt.SelectionTail {
		style.merge(t.SelectionTail)
	}

	lg := lipgloss.NewStyle().
		Foreground(style.Fg).
		Background(style.Bg).
		UnderlineColor(style.Underline).
		Italic(style.italic).
		Bold(style.bold)

	if style.Underline != nil {
		lg = lg.Underline(true)
	}

	return lg
}

// CaptureColor returns the style mapped to the capture. If one isn't found then the
// default style is returned.
//
// Like helix we try to match on as much of the capture as possible, so for "keyword.control.return"
// we'll first check "keyword.control.return", "keyword.control", then "keyword" befor falling
// back to the default style.
func (t *Theme) captureStyle(capture string) Style {
	// go through all of the segments starting with the whole capture in a shrinking
	// order and pull out the first capture that matches.
	segments := strings.Split(capture, ".")
	style := t.Default
	for i := len(segments); i > 0; i-- {
		joined := strings.Join(segments[0:i], ".")

		foundStyle, ok := t.captures[joined]
		if ok {
			style = foundStyle
			break
		}
	}

	// set defaults for any missing Bg or Fg colors
	if style.Bg == nil {
		style.Bg = t.Default.Bg
	}
	if style.Fg == nil {
		style.Fg = t.Default.Fg
	}

	return style
}
