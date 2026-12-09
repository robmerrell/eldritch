package themes

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

// Style holds the individual style points that can be applied to an object.
type Style struct {
	Bg        color.Color
	Fg        color.Color
	Underline color.Color
	italic    bool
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
		UnderlineColor(capture.Underline)

	if capture.Underline != nil {
		lg = lg.Underline(true)
	}

	return lg

}

// CaptureColor returns the style mapped to the capture. If one isn't found then the
// default style is returned.
func (t *Theme) captureStyle(capture string) Style {
	style, ok := t.captures[capture]
	if !ok {
		return t.Default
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
