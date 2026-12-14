package cfb

import (
	"errors"
	"fmt"
	"strings"
)

// Entries returns every storage and stream except the root.
func (f *File) Entries() []*Entry {
	var out []*Entry
	for _, e := range f.dir[1:] {
		if e.Path != "" {
			out = append(out, e)
		}
	}
	return out
}

// Root returns the root entry.
func (f *File) Root() *Entry { return f.dir[0] }

// Children returns the direct children of e (nil for the root's).
func (f *File) Children(e *Entry) []*Entry {
	var out []*Entry
	for _, k := range e.children {
		out = append(out, f.dir[k])
	}
	return out
}

// Read returns a stream's contents.
func (f *File) Read(e *Entry) ([]byte, error) {
	if !e.IsStream {
		return nil, errors.New("cfb: not a stream")
	}
	if e.Size == 0 {
		return nil, nil
	}
	if e.Size < f.cutoff {
		return f.miniChain(e.start, e.Size)
	}
	return f.chain(e.start, e.Size)
}

// Find returns the first entry whose display or raw name matches.
func (f *File) Find(name string) *Entry {
	for _, e := range f.dir[1:] {
		if strings.EqualFold(e.RawName, name) || strings.EqualFold(e.Name, name) {
			return e
		}
	}
	return nil
}

const msiAlphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz._"

// DisplayName makes a stored name presentable: MSI-compressed names
// are decoded and control characters (\x05SummaryInformation) shown
// as a bracketed number.
func DisplayName(raw string) string {
	var b strings.Builder
	for _, c := range raw {
		switch {
		case c >= 0x3800 && c < 0x4800:
			c -= 0x3800
			b.WriteByte(msiAlphabet[c&0x3F])
			b.WriteByte(msiAlphabet[(c>>6)&0x3F])
		case c >= 0x4800 && c < 0x4840:
			b.WriteByte(msiAlphabet[c-0x4800])
		case c == 0x4840:
			b.WriteByte('!')
		case c < 0x20:
			fmt.Fprintf(&b, "[%d]", c)
		case c == '/' || c == '\\':
			b.WriteByte('_')
		default:
			b.WriteRune(c)
		}
	}
	return b.String()
}
