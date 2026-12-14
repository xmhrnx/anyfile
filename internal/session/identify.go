package session

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/xmhrnx/anyfile/internal/detect"
	"github.com/xmhrnx/anyfile/internal/explore"
	"github.com/xmhrnx/anyfile/internal/settings"
	"github.com/xmhrnx/giode/v2/ui/i18n"
)

// AskTrID re-identifies n with TrID's opinion included.
func (s *Session) AskTrID(n *Node) {
	s.prepare(n, func() {
		local, name := n.Local, n.Name
		n.Busy = i18n.Intl("Asking TrID…")
		s.background(func() func(bool) {
			r := detect.Detect(local, detect.Options{Name: name, ForceTrID: true})
			return func(current bool) {
				n.Busy = ""
				if !current {
					return
				}
				s.version++
				n.Result = r
				if !r.TrIDRan {
					s.say("error", "TrID is not available. Install it in Settings, or set its path there.")
				}
			}
		})
	})
}

// AskMagika re-identifies n with Magika's opinion included.
func (s *Session) AskMagika(n *Node) {
	s.prepare(n, func() {
		local, name := n.Local, n.Name
		n.Busy = i18n.Intl("Asking Magika…")
		s.background(func() func(bool) {
			r := detect.Detect(local, detect.Options{Name: name, ForceMagika: true})
			return func(current bool) {
				n.Busy = ""
				if !current {
					return
				}
				s.version++
				n.Result = r
				if !r.MagikaRan {
					s.say("error", "Magika is not available. Install it in Settings, or set its path there.")
				}
			}
		})
	})
}

// prepare makes sure n has a file on disk (extracting it from its
// container if needed) and has been identified, then runs then on the
// UI goroutine. Concurrent requests for the same node share one job.
func (s *Session) prepare(n *Node, then func()) {
	s.prepareThen(n, func(ok bool) {
		if ok && then != nil {
			then()
		}
	})
}

func (s *Session) prepareThen(n *Node, then func(ok bool)) {
	if n.Dir {
		then(false)
		return
	}
	if n.Local != "" && n.Result != nil {
		then(true)
		return
	}
	n.waiters = append(n.waiters, then)
	if n.preparing {
		return
	}
	n.preparing = true
	local, entry, name := n.Local, n.Entry, n.Name
	dst := filepath.Join(s.tmp, fmt.Sprint(n.ID), explore.SafeName(n.Name))
	n.Busy = i18n.Intl("Identifying…")
	if local == "" {
		n.Busy = i18n.Intl("Extracting…")
	}
	s.background(func() func(bool) {
		var err error
		if local == "" {
			if entry == nil {
				err = errors.New("nothing to extract")
			} else if err = explore.WriteTo(entry, dst); err == nil {
				local = dst
			}
		}
		var r *detect.Result
		var leaf bool
		size := int64(-1)
		if err == nil {
			r = detect.Detect(local, detect.Options{Name: name})
			leaf = !explore.Explorable(local, r)
			if st, e := os.Stat(local); e == nil {
				size = st.Size()
			}
		}
		return func(current bool) {
			n.preparing, n.Busy = false, ""
			waiters := n.waiters
			n.waiters = nil
			ok := current && err == nil
			if current && err != nil {
				n.Err = i18n.Intl("Could not extract: {err}", "err", err)
			}
			if ok {
				s.version++
				n.Local, n.Result = local, r
				if size >= 0 {
					n.Size = size
				}
				if leaf && !n.Explored {
					n.Leaf = true
				}
			}
			for _, w := range waiters {
				w(ok)
			}
		}
	})
}

// prefetch identifies the members of n one after another, so the tree
// shows their real types and which of them can be expanded without
// waiting for clicks.
func (s *Session) prefetch(n *Node) {
	cfg := settings.Get()
	prefetchSize := settings.MB(cfg.PrefetchMaxMB)
	var files []*Node
	var collect func(*Node)
	collect = func(c *Node) {
		for _, k := range c.Kids {
			if len(files) >= cfg.PrefetchCount {
				return
			}
			switch {
			case k.Dir:
				collect(k)
			case k.Result == nil && k.Size <= prefetchSize:
				files = append(files, k)
			}
		}
	}
	collect(n)
	gen := s.gen
	var next func(i int)
	next = func(i int) {
		if i < len(files) && gen == s.gen {
			s.prepareThen(files[i], func(bool) { next(i + 1) })
		}
	}
	next(0)
}
