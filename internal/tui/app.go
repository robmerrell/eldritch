package tui

import (
	"log"

	tea "charm.land/bubbletea/v2"
	"github.com/davecgh/go-spew/spew"
	"github.com/robmerrell/eldritch/internal/buffer"
	"github.com/robmerrell/eldritch/internal/input"
	"github.com/robmerrell/eldritch/internal/messages"
	"github.com/robmerrell/eldritch/internal/settings"
	"github.com/robmerrell/eldritch/internal/themes"
)

type rootModel struct {
	settings *settings.Settings

	// screen sizes
	screenWidth  int
	screenHeight int

	// main container for editing content
	editContainer *EditContainer

	// global list of open buffers
	buffers []*buffer.Buffer

	// input handling
	currentInputMode input.InputMode
	keyState         *input.KeyState
}

func (m *rootModel) Init() tea.Cmd {
	return nil
}

func (m *rootModel) Close() {
	for _, b := range m.buffers {
		b.Close()
	}
}

func (m *rootModel) View() tea.View {
	view := tea.NewView(m.editContainer.View().Content)
	view.BackgroundColor = m.settings.Theme.Default.Bg
	view.AltScreen = true
	return view
}

func (m *rootModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// log out the messages
	log.Println(spew.Sdump(msg))
	log.Println("-----------")

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.screenWidth = msg.Width
		m.screenHeight = msg.Height

		// while this is the only thing being rendered it will just be the whole screen
		m.editContainer.Update(messages.UpdateSizeMsg{Width: msg.Width, Height: msg.Height})

	// handle keypress events. We only handle state global state transitions in
	// this module. Everything else is delegated to components.
	case tea.KeyPressMsg:
		if m.currentInputMode == input.InputModeNormal {
			if m.keyState == nil {
				m.keyState = input.NewKeyState()
			}

			keyNode := m.keyState.ResolveNormalModeSequence(msg.String())
			if keyNode == nil {
				m.resetKeyState()
				return m, nil
			}

			// show a menu for child key presses
			if keyNode.Children != nil {
				m.editContainer.Update(messages.UpdateKeyNode{Title: keyNode.Name, Children: keyNode.Children})
				return m, nil
			}

			// perform the command
			prefix, _ := m.keyState.Prefix()
			m.resetKeyState()
			switch keyNode.Command {
			case "selection.shiftForward":
				m.editContainer.Update(messages.ActiveBufferViewCmd{Prefix: prefix, Cmd: keyNode.Command})
			case "selection.extendForward":
				m.editContainer.Update(messages.ActiveBufferViewCmd{Prefix: prefix, Cmd: keyNode.Command})

			case "app.quit":
				return m, tea.Quit
			}
		}
	}

	return m, nil
}

func (m *rootModel) resetKeyState() {
	m.keyState = nil
	m.editContainer.Update(messages.UpdateKeyNode{Children: nil})
}

func InitApp(fileName *string) (*rootModel, error) {
	// The app either starts with a buffer loaded from a file or a new empty one
	var startBuffer *buffer.Buffer
	var err error

	if fileName == nil {
		startBuffer = buffer.NewBuffer()
		startBuffer.AssignName("scratch")
	} else {
		startBuffer, err = buffer.NewBufferWithFile(*fileName)
		if err != nil {
			return nil, err
		}
	}

	appSettings := &settings.Settings{
		Theme: themes.Light(),
	}

	return &rootModel{
		buffers:          []*buffer.Buffer{startBuffer},
		editContainer:    NewEditContainer(startBuffer, appSettings),
		settings:         appSettings,
		currentInputMode: input.InputModeNormal,
	}, nil
}
