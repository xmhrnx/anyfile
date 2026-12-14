package carve

import (
	"bufio"
	"encoding/binary"
	"io"
)

func jpegExtent(r io.ReaderAt, off, size int64) (int64, bool) {
	br := bufio.NewReaderSize(io.NewSectionReader(r, off, size-off), 64<<10)
	var pos int64
	next := func() (byte, bool) {
		c, err := br.ReadByte()
		pos++
		return c, err == nil
	}
	skip := func(n int64) bool {
		k, err := br.Discard(int(n))
		pos += int64(k)
		return err == nil
	}
	if !skip(2) {
		return 0, false
	}
	first := true
	for {
		c, ok := next()
		if !ok || c != 0xFF {
			return 0, false
		}
		m, ok := next()
		for ok && m == 0xFF {
			m, ok = next()
		}
		if !ok {
			return 0, false
		}
		if first {
			// APPn, DQT, SOF, DHT or COM must open a real JPEG.
			if !(m >= 0xE0 && m <= 0xEF || m == 0xDB || m == 0xC0 || m == 0xC2 || m == 0xC4 || m == 0xFE) {
				return 0, false
			}
			first = false
		}
		switch {
		case m == 0xD9:
			return pos, true
		case m == 0x01 || m >= 0xD0 && m <= 0xD7:
			continue
		}
		hi, ok1 := next()
		lo, ok2 := next()
		if !ok1 || !ok2 {
			return 0, false
		}
		l := int64(hi)<<8 | int64(lo)
		if l < 2 || !skip(l-2) {
			return 0, false
		}
		if m != 0xDA {
			continue
		}
		// Entropy-coded data runs until a marker other than a stuffed
		// zero or a restart marker.
		for {
			c, ok := next()
			if !ok {
				return 0, false
			}
			if c != 0xFF {
				continue
			}
			d, ok := next()
			if !ok {
				return 0, false
			}
			for d == 0xFF {
				if d, ok = next(); !ok {
					return 0, false
				}
			}
			if d == 0 || d >= 0xD0 && d <= 0xD7 {
				continue
			}
			if d == 0xD9 {
				return pos, true
			}
			// Another segment (progressive scans): rewind into the loop.
			hi, ok1 := next()
			lo, ok2 := next()
			if !ok1 || !ok2 {
				return 0, false
			}
			l := int64(hi)<<8 | int64(lo)
			if l < 2 || !skip(l-2) {
				return 0, false
			}
			if d != 0xDA {
				break
			}
		}
	}
}

func pngExtent(r io.ReaderAt, off, size int64) (int64, bool) {
	p := off + 8
	for i := 0; i < 1<<20; i++ {
		h := readAt(r, p, 8)
		if len(h) < 8 {
			return 0, false
		}
		n := int64(binary.BigEndian.Uint32(h))
		for _, c := range h[4:8] {
			if !(c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z') {
				return 0, false
			}
		}
		p += 12 + n
		if p > size {
			return 0, false
		}
		if string(h[4:8]) == "IEND" {
			return p - off, true
		}
	}
	return 0, false
}

func gifExtent(r io.ReaderAt, off, size int64) (int64, bool) {
	br := bufio.NewReader(io.NewSectionReader(r, off, size-off))
	var pos int64
	read := func(n int) []byte {
		b := make([]byte, n)
		k, _ := io.ReadFull(br, b)
		pos += int64(k)
		if k < n {
			return nil
		}
		return b
	}
	subBlocks := func() bool {
		for {
			l := read(1)
			if l == nil {
				return false
			}
			if l[0] == 0 {
				return true
			}
			if read(int(l[0])) == nil {
				return false
			}
		}
	}
	h := read(13)
	if h == nil {
		return 0, false
	}
	if h[10]&0x80 != 0 && read(3*(1<<(h[10]&7+1))) == nil {
		return 0, false
	}
	for {
		t := read(1)
		if t == nil {
			return 0, false
		}
		switch t[0] {
		case 0x3B:
			return pos, true
		case 0x21:
			if read(1) == nil || !subBlocks() {
				return 0, false
			}
		case 0x2C:
			d := read(9)
			if d == nil {
				return 0, false
			}
			if d[8]&0x80 != 0 && read(3*(1<<(d[8]&7+1))) == nil {
				return 0, false
			}
			if read(1) == nil || !subBlocks() {
				return 0, false
			}
		default:
			return 0, false
		}
	}
}

func bmpExtent(r io.ReaderAt, off, size int64) (int64, bool) {
	h := readAt(r, off, 30)
	if len(h) < 30 {
		return 0, false
	}
	n := int64(binary.LittleEndian.Uint32(h[2:]))
	data := binary.LittleEndian.Uint32(h[10:])
	dib := binary.LittleEndian.Uint32(h[14:])
	planes := binary.LittleEndian.Uint16(h[26:])
	bpp := binary.LittleEndian.Uint16(h[28:])
	switch dib {
	case 40, 52, 56, 108, 124:
	default:
		return 0, false
	}
	if binary.LittleEndian.Uint32(h[6:]) != 0 || planes != 1 || int64(data) >= n || n > size-off || n < 64 {
		return 0, false
	}
	switch bpp {
	case 1, 4, 8, 16, 24, 32:
	default:
		return 0, false
	}
	return n, true
}
