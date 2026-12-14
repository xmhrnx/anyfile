package carve

import (
	"encoding/binary"
	"io"
)

func riffExtent(r io.ReaderAt, off, size int64) (int64, bool) {
	h := readAt(r, off, 12)
	if len(h) < 12 {
		return 0, false
	}
	for _, c := range h[8:12] {
		if c < 0x20 || c > 0x7E {
			return 0, false
		}
	}
	n := int64(binary.LittleEndian.Uint32(h[4:])) + 8
	if n < 12 || n > size-off {
		return 0, false
	}
	return n, true
}

func oggExtent(r io.ReaderAt, off, size int64) (int64, bool) {
	p := off
	for {
		h := readAt(r, p, 27)
		if len(h) < 27 || string(h[:4]) != "OggS" {
			break
		}
		segs := readAt(r, p+27, int(h[26]))
		if len(segs) < int(h[26]) {
			break
		}
		n := int64(27 + len(segs))
		for _, s := range segs {
			n += int64(s)
		}
		p += n
		if p >= size {
			p = size
			break
		}
	}
	if p == off {
		return 0, false
	}
	return p - off, true
}

func mp4Extent(r io.ReaderAt, off, size int64) (int64, bool) {
	p := off
	for p+8 <= size {
		h := readAt(r, p, 16)
		if len(h) < 8 {
			break
		}
		n := int64(binary.BigEndian.Uint32(h))
		for _, c := range h[4:8] {
			if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == ' ' || c == '-') {
				goto done
			}
		}
		switch n {
		case 0:
			n = size - p
		case 1:
			if len(h) < 16 {
				goto done
			}
			n = int64(binary.BigEndian.Uint64(h[8:]))
		}
		if n < 8 || p+n > size {
			goto done
		}
		p += n
	}
done:
	if p-off < 16 {
		return 0, false
	}
	return p - off, true
}
