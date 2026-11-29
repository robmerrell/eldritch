package tui

import (
	"fmt"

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

	buffer *buffer.Buffer

	width  int
	height int
}

func (b *BufferView) Init() tea.Cmd {
	return nil
}

func (b *BufferView) View() tea.View {
	contents, err := b.buffer.ContentsForSize(1, b.width, b.height)
	if err != nil {
		return tea.NewView(fmt.Sprintf("Render error: %s", err.Error()))
	}

	layout := lipgloss.JoinVertical(
		lipgloss.Left,
		b.renderHeaderline().Content,
		lipgloss.JoinHorizontal(
			lipgloss.Top,
			b.renderGutter().Content,
			string(contents),
		),
	)

	return tea.NewView(layout)
}

// headerlines should render as:
// 1 | filename.go (Mode)        1 sel      128|
// win     file                 selections  lines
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
		Render("145")

	name := lipgloss.NewStyle().
		Inherit(barStyle).
		Padding(0, 2).
		Width(b.width - lipgloss.Width(winNum) - lipgloss.Width(selCount) - lipgloss.Width(lineCount)).
		Render("tui/buffer_view.go (Go)")

	content := lipgloss.JoinHorizontal(lipgloss.Top, winNum, name, selCount, lineCount)
	return tea.NewView(content)
}

func (b *BufferView) renderGutter() tea.View {
	return tea.NewView("G")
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
	return &BufferView{
		buffer:   buffer,
		settings: appSettings,
	}
}
