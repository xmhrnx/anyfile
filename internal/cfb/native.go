package cfb

import (
	"encoding/binary"
)

// Ole10Native is a file packaged into an OLE object (the classic
// "Package" embedding), as found in Office documents.
type Ole10Native struct {
	Label  string
	Source string
	Data   []byte
}

// ParseOle10Native decodes an \x01Ole10Native stream.
func ParseOle10Native(b []byte) (*Ole10Native, bool) {
	if len(b) < 10 {
		return nil, false
	}
	p := 6 // total size (4) + flags (2)
	cstr := func() (string, bool) {
		i := p
		for i < len(b) && b[i] != 0 {
			i++
		}
		if i >= len(b) {
			return "", false
		}
		s := string(b[p:i])
		p = i + 1
		return s, true
	}
	label, ok1 := cstr()
	src, ok2 := cstr()
	if !ok1 || !ok2 || p+8 > len(b) {
		return nil, false
	}
	p += 8                    // unknown + type
	if _, ok := cstr(); !ok { // temp path
		return nil, false
	}
	if p+4 > len(b) {
		return nil, false
	}
	n := int(binary.LittleEndian.Uint32(b[p:]))
	p += 4
	if n < 0 || p+n > len(b) {
		return nil, false
	}
	return &Ole10Native{Label: label, Source: src, Data: b[p : p+n]}, true
}
