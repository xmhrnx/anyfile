package carve

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"io"

	"github.com/xmhrnx/anyfile/internal/settings"
)

func zipExtent(r io.ReaderAt, off, size int64) (int64, bool) {
	h := readAt(r, off, 30)
	if len(h) < 30 {
		return 0, false
	}
	nameLen := binary.LittleEndian.Uint16(h[26:])
	if ver := binary.LittleEndian.Uint16(h[4:]); ver > 63 || nameLen == 0 || nameLen > 1024 {
		return 0, false
	}
	// The right end-of-central-directory record is the one whose
	// directory ends exactly where it starts; earlier ones may belong to
	// archives stored inside this one.
	const step = 1 << 20
	var first int64 = -1
	for p := off; p < size; p += step - 22 {
		b := readAt(r, p, step)
		for j := 0; ; {
			i := bytes.Index(b[j:], []byte("PK\x05\x06"))
			if i < 0 {
				break
			}
			at := p + int64(j+i)
			j += i + 1
			e := readAt(r, at, 22)
			if len(e) < 22 {
				continue
			}
			end := at + 22 + int64(binary.LittleEndian.Uint16(e[20:]))
			if first < 0 {
				first = end
			}
			cdSize := int64(binary.LittleEndian.Uint32(e[12:]))
			cdOff := int64(binary.LittleEndian.Uint32(e[16:]))
			if off+cdOff+cdSize == at || cdOff == 0xFFFFFFFF {
				return end - off, true
			}
		}
		if len(b) < step {
			break
		}
	}
	if first > 0 {
		return first - off, true
	}
	return -1, true
}

func sevenZipExtent(r io.ReaderAt, off, size int64) (int64, bool) {
	h := readAt(r, off, 32)
	if len(h) < 32 {
		return 0, false
	}
	n := 32 + int64(binary.LittleEndian.Uint64(h[12:])) + int64(binary.LittleEndian.Uint64(h[20:]))
	if n <= 32 || n > size-off {
		return -1, true
	}
	return n, true
}

func cabExtent(r io.ReaderAt, off, size int64) (int64, bool) {
	h := readAt(r, off, 12)
	if len(h) < 12 {
		return 0, false
	}
	n := int64(binary.LittleEndian.Uint32(h[8:]))
	if n < 36 || n > size-off {
		return 0, false
	}
	return n, true
}

// countingReader feeds compress/flate a ByteReader so the gzip reader
// doesn't buffer ahead, making the consumed count exact.
type countingReader struct {
	r *bufio.Reader
	n int64
}

func (c *countingReader) Read(p []byte) (int, error) {
	// Byte-at-a-time keeps the count exact; flate prefers ReadByte anyway.
	if len(p) == 0 {
		return 0, nil
	}
	b, err := c.r.ReadByte()
	if err != nil {
		return 0, err
	}
	p[0] = b
	c.n++
	return 1, nil
}

func (c *countingReader) ReadByte() (byte, error) {
	b, err := c.r.ReadByte()
	if err == nil {
		c.n++
	}
	return b, err
}

func gzipExtent(r io.ReaderAt, off, size int64) (int64, bool) {
	h := readAt(r, off, 10)
	if len(h) < 10 || h[3]&0xE0 != 0 {
		return 0, false
	}
	cr := &countingReader{r: bufio.NewReaderSize(io.NewSectionReader(r, off, size-off), 64<<10)}
	zr, err := gzip.NewReader(cr)
	if err != nil {
		return 0, false
	}
	zr.Multistream(false)
	limit := settings.MB(settings.Get().MaxDecompressMB)
	n, err := io.Copy(io.Discard, io.LimitReader(zr, limit))
	if err != nil || n == 0 {
		return 0, false
	}
	if n >= limit {
		return -1, true
	}
	return cr.n, true
}
