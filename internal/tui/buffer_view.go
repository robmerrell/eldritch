package tui

import (
	"cmp"
	"fmt"
	"log"
	"slices"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/robmerrell/eldritch/internal/buffer"
	"github.com/robmerrell/eldritch/internal/commands"
	"github.com/robmerrell/eldritch/internal/messages"
	"github.com/robmerrell/eldritch/internal/settings"
	"github.com/robmerrell/eldritch/internal/themes"
)

// BufferView is our visual interface into a buffer. All interactions on a buffer must go
// through a BufferView. BufferViews are also responsible for maintaining a list of active
// selections on a buffer. Multiple BufferViews can all point at the same buffer.
type BufferView struct {
	settings   *settings.Settings
	buffer     *buffer.Buffer
	selections []*buffer.Selection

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
		Foreground(b.settings.Theme.Headerline.Fg).
		Background(b.settings.Theme.Headerline.Bg)

	// set a specific width for the win num because we won't have more than 1 digit
	winNum := lipgloss.NewStyle().
		Inherit(barStyle).
		Foreground(b.settings.Theme.HeaderlineWinNum.Fg).
		Background(b.settings.Theme.HeaderlineWinNum.Bg).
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
	gutterStyle := lipgloss.NewStyle().
		Foreground(b.settings.Theme.Gutter.Fg).
		Background(b.settings.Theme.Gutter.Bg).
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
		prevStyleOpt := themes.StyleOpt{}
		var syntaxGroup strings.Builder
		for _, cell := range line.Cells {
			styleOpt := themes.StyleOpt{Capture: cell.Capture}
			b.applySelectionStyles(&styleOpt, cell.StartOffset)

			// if the capture is changing flush all contents
			if styleOpt != prevStyleOpt {
				style := b.settings.Theme.Style(prevStyleOpt)

				output.WriteString(style.Render(syntaxGroup.String()))
				syntaxGroup.Reset()

				prevStyleOpt = styleOpt
			}

			switch cell.Grapheme[0] {
			case '\t':
				syntaxGroup.WriteString(strings.Repeat(" ", cell.Width))
			case '\n':
				syntaxGroup.WriteString(" ")
			default:
				syntaxGroup.Write(cell.Grapheme)
			}
		}
		style := b.settings.Theme.Style(prevStyleOpt)
		output.WriteString(style.Render(syntaxGroup.String()))
		output.WriteString("\n")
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

func (b *BufferView) applySelectionStyles(styleOpt *themes.StyleOpt, offset int) {
	for _, selection := range b.selections {
		if offset == selection.HeadOffset {
			styleOpt.SelectionHead = true
			return
		}

		start := min(selection.AnchorOffset, selection.HeadOffset)
		end := max(selection.AnchorOffset, selection.HeadOffset)
		if offset >= start && offset <= end {
			styleOpt.SelectionTail = true
			return
		}
	}
}

func (b *BufferView) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var err error
	switch msg := msg.(type) {
	case messages.UpdateSizeMsg:
		b.width = msg.Width
		b.height = msg.Height

	case messages.ActiveBufferViewCmd:
		switch msg.Cmd {
		case commands.SelectionShiftForward:
			err = b.shiftSelectionsForward(msg.Prefix, false)
		case commands.SelectionExtendForward:
			err = b.shiftSelectionsForward(msg.Prefix, true)
		case commands.SelectionShiftBackward:
			err = b.shiftSelectionsBackward(msg.Prefix, false)
		case commands.SelectionExtendBackward:
			err = b.shiftSelectionsBackward(msg.Prefix, true)
		case commands.SelectionShiftDown:
			err = b.shiftSelectionsDown(msg.Prefix, false)
		case commands.SelectionExtendDown:
			err = b.shiftSelectionsDown(msg.Prefix, true)
		case commands.SelectionShiftUp:
			err = b.shiftSelectionsUp(msg.Prefix, false)
		case commands.SelectionExtendUp:
			err = b.shiftSelectionsUp(msg.Prefix, true)

		case commands.None:

		}
	}

	if err != nil {
		log.Println(err)
	}

	return b, nil
}

// shiftSelectionsForward moves the selections forward by the prefix amount
func (b *BufferView) shiftSelectionsForward(prefix int, extend bool) error {
	// use prefix for how many chars to move forward
	if prefix == 0 {
		prefix = 1
	}

	for _, selection := range b.selections {
		for i := 0; i < prefix; i++ {
			offset, err := b.buffer.NextOffset(selection.HeadOffset)
			if err != nil {
				return err
			}

			selection.HeadOffset = offset
			if !extend {
				selection.AnchorOffset = offset
			}

			coords := b.buffer.OffsetToCoords(offset)
			selection.PreferredCol = coords.ByteCol
		}
	}

	b.mergeSelections()
	return nil
}

// shiftSelectionsForward moves the selections forward by the prefix amount
func (b *BufferView) shiftSelectionsBackward(prefix int, extend bool) error {
	// use prefix for how many chars to move back
	if prefix == 0 {
		prefix = 1
	}

	for _, selection := range b.selections {
		for i := 0; i < prefix; i++ {
			offset, err := b.buffer.PreviousOffset(selection.HeadOffset)
			if err != nil {
				return err
			}

			selection.HeadOffset = offset
			if !extend {
				selection.AnchorOffset = offset
			}

			coords := b.buffer.OffsetToCoords(offset)
			selection.PreferredCol = coords.ByteCol
		}
	}

	b.mergeSelections()
	return nil
}

func (b *BufferView) shiftSelectionsDown(prefix int, extend bool) error {
	// use prefix for how many chars to move down
	if prefix == 0 {
		prefix = 1
	}

	newlines := b.buffer.CountNewlines()

	for _, selection := range b.selections {
		coords := b.buffer.OffsetToCoords(selection.HeadOffset)

		if coords.Line+prefix > newlines {
			continue
		}

		newLen, err := b.buffer.LineLen(coords.Line + prefix)
		if err != nil {
			return err
		}

		coords.Line += prefix
		coords.ByteCol = min(newLen, selection.PreferredCol)
		newOffset, err := b.buffer.CoordsToOffset(coords)
		if err != nil {
			return err
		}

		selection.HeadOffset = newOffset
		if !extend {
			selection.AnchorOffset = newOffset
		}
	}

	b.mergeSelections()
	return nil
}

func (b *BufferView) shiftSelectionsUp(prefix int, extend bool) error {
	// use prefix for how many chars to move down
	if prefix == 0 {
		prefix = 1
	}

	for _, selection := range b.selections {
		coords := b.buffer.OffsetToCoords(selection.HeadOffset)

		if coords.Line-prefix < 1 {
			continue
		}

		newLen, err := b.buffer.LineLen(coords.Line - prefix)
		if err != nil {
			return err
		}

		coords.Line -= prefix
		coords.ByteCol = min(newLen, selection.PreferredCol)
		newOffset, err := b.buffer.CoordsToOffset(coords)
		if err != nil {
			return err
		}

		selection.HeadOffset = newOffset
		if !extend {
			selection.AnchorOffset = newOffset
		}
	}

	b.mergeSelections()
	return nil
}

func (b *BufferView) mergeSelections() {
	// sort by min point in selection
	slices.SortFunc(b.selections, func(a, b *buffer.Selection) int {
		return cmp.Compare(a.Min(), b.Min())
	})

	merged := make([]*buffer.Selection, 0, len(b.selections))
	current := b.selections[0]
	for _, next := range b.selections[1:] {
		if current.Max() >= next.Min() {
			newStart := min(current.Min(), next.Min())
			newEnd := max(current.Max(), next.Max())

			// preserve the direction of the selection
			if current.AnchorOffset <= current.HeadOffset {
				current.AnchorOffset = newStart
				current.HeadOffset = newEnd
			} else {
				current.AnchorOffset = newEnd
				current.HeadOffset = newStart
			}
		} else {
			merged = append(merged, current)
			current = next
		}

	}

	merged = append(merged, current)
	b.selections = merged
}

func NewBufferView(buf *buffer.Buffer, appSettings *settings.Settings) *BufferView {
	b := &BufferView{
		buffer:   buf,
		settings: appSettings,
		selections: []*buffer.Selection{
			buffer.NewSelection(0, 0, 1),
		},
	}
	b.cacheLineCount()
	b.cacheGutterWidth()

	return b
}
