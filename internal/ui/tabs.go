package ui

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/xmhrnx/anyfile/internal/session"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/power"
)

func (u *UI) tabByID(id string) *tab {
	for _, t := range u.tabs {
		if t.id == id {
			return t
		}
	}
	return nil
}

// samePath lets the filesystem decide if differently cased names alias.
func samePath(a, b string) bool {
	if a == b {
		return true
	}
	if !strings.EqualFold(a, b) {
		return false
	}
	first, err := os.Stat(a)
	if err != nil {
		return false
	}
	second, err := os.Stat(b)
	return err == nil && os.SameFile(first, second)
}

// openPaths opens each path in a tab of its own, or switches to the tab
// already showing it.
func (u *UI) openPaths(paths []string) {
	for _, p := range paths {
		u.openPath(p)
	}
}

func (u *UI) openPath(p string) {
	if abs, err := filepath.Abs(p); err == nil {
		p = abs
	}
	for _, t := range u.tabs {
		if r := t.sess.Root(); r != nil && samePath(r.Local, p) {
			u.activate(t)
			return
		}
	}
	t := &tab{sess: session.New(u.app.Post, u.toast)}
	t.sess.KeepAwakeWith(func(reason string) (func(), error) { return power.KeepAlive(u.app, reason) })
	t.tree = newTreeView(u, t.sess)
	t.sess.OnExpand(t.tree.expand)
	t.sess.Open(p)
	root := t.sess.Root()
	if root == nil {
		return // Open reported why
	}
	t.id = root.Local
	u.tabs = append(u.tabs, t)
	u.strip.Add(giode.DocTab{ID: t.id, Title: root.Name, Tooltip: root.Local})
	u.activate(t)
}

func (u *UI) activate(t *tab) {
	u.showSettings = false
	u.strip.Select(t.id)
	if u.active != t {
		u.active = t
		u.inspector.scroll.ScrollTo(0)
		u.app.Invalidate()
	}
}

func (u *UI) closeTab(t *tab) {
	i := slices.Index(u.tabs, t)
	if i < 0 {
		return
	}
	t.sess.Close()
	u.tabs = slices.Delete(u.tabs, i, i+1)
	if u.active == t {
		u.active = nil
	}
	// Removing the selected tab selects a neighbour through OnSelect.
	u.strip.Remove(t.id)
	// DocTabs can close during layout, after the inspector was built.
	u.app.Invalidate()
}
