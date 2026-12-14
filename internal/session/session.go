package session

import (
	"os"
	"path/filepath"

	"github.com/xmhrnx/anyfile/internal/oodle"
	"github.com/xmhrnx/anyfile/internal/settings"
	"github.com/xmhrnx/giode/v2/ui/i18n"
)

// Session is one opened file and everything discovered inside it.
//
// Threading: the session and its nodes belong to the UI goroutine. Call
// its methods and read its nodes there only. Slow work (extracting,
// identifying, exploring, hashing) runs on other goroutines and hands
// its result back through post, so nothing needs a lock.
type Session struct {
	post   func(func())           // runs a function on the UI goroutine
	toast  func(kind, msg string) // safe from any goroutine
	expand func(*Node)            // asks the UI to open a node
	awake  func(reason string) (release func(), err error)

	root     *Node
	selected *Node
	nextID   int
	tmp      string
	gen      int // bumps on Open, so results for a previous file are dropped
	version  int // bumps whenever nodes are added or identified
}

// New creates an empty session. post must run functions on the UI
// goroutine (giode's App.Post); toast reports outcomes.
func New(post func(func()), toast func(kind, msg string)) *Session {
	return &Session{post: post, toast: toast}
}

// KeepAwakeWith sets the function that keeps the computer from going to
// sleep during long jobs (giode's App.KeepAlive).
func (s *Session) KeepAwakeWith(fn func(reason string) (func(), error)) { s.awake = fn }

// OnExpand sets the function asked to open a node in the view: the
// opened file once explored, and lone folders inside containers.
func (s *Session) OnExpand(fn func(*Node)) { s.expand = fn }

// Root returns the opened file's node, nil before Open.
func (s *Session) Root() *Node { return s.root }

// Selected returns the inspected node.
func (s *Session) Selected() *Node { return s.selected }

// Version changes whenever nodes are added, replaced or identified, so
// views that sort or filter the tree know when to recompute.
func (s *Session) Version() int { return s.version }

// say reports an outcome: message is English text, translated by
// i18n, with {placeholders} filled from name, value pairs.
func (s *Session) say(kind, message string, data ...any) {
	if s.toast != nil {
		s.toast(kind, i18n.Intl(message, data...))
	}
}

func (s *Session) expandNode(n *Node) {
	if s.expand != nil {
		s.expand(n)
	}
}

// background runs work on another goroutine; the function it returns
// then runs on the UI goroutine, told whether the session still shows
// the same file.
func (s *Session) background(work func() func(current bool)) {
	gen := s.gen
	go func() {
		apply := work()
		s.post(func() {
			if apply != nil {
				apply(gen == s.gen)
			}
		})
	}()
}

func (s *Session) newNode(name string, parent *Node) *Node {
	s.nextID++
	n := &Node{ID: s.nextID, Name: name, Parent: parent, Size: -1}
	if parent != nil {
		n.Depth = parent.Depth + 1
	}
	return n
}

// Close releases listings and deletes extracted temporaries.
func (s *Session) Close() {
	root, tmp := s.root, s.tmp
	s.root, s.selected, s.tmp = nil, nil, ""
	s.gen++
	closeTree(root)
	if tmp != "" {
		os.RemoveAll(tmp)
	}
}

func closeTree(n *Node) {
	if n == nil {
		return
	}
	for _, k := range n.Kids {
		closeTree(k)
	}
	n.Listing.Close()
}

// Open starts inspecting the file at p, replacing the current one.
func (s *Session) Open(p string) {
	if abs, err := filepath.Abs(p); err == nil {
		p = abs
	}
	st, err := os.Stat(p)
	if err != nil {
		s.say("error", "Cannot open {name}: {err}", "name", filepath.Base(p), "err", err)
		return
	}
	if st.IsDir() {
		s.say("error", "{name} is a folder; open a file inside it.", "name", filepath.Base(p))
		return
	}
	tmp, err := os.MkdirTemp(settings.Get().TempDir, "anyfile-")
	if err != nil {
		s.say("error", "Cannot open {name}: {err}", "name", filepath.Base(p), "err", err)
		return
	}
	s.Close()
	oodle.Hint(p)
	root := s.newNode(filepath.Base(p), nil)
	root.Local, root.Size = p, st.Size()
	s.root, s.selected, s.tmp = root, root, tmp
	s.prepare(root, func() {
		s.hash(root)
		s.explore(root, false)
	})
}

// Select makes n the inspected node and starts its analysis.
func (s *Session) Select(n *Node) {
	s.selected = n
	if n.IsFile() {
		s.prepare(n, func() { s.hash(n) })
	}
}

// Expand explores n the first time it is opened in the view.
func (s *Session) Expand(n *Node) {
	if !n.Dir && !n.Explored {
		s.prepare(n, func() { s.explore(n, false) })
	}
}

// DeepScan replaces n's children with what the signature carver finds.
func (s *Session) DeepScan(n *Node) {
	s.prepare(n, func() { s.explore(n, true) })
}
