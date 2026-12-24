package commands

type Command int

const (
	None Command = iota

	// High Level Application
	AppQuit

	// selections
	SelectionShiftForward
	SelectionExtendForward
	SelectionShiftBackward
	SelectionExtendBackward
	SelectionShiftDown
	SelectionExtendDown
	SelectionShiftUp
	SelectionExtendUp
)
