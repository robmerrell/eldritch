package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/robmerrell/eldritch/internal/input"
	"github.com/robmerrell/eldritch/internal/messages"
	"github.com/robmerrell/eldritch/internal/settings"
)

type WhichKey struct {
	settings *settings.Settings
	children map[string]input.KeyNode
}

func (w *WhichKey) Init() tea.Cmd {
	return nil
}

func (w *WhichKey) View() tea.View {
	title := lipgloss.NewStyle().
		Background(w.settings.Theme.WhichKeyTitle.Bg).
		Foreground(w.settings.Theme.WhichKeyTitle.Fg).
		Render("File")

	var keyHints strings.Builder

	keyStyle := lipgloss.NewStyle().
		Background(w.settings.Theme.WhichKeyKey.Bg).
		Foreground(w.settings.Theme.WhichKeyKey.Fg).
		Padding(0, 1)

	nodeGroupStyle := lipgloss.NewStyle().
		Background(w.settings.Theme.WhichKeyGroup.Bg).
		Foreground(w.settings.Theme.WhichKeyGroup.Fg)

	nodeCmdStyle := lipgloss.NewStyle().
		Background(w.settings.Theme.WhichKey.Bg).
		Foreground(w.settings.Theme.WhichKey.Fg)

	for key, node := range w.children {
		var nodeName string
		if len(node.Children) > 0 {
			nodeName = nodeGroupStyle.Render(node.Name)
		} else {
			nodeName = nodeCmdStyle.Render(node.Name)
		}

		keyHint := lipgloss.JoinHorizontal(lipgloss.Top, keyStyle.Render(key), nodeName)
		keyHints.WriteString(keyHint)
		keyHints.WriteString("\n")
	}

	style := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(w.settings.Theme.WhichKeyBorder.Fg).
		BorderBackground(w.settings.Theme.WhichKey.Bg).
		Padding(0, 1)

	content := lipgloss.JoinVertical(lipgloss.Left, title, "", keyHints.String())
	return tea.NewView(style.Render(content))
}

func (w *WhichKey) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case messages.UpdateKeyNode:
		w.children = msg.Children
	}

	return w, nil
}

func NewWhichKey(appSettings *settings.Settings) *WhichKey {
	return &WhichKey{
		settings: appSettings,
	}
}
