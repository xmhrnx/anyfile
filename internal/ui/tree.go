package ui

import (
	"github.com/xmhrnx/anyfile/internal/session"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/dropdown"
	"github.com/xmhrnx/giode/v2/ui/components/iconbutton"
	"github.com/xmhrnx/giode/v2/ui/components/input"
)

// treeView is one tab's left panel: the opened file and everything
// found inside it, on giode's TreeView, with filtering and sorting.
type treeView struct {
	u     *UI
	sess  *session.Session
	tree  *giode.TreeViewElement
	nodes map[*session.Node]*treeNode

	// Toolbar.
	search  *input.Input
	group   *dropdown.Select
	sortBy  *dropdown.Select
	sortDir *iconbutton.Button

	text relabeler // the toolbar's translated text

	opts viewOptions
	// The filter result, recomputed when the options or the tree change.
	keep      map[*session.Node]bool
	hits      int
	keepFor   viewOptions
	keepVer   int
	optsEpoch int // bumps with every option change, to refresh child lists
}

// treeNode adapts a session node to giode.TreeNode. Children are
// wrapped, filtered and sorted once, and redone only when the node's
// children, the session or the view options change.
type treeNode struct {
	t     *treeView
	n     *session.Node
	kids  []giode.TreeNode
	built struct {
		count, version, epoch int
		first                 *session.Node
	}
}

func (w *treeNode) Key() any          { return w.n.ID }
func (w *treeNode) Label() string     { return w.n.Name }
func (w *treeNode) HasChildren() bool { return w.n.MayContain() }

func (w *treeNode) Children() []giode.TreeNode {
	t := w.t
	var first *session.Node
	if len(w.n.Kids) > 0 {
		first = w.n.Kids[0]
	}
	b := &w.built
	if w.kids != nil && b.count == len(w.n.Kids) && b.first == first && b.version == t.sess.Version() && b.epoch == t.optsEpoch {
		return w.kids
	}
	kids := make([]*session.Node, 0, len(w.n.Kids))
	for _, k := range w.n.Kids {
		if t.keep == nil || t.keep[k] {
			kids = append(kids, k)
		}
	}
	t.opts.sortNodes(kids)
	w.kids = make([]giode.TreeNode, len(kids))
	for i, k := range kids {
		w.kids[i] = t.wrap(k)
	}
	b.count, b.first, b.version, b.epoch = len(w.n.Kids), first, t.sess.Version(), t.optsEpoch
	return w.kids
}
