package session

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/xmhrnx/anyfile/internal/explore"
	"github.com/xmhrnx/giode/v2/ui/i18n"
)

// SaveAs extracts the single file n into dir.
func (s *Session) SaveAs(n *Node, dir string) {
	s.prepare(n, func() {
		src, name := n.Local, n.Name
		go func() {
			dst := uniquePath(filepath.Join(dir, explore.SafeName(name)))
			if err := copyFile(src, dst); err != nil {
				s.say("error", "Could not save {name}: {err}", "name", name, "err", err)
				return
			}
			s.say("ok", "Saved {path}", "path", dst)
		}()
	})
}

// ExtractAll writes everything inside n (a container or a virtual
// folder) under dir, preserving the internal structure.
func (s *Session) ExtractAll(n *Node, dir string) {
	type job struct {
		rel   string
		local string
		entry *explore.Entry
	}
	prefix := ""
	if n.Dir {
		prefix = n.Path
	}
	var jobs []job
	var collect func(*Node)
	collect = func(c *Node) {
		for _, k := range c.Kids {
			if k.Dir {
				collect(k)
				continue
			}
			rel := strings.TrimPrefix(strings.TrimPrefix(k.Path, prefix), "/")
			jobs = append(jobs, job{rel, k.Local, k.Entry})
		}
	}
	collect(n)
	if len(jobs) == 0 {
		s.say("error", "{name} has no files to extract.", "name", n.Name)
		return
	}
	base := explore.SafeName(strings.TrimSuffix(n.Name, filepath.Ext(n.Name)))
	if n.Dir {
		base = explore.SafeName(n.Name)
	}
	out := uniquePath(filepath.Join(dir, base))
	n.Busy = i18n.Intl("Extracting {count} files…", "count", len(jobs))
	release := func() {}
	if s.awake != nil {
		if r, err := s.awake("Extracting files"); err == nil {
			release = r
		}
	}
	s.background(func() func(bool) {
		defer release()
		failed := 0
		for _, j := range jobs {
			dst, err := explore.SafeJoin(out, j.rel)
			if err == nil {
				if j.local != "" {
					err = copyFile(j.local, dst)
				} else {
					err = explore.WriteTo(j.entry, dst)
				}
			}
			if err != nil {
				failed++
			}
		}
		if failed > 0 {
			s.say("error", "Extracted {done} of {count} files to {path} ({failed} failed).",
				"done", len(jobs)-failed, "count", len(jobs), "path", out, "failed", failed)
		} else {
			s.say("ok", "Extracted {count} files to {path}", "count", len(jobs), "path", out)
		}
		return func(bool) { n.Busy = "" }
	})
}

func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(dst)
		return err
	}
	return out.Close()
}

func uniquePath(p string) string {
	if _, err := os.Stat(p); err != nil {
		return p
	}
	ext := filepath.Ext(p)
	base := strings.TrimSuffix(p, ext)
	for i := 2; ; i++ {
		c := fmt.Sprintf("%s (%d)%s", base, i, ext)
		if _, err := os.Stat(c); err != nil {
			return c
		}
	}
}
