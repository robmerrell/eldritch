package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/robmerrell/eldritch/internal/buffer"
	"github.com/robmerrell/eldritch/internal/messages"
)

// BufferView is our visual interface into a buffer. All interactions on a buffer must go
// through a BufferView. BufferViews are also responsible for maintaining a list of active
// selections on a buffer. Multiple BufferViews can all point at the same buffer.
type BufferView struct {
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
		return tea.NewView(err.Error())
	}

	return tea.NewView(string(contents))
}

func (b *BufferView) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case messages.UpdateSizeMsg:
		b.width = msg.Width
		b.height = msg.Height
	}

	return b, nil
}

func NewBufferView(buffer *buffer.Buffer) *BufferView {
	return &BufferView{
		buffer: buffer,
	}
}
