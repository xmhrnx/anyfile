package ui

import (
	"context"
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/files"
)

// contextInspect is the ID of the "Inspect with AnyFile" entry in the
// file manager's right-click menu (giode.toml's context_actions).
const contextInspect = "inspect"

// fileArgs returns the command-line arguments that name files to open:
// none for a context action, which giode delivers to OnContextAction,
// and no flags, including the /Embedding COM may start the app with when
// Explorer hands it a selection.
func fileArgs(args []string) []string {
	var out []string
	for _, a := range args {
		if strings.HasPrefix(a, "--giode-action=") {
			return nil
		}
		if !strings.HasPrefix(a, "-") && !strings.EqualFold(a, "/Embedding") {
			out = append(out, a)
		}
	}
	return out
}

// toast reports a session outcome; safe from any goroutine.
func (u *UI) toast(kind, msg string) {
	k := giode.ToastSuccess
	if kind == "error" {
		k = giode.ToastError
	}
	u.toasts.Show(k, msg)
}

// pickFile shows the system's file picker, which blocks, off the UI
// goroutine. Every chosen file opens in its own tab. giode's pickers,
// unlike a helper process, give a sandboxed (Mac App Store) build
// access to what the user chose.
func (u *UI) pickFile() {
	go func() {
		if paths := pickPaths(u.app, true); len(paths) > 0 {
			u.app.Post(func() { u.openPaths(paths) })
		}
	}()
}

// pickFolder asks for a folder, then runs fn with it on the UI goroutine.
func (u *UI) pickFolder(title string, fn func(dir string)) {
	go func() {
		if dir, err := files.PickFolder(context.Background(), u.app, files.FolderOptions{Title: title}); err == nil && dir != "" {
			u.app.Post(func() { fn(dir) })
		}
	}()
}

// pickPaths shows the file picker and returns the paths chosen, none
// when the user cancelled; call it off the UI goroutine.
func pickPaths(app *giode.App, multiple bool) []string {
	picked, err := files.Pick(context.Background(), app, files.PickOptions{Multiple: multiple})
	if err != nil {
		return nil
	}
	var paths []string
	for _, f := range picked {
		f.Close()
		if f.Path != "" {
			paths = append(paths, f.Path)
		}
	}
	return paths
}
