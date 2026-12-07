package tui

import (
	"fmt"
	"strconv"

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

	viewport, err := b.buffer.ContentViewport(startLine, b.width, b.height)
	if err != nil {
		// TODO: I need to do something better here...
		return tea.NewView(fmt.Sprintf("Render error: %s", err.Error()))
	}

	layout := lipgloss.JoinVertical(
		lipgloss.Left,
		b.renderHeaderline().Content,
		b.renderContents(viewport, startLine).Content,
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

func (b *BufferView) renderContents(viewport *buffer.Viewport, startLine int) tea.View {
	/*
		defaultStyle := lipgloss.NewStyle().
			Foreground(b.settings.Theme.Fg).
			Background(b.settings.Theme.Bg)

		gutterStyle := lipgloss.NewStyle().
			Inherit(defaultStyle).
			Background(b.settings.Theme.GutterBg).
			Width(b.cachedGutterWidth).
			AlignHorizontal(lipgloss.Right)

		var output strings.Builder

		// count and capture
		prevCapture := "start"
		byteIndex := 0

		lineNum := startLine
		for lineBytes := range bytes.Lines(viewport.Contents) {
			var lineOutput strings.Builder

			// iterate the chars
			wrappedCharCounter := 0
			state := -1
			for len(lineBytes) > 0 {
				wrappedCharCounter++
				var char []byte
				char, lineBytes, _, state = uniseg.FirstGraphemeCluster(lineBytes, state)

				// Write a space for newlines so that we can select them
				if char[0] == '\n' {
					lineOutput.WriteByte(' ')
				} else {
					// get the current capture for the char
					capture := viewport.Captures[byteIndex]
					if capture != prevCapture {
						style := lipgloss.NewStyle().
							Foreground(b.settings.Theme.CaptureColor(capture)).
							Background(b.settings.Theme.Bg).Render(string(char))

						lineOutput.WriteString(style)
						prevCapture = capture
					}

					lineOutput.Write(char)
				}

				byteIndex += len(char)

				// wrap long lines
				if wrappedCharCounter == b.width-b.cachedGutterWidth {
					lineOutput.WriteByte('\n')

					// compensate for the gutter
					lineOutput.WriteString(strings.Repeat(" ", b.cachedGutterWidth))

					// padding and marker
					lineOutput.Write([]byte("↪ "))

					// instead of 0 consider that we added spacing and a character
					wrappedCharCounter = 2
				}
			}

			// render the gutter line
			gutter := fmt.Sprintf("%d ", lineNum)
			output.WriteString(gutterStyle.Render(gutter))

			lineOutput.WriteByte('\n')
			output.WriteString(lineOutput.String())
			lineNum++
		}

		return tea.NewView(output.String())
	*/

	return tea.NewView("")
}

type cell struct {
	byteOffset int
	grapheme   []byte
	width      int
}

type visualRow struct {
	// I'm using 0 when the row is wrapped and I don't want to keep lines going.
	lineNumber int
	wrapped    bool
	cells      []cell
}

// generateLayouts creates the grid that we use when rendering. Splitting this into two
// different steps because the render function was overwhelming with it all wrapped up.
func (b *BufferView) generateLayout(viewport *buffer.Viewport, startLine int) []visualRow {

	/*
		var output strings.Builder

		lineNum := startLine
		for lineBytes := range bytes.Lines(viewport.Contents) {
			row := visualRow{
				lineNumber: lineNum,
				wrapped:    false,
				cells:      []cell{},
			}

			// iterate the chars
			wrappedCharCounter := 0
			state := -1
			for len(lineBytes) > 0 {
				wrappedCharCounter++
				var char []byte
				var width int
				char, lineBytes, width, state = uniseg.FirstGraphemeCluster(lineBytes, state)

				if char[0] != '\n' {
					lineOutput.Write(char)
					row.cells = append(row.cells, cell{byteOffset: byteOffset, grapheme: char, width: width})
				}

				// wrap long lines
				if wrappedCharCounter == b.width-b.cachedGutterWidth {
					lineOutput.WriteByte('\n')

					// compensate for the gutter
					lineOutput.WriteString(strings.Repeat(" ", b.cachedGutterWidth))

					// padding and marker
					lineOutput.Write([]byte("↪ "))

					// instead of 0 consider that we added spacing and a character
					wrappedCharCounter = 2
				}
			}

			// render the gutter line
			gutter := fmt.Sprintf("%d ", lineNum)
			output.WriteString(gutterStyle.Render(gutter))

			lineOutput.WriteByte('\n')
			output.WriteString(lineOutput.String())
			lineNum++
		}

		return tea.NewView(output.String())
	*/
	return nil

	// return tea.NewView("")
}

// gutterWidth calculates what the width of the gutter should be based on the lines in the file.
// We pass in the line count because we have already calculated it by the time we call this function.
func (b *BufferView) cacheGutterWidth() {
	// the minimum number of spaces we want to show line numbers. Default to 2 digits if not set.
	lineNumSize := max(len(strconv.Itoa(b.cachedLineCount)), 2)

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
