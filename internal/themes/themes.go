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

	Headerline       Style
	HeaderlineWinNum Style

	Gutter Style

	// maps tree-sitter captures to a style
	captures map[string]Style
}

// Style returns a lipgloss.Style ready for rendering for the given options
func (t *Theme) Style(opt StyleOpt) lipgloss.Style {

	capture := t.captureStyle(opt.Capture)

	lg := lipgloss.NewStyle().
		Foreground(capture.Fg).
		Background(capture.Bg).
		UnderlineColor(capture.Underline).
		Italic(capture.italic).
		Bold(capture.bold)

	if capture.Underline != nil {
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
