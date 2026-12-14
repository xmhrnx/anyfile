package ui

import (
	"github.com/xmhrnx/anyfile/internal/platform"
	"github.com/xmhrnx/anyfile/internal/settings"
	"github.com/xmhrnx/anyfile/internal/ui/fonts"
	"github.com/xmhrnx/giode/v2"
)

func showSettingsFile() { go platform.Reveal(settings.Path()) }

func (sp *settingsPage) resetDefaults() {
	err := settings.Set(settings.Defaults())
	// Set applies in memory even if writing the file failed.
	sp.load()
	lang := locale(settings.Get())
	fonts.Load(lang)
	giode.SetLocale(lang)
	if err != nil {
		sp.u.toast("error", tr("Could not save settings: {err}", "err", err))
		return
	}
	sp.u.toast("ok", tr("Settings reset to defaults"))
}

func (sp *settingsPage) changeMenu(add bool) {
	u := sp.u
	change := u.app.UninstallContextActions
	failure, success := "Could not remove the menu entry: {err}", `"Inspect with AnyFile" removed from the right-click menu`
	if add {
		change = u.app.InstallContextActions
		failure, success = "Could not add the menu entry: {err}", `"Inspect with AnyFile" added to the right-click menu`
	}
	go func() {
		err := change()
		u.app.Post(func() {
			if err != nil {
				u.toast("error", tr(failure, "err", err))
				return
			}
			u.toast("ok", tr(success))
		})
	}()
}

func (sp *settingsPage) browse(f *pathField, folder bool) {
	set := func(p string) { f.in.SetText(p); sp.changePath(f, p, folder) }
	if folder {
		sp.u.pickFolder(tr("Choose a folder"), set)
		return
	}
	go func() {
		if paths := pickPaths(sp.u.app, false); len(paths) > 0 {
			sp.u.app.Post(func() { set(paths[0]) })
		}
	}()
}
