package carve

import (
	"bytes"
	"io"
)

func pdfExtent(r io.ReaderAt, off, size int64) (int64, bool) {
	var last int64 = -1
	const step = 1 << 20
	for p := off + 5; p < size; p += step - 8 {
		b := readAt(r, p, step)
		if i := bytes.Index(b, []byte("%PDF-")); i >= 0 {
			b = b[:i]
			if j := bytes.LastIndex(b, []byte("%%EOF")); j >= 0 {
				last = p + int64(j) + 5
			}
			break
		}
		if j := bytes.LastIndex(b, []byte("%%EOF")); j >= 0 {
			last = p + int64(j) + 5
		}
		if len(b) < step {
			break
		}
	}
	if last < 0 {
		return -1, true
	}
	// Keep the end-of-line after %%EOF.
	t := readAt(r, last, 2)
	for _, c := range t {
		if c == '\r' || c == '\n' {
			last++
		} else {
			break
		}
	}
	return last - off, true
}
