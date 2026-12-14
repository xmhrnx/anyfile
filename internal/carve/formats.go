package carve

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"io"
)

func sqliteExtent(r io.ReaderAt, off, size int64) (int64, bool) {
	h := readAt(r, off, 100)
	if len(h) < 100 {
		return 0, false
	}
	ps := int64(binary.BigEndian.Uint16(h[16:]))
	if ps == 1 {
		ps = 65536
	}
	pages := int64(binary.BigEndian.Uint32(h[28:]))
	if ps < 512 || ps&(ps-1) != 0 {
		return 0, false
	}
	if pages == 0 || ps*pages > size-off {
		return -1, true
	}
	return ps * pages, true
}

func woffExtent(r io.ReaderAt, off, size int64) (int64, bool) {
	h := readAt(r, off, 12)
	if len(h) < 12 {
		return 0, false
	}
	n := int64(binary.BigEndian.Uint32(h[8:]))
	if n < 44 || n > size-off {
		return 0, false
	}
	return n, true
}

func sfntExtent(r io.ReaderAt, off, size int64) (int64, bool) {
	h := readAt(r, off, 12)
	if len(h) < 12 {
		return 0, false
	}
	n := int(binary.BigEndian.Uint16(h[4:]))
	if n < 4 || n > 64 {
		return 0, false
	}
	dir := readAt(r, off+12, 16*n)
	if len(dir) < 16*n {
		return 0, false
	}
	var end int64
	for i := 0; i < n; i++ {
		e := dir[16*i : 16*i+16]
		for _, c := range e[:4] {
			if c < 0x20 || c > 0x7E {
				return 0, false
			}
		}
		t := int64(binary.BigEndian.Uint32(e[8:])) + int64(binary.BigEndian.Uint32(e[12:]))
		end = max(end, t)
	}
	if end > size-off || end < 64 {
		return 0, false
	}
	return end, true
}

// swfExtent validates SWF headers. A three-letter signature turns up
// by chance in any large binary, so the movie header itself must make
// sense: a version Flash actually used, a sane length and, for
// zlib-compressed movies, a stream that really inflates.
func swfExtent(r io.ReaderAt, off, size int64) (int64, bool) {
	h := readAt(r, off, 10)
	if len(h) < 10 || h[3] < 1 || h[3] > 45 {
		return 0, false
	}
	n := int64(binary.LittleEndian.Uint32(h[4:]))
	if n < 21 || n > 1<<30 {
		return 0, false
	}
	if h[0] == 'C' {
		if h[8]&0x0F != 8 || (uint16(h[8])<<8|uint16(h[9]))%31 != 0 {
			return 0, false
		}
		zr, err := zlib.NewReader(io.NewSectionReader(r, off+8, size-off-8))
		if err != nil {
			return 0, false
		}
		body := make([]byte, 17)
		if _, err := io.ReadFull(zr, body); err != nil || !validRect(body) {
			return 0, false
		}
		return -1, true // the length is the uncompressed size
	}
	if n > size-off || !validRect(readAt(r, off+8, 17)) {
		return 0, false
	}
	return n, true
}

// validRect checks the stage rectangle that opens every SWF body: the
// field width, then xmin/ymin at zero and a plausible size.
func validRect(b []byte) bool {
	if len(b) < 2 {
		return false
	}
	nbits := int(b[0] >> 3)
	if nbits < 2 || nbits > 31 || (5+4*nbits+7)/8 > len(b) {
		return false
	}
	bit := 5
	field := func() uint64 {
		var v uint64
		for i := 0; i < nbits; i++ {
			v = v<<1 | uint64(b[bit/8]>>(7-bit%8)&1)
			bit++
		}
		return v
	}
	xmin, xmax, ymin, ymax := field(), field(), field(), field()
	return xmin == 0 && ymin == 0 && xmax > 0 && ymax > 0 && xmax < 20*8192 && ymax < 20*8192
}

func pemExtent(r io.ReaderAt, off, size int64) (int64, bool) {
	b := readAt(r, off, 64<<10)
	i := bytes.Index(b, []byte("-----END "))
	if i < 0 {
		return 0, false
	}
	j := bytes.Index(b[i+9:], []byte("-----"))
	if j < 0 {
		return 0, false
	}
	return int64(i + 9 + j + 5), true
}

func icoExtent(r io.ReaderAt, off, size int64) (int64, bool) {
	h := readAt(r, off, 6)
	if len(h) < 6 {
		return 0, false
	}
	n := int(binary.LittleEndian.Uint16(h[4:]))
	if n == 0 || n > 64 {
		return 0, false
	}
	dir := readAt(r, off+6, 16*n)
	if len(dir) < 16*n {
		return 0, false
	}
	var end int64
	for i := 0; i < n; i++ {
		e := dir[16*i:]
		if e[3] != 0 || binary.LittleEndian.Uint16(e[4:]) > 1 {
			return 0, false
		}
		sz := int64(binary.LittleEndian.Uint32(e[8:]))
		o := int64(binary.LittleEndian.Uint32(e[12:]))
		switch binary.LittleEndian.Uint16(e[6:]) { // bit count
		case 0, 1, 4, 8, 16, 24, 32:
		default:
			return 0, false
		}
		if o < int64(6+16*n) || sz < 40 || o+sz > size-off {
			return 0, false
		}
		// Each image is a PNG or a BITMAPINFOHEADER.
		img := readAt(r, off+o, 8)
		if string(img) != "\x89PNG\r\n\x1A\n" && (len(img) < 4 || binary.LittleEndian.Uint32(img) != 40) {
			return 0, false
		}
		end = max(end, o+sz)
	}
	if end > size-off {
		return 0, false
	}
	return end, true
}
