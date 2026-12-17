package tui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/robmerrell/eldritch/internal/buffer"
	"github.com/robmerrell/eldritch/internal/messages"
	"github.com/robmerrell/eldritch/internal/settings"
)

// EditContainer holds the main "panel" for our editable content. Splits, BufferViews, etc.
// It isn't strictly necessary now, but I have a feeling when I start on the bottom panel
// I'll be happy that I have this even though it doesn't do much but act as a predictable
// node in the application component tree.
type EditContainer struct {
	settings *settings.Settings

	// The renderable child can either be splits (nested allowed) or just a single
	// BufferView. I might narrow down this interface in the future, but right now
	// this can technically render any tea model.
	content tea.Model

	width  int
	height int

	// which key popup
	whichKey *WhichKey
}

func (e *EditContainer) Init() tea.Cmd {
	return nil
}

func (e *EditContainer) View() tea.View {
	if e.whichKey.children == nil {
		return e.content.View()
	}

	whichKeyX := e.width - lipgloss.Width(e.whichKey.View().Content)
	whichKeyY := e.height - lipgloss.Height(e.whichKey.View().Content)

	comp := lipgloss.NewCompositor(
		lipgloss.NewLayer(e.content.View().Content),
		lipgloss.NewLayer(e.whichKey.View().Content).X(whichKeyX).Y(whichKeyY).Z(1),
	)

	return tea.NewView(comp.Render())
}

func (e *EditContainer) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case messages.UpdateSizeMsg:
		e.width = msg.Width
		e.height = msg.Height
		e.content.Update(msg)

	case messages.UpdateKeyNode:
		e.whichKey.Update(msg)

	case messages.ActiveBufferViewCmd:
		e.content.Update(msg)
	}

	return e, nil
}

func NewEditContainer(initialBuffer *buffer.Buffer, appSettings *settings.Settings) *EditContainer {
	return &EditContainer{
		settings: appSettings,
		content:  NewBufferView(initialBuffer, appSettings),
		whichKey: NewWhichKey(appSettings),
	}
}
