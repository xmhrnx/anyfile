package ui

import (
	"github.com/xmhrnx/anyfile/internal/session"
	"github.com/xmhrnx/giode/v2"
)

func (t *treeView) setOptions(change func(o *viewOptions)) {
	change(&t.opts)
	t.optsEpoch++
}

func (t *treeView) wrap(n *session.Node) *treeNode {
	w := t.nodes[n]
	if w == nil {
		w = &treeNode{t: t, n: n}
		t.nodes[n] = w
	}
	return w
}

func (t *treeView) roots() []giode.TreeNode {
	if r := t.sess.Root(); r != nil {
		return []giode.TreeNode{t.wrap(r)}
	}
	return nil
}

// expand opens a node the session asks for: the opened file once
// explored, and lone folders inside containers.
func (t *treeView) expand(n *session.Node) {
	t.tree.Expand(n.ID, true)
}

// refilter recomputes which nodes the filter keeps, and opens the
// folders and containers that hold matches.
func (t *treeView) refilter(root *session.Node) {
	if t.keepFor == t.opts && t.keepVer == t.sess.Version() {
		return
	}
	t.keepFor, t.keepVer = t.opts, t.sess.Version()
	if !t.opts.filtering() {
		t.keep, t.hits = nil, 0
		return
	}
	keep, open, hits := t.opts.visibleSet(root)
	t.keep, t.hits = keep, hits
	t.optsEpoch++
	for _, n := range open {
		t.tree.Expand(n.ID, true)
	}
}
