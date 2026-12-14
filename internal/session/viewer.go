package session

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/xmhrnx/anyfile/internal/detect"
	"github.com/xmhrnx/anyfile/internal/explore"
	"github.com/xmhrnx/anyfile/internal/platform"
)

// viewPath returns a path the OS will open with the right application:
// when the name's extension disagrees with the detected type, a copy
// with the correct extension is made, so a spreadsheet saved as .dat
// still opens in the spreadsheet application. It may run on any
// goroutine: it only uses the values passed in.
func viewPath(local, name string, r *detect.Result, dir string) (string, string, error) {
	want := r.Ext
	if want == "" || want == "bin" || strings.HasSuffix(strings.ToLower(name), "."+want) || matchesCandidate(r, name) {
		return local, "", nil
	}
	if r.Category == detect.CatText && want == "txt" && strings.Contains(name, ".") {
		return local, "", nil // any text extension opens in a text editor
	}
	dst := filepath.Join(dir, "view", explore.SafeName(name)+"."+want)
	if _, err := os.Stat(dst); err != nil {
		if err := copyFile(local, dst); err != nil {
			return "", "", err
		}
	}
	return dst, want, nil
}

func matchesCandidate(r *detect.Result, name string) bool {
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))
	for _, c := range r.Candidates {
		if c.Ext != "" && c.Ext == ext && c.Percent >= 10 {
			return true
		}
	}
	return false
}

// View opens n in the user's default application for its real type.
func (s *Session) View(n *Node) { s.handOff(n, false) }

// ViewWith lets the user choose the application.
func (s *Session) ViewWith(n *Node) { s.handOff(n, true) }

func (s *Session) handOff(n *Node, choose bool) {
	s.prepare(n, func() {
		local, name, r := n.Local, n.Name, n.Result
		dir := filepath.Join(s.tmp, fmt.Sprint(n.ID))
		go func() {
			p, retyped, err := viewPath(local, name, r, dir)
			if err != nil {
				s.say("error", "Could not prepare {name}: {err}", "name", name, "err", err)
				return
			}
			if choose {
				err = platform.OpenWith(p)
			} else {
				err = platform.Open(p)
			}
			switch {
			case err != nil:
				s.say("error", err.Error())
			case retyped != "":
				s.say("ok", "Opened {name} as .{ext}, its real type.", "name", name, "ext", retyped)
			default:
				s.say("ok", "Opened {name} in its viewer.", "name", name)
			}
		}()
	})
}

// Reveal shows n in the file manager (extracting it first if needed).
func (s *Session) Reveal(n *Node) {
	s.prepare(n, func() {
		local := n.Local
		go func() {
			if err := platform.Reveal(local); err != nil {
				s.say("error", err.Error())
			}
		}()
	})
}
