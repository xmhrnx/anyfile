package session

import (
	"errors"
	"strings"

	"github.com/xmhrnx/anyfile/internal/explore"
	"github.com/xmhrnx/giode/v2/ui/i18n"
)

func (s *Session) explore(n *Node, deep bool) {
	if n.exploring || n.Result == nil || n.Local == "" {
		return
	}
	n.exploring = true
	local, r := n.Local, n.Result
	n.Busy = i18n.Intl("Exploring…")
	if deep {
		n.Busy = i18n.Intl("Deep scanning…")
	}
	s.background(func() func(bool) {
		var l *explore.Listing
		var err error
		if deep {
			l, err = explore.DeepScan(local, r)
		} else {
			l, err = explore.Explore(local, r)
		}
		return func(current bool) {
			n.exploring, n.Busy = false, ""
			if !current {
				l.Close()
				return
			}
			switch {
			case err != nil && deep:
				n.Err = i18n.Intl("Deep scan found no embedded files.")
			case err != nil:
				n.Explored, n.Leaf = true, true
				if !errors.Is(err, explore.ErrNotContainer) || strings.Contains(err.Error(), "(") {
					n.Err = strings.TrimPrefix(err.Error(), explore.ErrNotContainer.Error()+" ")
				}
			default:
				for _, k := range n.Kids {
					closeTree(k)
				}
				n.Listing.Close()
				n.Kids = nil
				n.Listing, n.Explored, n.Leaf, n.Carved, n.Err = l, true, false, deep, ""
				s.buildTree(n, l)
				s.expandNode(n)
				s.prefetch(n)
				if deep {
					s.say("ok", "Deep scan found {count} embedded objects.", "count", len(l.Entries))
				}
			}
		}
	})
}
