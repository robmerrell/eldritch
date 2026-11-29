package settings

import "github.com/robmerrell/eldritch/internal/themes"

// Settings stores global settings for the running instance. Settings should never be set directly by
// the view model tree, but done via messages and written by the root model.
type Settings struct {
	Theme *themes.Theme
}
