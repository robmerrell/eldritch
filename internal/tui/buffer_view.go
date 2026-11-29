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

func (b *BufferView) renderHeaderline() tea.View {
	return tea.NewView("headerline")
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
