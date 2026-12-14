package ui

import (
	"github.com/xmhrnx/anyfile/internal/settings"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/button"
	"github.com/xmhrnx/giode/v2/ui/components/dropdown"
	"github.com/xmhrnx/giode/v2/ui/components/input"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"
	"github.com/xmhrnx/giode/v2/ui/components/segmented"
	"github.com/xmhrnx/giode/v2/ui/components/toggle"
)

// settingsPage edits the limits and preferences in package settings.
// Every valid change applies immediately and is saved.
type settingsPage struct {
	u      *UI
	scroll *scroll.Scroll

	numbers     map[string]*numberField
	checks      map[string]*toggle.Switch
	checkLabels map[string]string
	tridMode    *segmented.Control
	magikaMode  *segmented.Control
	paths       map[string]*pathField
	language    *dropdown.Select

	reset, done, showFile, installAll *button.Button
	donate, github                    *button.Button
	menuAdd, menuRemove               *button.Button

	licenses giode.Element
}

// donateURL is where Settings sends people who want to support AnyFile.
const donateURL = "https://ko-fi.com/xmhrnx"

// numberField is a text input that only accepts whole numbers within
// the setting's limits. giode has no number input yet.
type numberField struct {
	in   *input.Input
	unit string
	err  string
	get  func(settings.Settings) int
	set  func(*settings.Settings, int)
	lim  settings.Limit
}

// pathField is a text input with a Browse button for a tool or folder.
type pathField struct {
	in     *input.Input
	browse *button.Button
	err    string
	get    func(settings.Settings) string
	set    func(*settings.Settings, string)
}

var tridModes = []string{settings.TrIDWhenNeeded, settings.TrIDAlways, settings.TrIDNever}
var tridModeLabels = []string{"If unsure", "Always", "Never"}
