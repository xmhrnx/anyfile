package ui

import (
	"strconv"
	"strings"

	"github.com/xmhrnx/anyfile/internal/locales"
	"github.com/xmhrnx/anyfile/internal/platform"
	"github.com/xmhrnx/anyfile/internal/selfupdate"
	"github.com/xmhrnx/anyfile/internal/settings"
)

func (sp *settingsPage) load() {
	s := settings.Get()
	for _, f := range sp.numbers {
		f.in.SetText(strconv.Itoa(f.get(s)))
		f.err = ""
	}
	for _, f := range sp.paths {
		f.in.SetText(f.get(s))
		f.err = ""
	}
	sp.checks["auto_carve"].SetChecked(s.AutoCarve)
	sp.checks["checksums"].SetChecked(s.Checksums)
	sp.checks["check_updates"].SetChecked(s.CheckUpdates)
	for i, m := range tridModes {
		if m == s.MagikaMode {
			sp.magikaMode.SetSelected(i)
		}
		if m == s.TrIDMode {
			sp.tridMode.SetSelected(i)
		}
	}
	sp.language.SetSelected(0)
	for i, l := range locales.Languages {
		if l.Locale == s.Language {
			sp.language.SetSelected(i + 1)
		}
	}
}

// apply changes the settings, saves them and finds the tools again.
func (sp *settingsPage) apply(change func(s *settings.Settings)) {
	s := settings.Get()
	change(&s)
	selfupdate.Updates.SetEnabled(s.CheckUpdates)
	if err := settings.Set(s); err != nil {
		sp.u.toast("error", tr("Could not save settings: {err}", "err", err))
	}
}

func (sp *settingsPage) changeNumber(f *numberField, text string) {
	v, err := strconv.Atoi(strings.TrimSpace(text))
	switch {
	case err != nil:
		f.err = "Enter a whole number."
	case v < f.lim.Min || v > f.lim.Max:
		f.err = tr("Enter a number from {min} to {max}.", "min", f.lim.Min, "max", f.lim.Max)
	default:
		f.err = ""
		sp.apply(func(s *settings.Settings) { f.set(s, v) })
	}
}

func (sp *settingsPage) changePath(f *pathField, text string, folder bool) {
	text = strings.Trim(strings.TrimSpace(text), `"`)
	if text != "" {
		ok := false
		if folder {
			ok = platform.IsDir(text)
		} else {
			ok = platform.IsFile(text)
		}
		if !ok {
			f.err = "Not found."
			if folder {
				f.err = "Folder not found."
			}
			return
		}
	}
	f.err = ""
	sp.apply(func(s *settings.Settings) { f.set(s, text) })
}
