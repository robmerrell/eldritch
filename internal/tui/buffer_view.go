package tui

import (
	"fmt"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/robmerrell/eldritch/internal/buffer"
	"github.com/robmerrell/eldritch/internal/messages"
	"github.com/robmerrell/eldritch/internal/settings"
)

// BufferView is our visual interface into a buffer. All interactions on a buffer must go
// through a BufferView. BufferViews are also responsible for maintaining a list of active
// selections on a buffer. Multiple BufferViews can all point at the same buffer.
type BufferView struct {
	settings *settings.Settings
	buffer   *buffer.Buffer

	cachedGutterWidth int
	cachedLineCount   int

	width  int
	height int
}

func (b *BufferView) Init() tea.Cmd {
	return nil
}

func (b *BufferView) View() tea.View {
	startLine := 1

	viewport, err := b.buffer.ContentViewport(startLine, b.width-b.cachedGutterWidth, b.height)
	if err != nil {
		// TODO: I need to do something better here...
		return tea.NewView(fmt.Sprintf("Render error: %s", err.Error()))
	}

	layout := lipgloss.JoinVertical(
		lipgloss.Left,
		b.renderHeaderline().Content,
		b.renderContents(viewport).Content,
	)

	return tea.NewView(layout)
}

func (b *BufferView) renderHeaderline() tea.View {
	barStyle := lipgloss.NewStyle().
		Foreground(b.settings.Theme.HeaderlineFg).
		Background(b.settings.Theme.HeaderlineBg)

	// set a specific width for the win num because we won't have more than 1 digit
	winNum := lipgloss.NewStyle().
		Inherit(barStyle).
		Foreground(b.settings.Theme.HeaderlineWinNumFg).
		Background(b.settings.Theme.HeaderlineWinNumBg).
		Padding(0, 2).
		Width(5).
		Render("1")

	selCount := lipgloss.NewStyle().
		Inherit(barStyle).
		Padding(0, 2).
		Render("1 sel")

	lineCount := lipgloss.NewStyle().
		Inherit(barStyle).
		Render(strconv.Itoa(b.cachedLineCount))

	name := lipgloss.NewStyle().
		Inherit(barStyle).
		Padding(0, 2).
		Width(b.width - lipgloss.Width(winNum) - lipgloss.Width(selCount) - lipgloss.Width(lineCount)).
		Render("tui/buffer_view.go (Go)")

	content := lipgloss.JoinHorizontal(lipgloss.Top, winNum, name, selCount, lineCount)
	return tea.NewView(content)
}

// TODO: I need to test this with a bunch of different widths. I suspect I actually
// need to -1 the width in calculations because I draw a space where the \n is

func (b *BufferView) renderContents(viewport *buffer.Viewport) tea.View {
	defaultStyle := lipgloss.NewStyle().
		Foreground(b.settings.Theme.Fg).
		Background(b.settings.Theme.Bg)

	gutterStyle := lipgloss.NewStyle().
		Inherit(defaultStyle).
		Background(b.settings.Theme.GutterBg).
		Width(b.cachedGutterWidth).
		AlignHorizontal(lipgloss.Right)

	var output strings.Builder

	for _, line := range viewport.Lines {
		// gutter
		if line.ContinuingWrap {
			output.WriteString(strings.Repeat(" ", b.cachedGutterWidth))
		} else {
			gutter := fmt.Sprintf("%d ", line.LineNumber)
			output.WriteString(gutterStyle.Render(gutter))
		}

		// wrap marker
		if line.ContinuingWrap {
			output.WriteString("↪ ")
		}

		// content
		currentCapture := ""
		var syntaxGroup strings.Builder
		for _, cell := range line.Cells {
			// if the capture is changing flush all contents
			if cell.Capture != currentCapture {
				style := lipgloss.NewStyle().
					Foreground(b.settings.Theme.CaptureColor(currentCapture)).
					Background(b.settings.Theme.Bg)

				output.WriteString(style.Render(syntaxGroup.String()))
				syntaxGroup.Reset()

				currentCapture = cell.Capture
			}

			syntaxGroup.Write(cell.Grapheme)
		}
		style := lipgloss.NewStyle().
			Foreground(b.settings.Theme.CaptureColor(currentCapture)).
			Background(b.settings.Theme.Bg)
		output.WriteString(style.Render(syntaxGroup.String()))

		output.WriteString(" \n")
	}

	return tea.NewView(output.String())
}

// gutterWidth calculates what the width of the gutter should be based on the lines in the file.
// We pass in the line count because we have already calculated it by the time we call this function.
func (b *BufferView) cacheGutterWidth() {
	// the minimum number of spaces we want to show line numbers. Default to 2 digits if not set.
	lineNumSize := max(len(strconv.Itoa(b.cachedLineCount)), 3)

	// // 1 for line icon (lsp errors, warnings, etc.)
	// // Line numbers
	// // 1 for a trailing padding (and git marks)
	b.cachedGutterWidth = 1 + lineNumSize + 1
}

func (b *BufferView) cacheLineCount() {
	b.cachedLineCount = b.buffer.CountNewlines()
}

func (b *BufferView) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case messages.UpdateSizeMsg:
		b.width = msg.Width
		b.height = msg.Height
	}

	return b, nil
}

func NewBufferView(buffer *buffer.Buffer, appSettings *settings.Settings) *BufferView {
	b := &BufferView{
		buffer:   buffer,
		settings: appSettings,
	}
	b.cacheLineCount()
	b.cacheGutterWidth()

	return b
}
