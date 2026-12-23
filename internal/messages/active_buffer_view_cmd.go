package messages

import "github.com/robmerrell/eldritch/internal/commands"

type ActiveBufferViewCmd struct {
	Prefix int
	Cmd    commands.Command
}
