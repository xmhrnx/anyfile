package ui

import (
	"context"
	"errors"

	"github.com/xmhrnx/anyfile/internal/install"
	"github.com/xmhrnx/anyfile/internal/platform"
	"github.com/xmhrnx/anyfile/internal/tools"
	"github.com/xmhrnx/giode/v2/ui/components/button"
)

// engineInstall is the in-app installer of one engine: its buttons and,
// while it runs, its progress. It belongs to the UI goroutine.
type engineInstall struct {
	e *install.Engine

	install, remove, cancelBtn *button.Button
	// inspectorBtn offers the install where the inspector says the engine
	// is missing.
	inspectorBtn *button.Button

	busy   bool
	cancel context.CancelFunc
	prog   install.Progress
	err    string
}

// engineTools are the tools an engine's install provides.
func engineTools(id string) []tools.Tool {
	switch id {
	case "trid":
		return []tools.Tool{tools.TrID()}
	case "magika":
		return []tools.Tool{tools.Magika()}
	case "7zip":
		return []tools.Tool{tools.SevenZip()}
	case "ffmpeg":
		return []tools.Tool{tools.FFmpeg(), tools.FFprobe()}
	}
	return nil
}

// found reports whether every tool the engine provides is available,
// from AnyFile's install or elsewhere.
func (ei *engineInstall) found() bool {
	for _, t := range engineTools(ei.e.ID) {
		if !t.Found() {
			return false
		}
	}
	return true
}

// canInstall reports whether an Install button makes sense here: never
// in the Mac App Store build, which mustn't download programs.
func (ei *engineInstall) canInstall() bool {
	return !ei.busy && ei.e.Unsupported() == "" && !platform.Sandboxed()
}

// startInstall downloads and installs an engine in the background,
// reporting progress on the engine's row.
func (u *UI) startInstall(ei *engineInstall) {
	if !ei.canInstall() {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	ei.busy, ei.cancel, ei.err = true, cancel, ""
	ei.prog = install.Progress{Step: tr("Starting")}
	go func() {
		err := ei.e.Install(ctx, func(p install.Progress) {
			u.app.Post(func() { ei.prog = p })
		})
		cancel()
		tools.Reload()
		u.app.Post(func() {
			ei.busy, ei.cancel = false, nil
			switch {
			case errors.Is(err, context.Canceled):
				u.toast("ok", tr("{name} install canceled", "name", ei.e.Name))
			case err != nil:
				ei.err = err.Error()
				u.toast("error", tr("Could not install {name}: {err}", "name", ei.e.Name, "err", err))
			case !ei.found():
				// A path in Settings or an environment variable points
				// elsewhere and takes precedence.
				u.toast("ok", tr("{name} installed, but the path set in Settings is used instead", "name", ei.e.Name))
			default:
				u.toast("ok", tr("{name} installed", "name", ei.e.Name))
			}
		})
	}()
}

// removeEngine deletes AnyFile's install of an engine.
func (u *UI) removeEngine(ei *engineInstall) {
	if ei.busy {
		return
	}
	ei.err = ""
	go func() {
		err := ei.e.Remove()
		tools.Reload()
		u.app.Post(func() {
			if err != nil {
				ei.err = err.Error()
				u.toast("error", tr("Could not remove {name}: {err}", "name", ei.e.Name, "err", err))
				return
			}
			u.toast("ok", tr("{name} removed", "name", ei.e.Name))
		})
	}()
}

// installMissing installs every engine that isn't found and has a build
// for this computer.
func (u *UI) installMissing() {
	for _, e := range install.Engines {
		if ei := u.engines[e.ID]; !ei.found() && ei.canInstall() {
			u.startInstall(ei)
		}
	}
}

// anyMissing reports whether an engine could be installed but isn't.
func (u *UI) anyMissing() bool {
	for _, e := range install.Engines {
		if ei := u.engines[e.ID]; !ei.found() && ei.canInstall() {
			return true
		}
	}
	return false
}
