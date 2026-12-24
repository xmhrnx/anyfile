package ui

import (
	"github.com/xmhrnx/anyfile/internal/selfupdate"
	"github.com/xmhrnx/giode/autoupdate"
	"github.com/xmhrnx/giode/v2/ui/components/button"
)

type updates struct {
	u     *UI
	shown autoupdate.Action // the step the button offers
	step  *button.Button
}

// run starts the step on the button, never one that replaced it since.
func (up *updates) run() { selfupdate.Updates.Begin(up.shown) }

// sync points the button at the next step.
func (up *updates) sync() autoupdate.Status {
	state := selfupdate.Updates.Status()
	up.shown = state.Action
	label := state.Action.Label()
	if state.Action == autoupdate.Check {
		label = "Check now"
	}
	up.step.Label(tr(label)).Disabled(state.Busy)
	return state
}
