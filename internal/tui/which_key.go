package tui

import (
	"maps"
	"slices"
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
	title    string
}

func (w *WhichKey) Init() tea.Cmd {
	return nil
}

func (w *WhichKey) View() tea.View {
	nodeGroupStyle := lipgloss.NewStyle().
		Background(w.settings.Theme.WhichKeyGroup.Bg).
		Foreground(w.settings.Theme.WhichKeyGroup.Fg)

	nodeCmdStyle := lipgloss.NewStyle().
		Background(w.settings.Theme.WhichKey.Bg).
		Foreground(w.settings.Theme.WhichKey.Fg)

	keyStyle := lipgloss.NewStyle().
		Background(w.settings.Theme.WhichKeyKey.Bg).
		Foreground(w.settings.Theme.WhichKeyKey.Fg).
		Width(5).
		Padding(0, 2)

	var keyHints strings.Builder
	for i, key := range slices.Sorted(maps.Keys(w.children)) {
		node := w.children[key]

		var nodeName string
		if len(node.Children) > 0 {
			nodeName = nodeGroupStyle.Render(node.Name)
		} else {
			nodeName = nodeCmdStyle.Render(node.Name)
		}

		keyHint := lipgloss.JoinHorizontal(lipgloss.Top, keyStyle.Render(key), nodeName)
		keyHints.WriteString(keyHint)

		if i < len(w.children)-1 {
			keyHints.WriteString("\n")
		}
	}

	box := w.renderBox(keyHints.String(), w.title)
	return tea.NewView(box)
}

// renderBox draws a box around contents with a title.
func (w *WhichKey) renderBox(contents, title string) string {
	theme := w.settings.Theme

	boxStyle := lipgloss.NewStyle().
		Background(theme.WhichKey.Bg).
		Foreground(theme.WhichKey.Fg).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(theme.WhichKeyBorder.Fg).
		BorderBackground(theme.WhichKeyBorder.Bg).
		Padding(0, 1).
		Width(30)

	titleStyle := lipgloss.NewStyle().
		Background(theme.WhichKeyTitle.Bg).
		Foreground(theme.WhichKeyTitle.Fg)

	topBorderStyle := lipgloss.NewStyle().
		Background(theme.WhichKeyBorder.Bg).
		Foreground(theme.WhichKeyBorder.Fg)

	// render the contents in a box without a top because we need to do a custom top
	framed := boxStyle.BorderTop(false).Render(contents)

	// render the top label early so we can get its width
	topLabel := titleStyle.Render(" " + title + " ")

	// figure out the fill for the border (2) - corners (1) - leading dash
	fillCount := lipgloss.Width(framed) - 2 - 1 - lipgloss.Width(topLabel)
	fillCount = max(fillCount, 0)
	fill := topBorderStyle.Render(strings.Repeat(lipgloss.RoundedBorder().Top, fillCount))

	// render the top (left corner, dash, label, fill dashes, right corner)
	top := topBorderStyle.Render(lipgloss.RoundedBorder().TopLeft+lipgloss.RoundedBorder().Top) +
		topLabel +
		fill +
		topBorderStyle.Render(lipgloss.RoundedBorder().TopRight)

	return lipgloss.JoinVertical(lipgloss.Left, top, framed)
}

func (w *WhichKey) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case messages.UpdateKeyNode:
		w.title = msg.Title
		w.children = msg.Children
	}

	return w, nil
}

func NewWhichKey(appSettings *settings.Settings) *WhichKey {
	return &WhichKey{
		settings: appSettings,
	}
}
