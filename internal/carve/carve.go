// Package carve finds files embedded anywhere inside another file by
// their signatures and works out where each one ends, the way forensic
// carvers do. It is AnyFile's last resort when no format-aware explorer
// understands a file, and a "deep scan" on demand for any file.
package carve

import (
	"bytes"
	"io"
	"sort"
)

// Hit is one embedded object.
type Hit struct {
	Off    int64
	Len    int64 // bytes; exact unless Approx
	Approx bool  // the end could not be determined; Len runs to the next object
	Ext    string
	Label  string
}

type spec struct {
	magic     string
	at        int // offset of magic from the object start
	ext       string
	label     string
	container bool // compressed or structured payload: don't look inside
	extent    func(r io.ReaderAt, off, size int64) (int64, bool)
}

var specs = []spec{
	{"\xFF\xD8\xFF", 0, "jpg", "JPEG image", false, jpegExtent},
	{"\x89PNG\r\n\x1A\n", 0, "png", "PNG image", true, pngExtent},
	{"GIF89a", 0, "gif", "GIF image", true, gifExtent},
	{"GIF87a", 0, "gif", "GIF image", true, gifExtent},
	{"BM", 0, "bmp", "BMP image", true, bmpExtent},
	{"%PDF-", 0, "pdf", "PDF document", true, pdfExtent},
	{"PK\x03\x04", 0, "zip", "ZIP archive", true, zipExtent},
	{"7z\xBC\xAF\x27\x1C", 0, "7z", "7-Zip archive", true, sevenZipExtent},
	{"Rar!\x1A\x07", 0, "rar", "RAR archive", true, nil},
	{"MSCF\x00\x00\x00\x00", 0, "cab", "Cabinet archive", true, cabExtent},
	{"\x1F\x8B\x08", 0, "gz", "GZIP data", true, gzipExtent},
	{"BZh91AY&SY", 0, "bz2", "BZIP2 data", true, nil},
	{"\xFD7zXZ\x00", 0, "xz", "XZ data", true, nil},
	{"\x28\xB5\x2F\xFD", 0, "zst", "Zstandard data", true, nil},
	{"\xD0\xCF\x11\xE0\xA1\xB1\x1A\xE1", 0, "ole", "OLE compound file", true, nil},
	{"MZ", 0, "exe", "Windows executable", false, peExtent},
	{"\x7FELF", 0, "elf", "ELF executable", false, elfExtent},
	{"RIFF", 0, "riff", "RIFF media", true, riffExtent},
	{"OggS\x00\x02", 0, "ogg", "Ogg media", true, oggExtent},
	{"fLaC", 0, "flac", "FLAC audio", true, nil},
	{"ftyp", 4, "mp4", "MPEG-4 media", true, mp4Extent},
	{"SQLite format 3\x00", 0, "sqlite", "SQLite database", true, sqliteExtent},
	{"wOFF", 0, "woff", "WOFF font", true, woffExtent},
	{"wOF2", 0, "woff2", "WOFF2 font", true, woffExtent},
	{"OTTO", 0, "otf", "OpenType font", true, sfntExtent},
	{"\x00\x01\x00\x00\x00", 0, "ttf", "TrueType font", true, sfntExtent},
	{"FWS", 0, "swf", "Flash movie", true, swfExtent},
	{"CWS", 0, "swf", "Flash movie", true, swfExtent},
	{"-----BEGIN ", 0, "pem", "PEM block", false, pemExtent},
	{"\x00\x00\x01\x00", 0, "ico", "Windows icon", true, icoExtent},
}

// Options bound a scan.
type Options struct {
	Limit    int   // maximum hits (default 500)
	SkipSelf bool  // drop an object at offset 0 spanning the whole input
	MinSize  int64 // smallest object to report (default 48)
}

type cand struct {
	off int64
	s   *spec
}

// Scan searches r for embedded objects.
func Scan(r io.ReaderAt, size int64, opt Options) []Hit {
	if opt.Limit == 0 {
		opt.Limit = 500
	}
	if opt.MinSize == 0 {
		opt.MinSize = 48
	}
	const chunk = 8 << 20
	const overlap = 32
	buf := make([]byte, chunk+overlap)
	var cands []cand
	for base := int64(0); base < size; base += chunk {
		n, _ := r.ReadAt(buf[:min(int64(len(buf)), size-base)], base)
		b := buf[:n]
		for i := range specs {
			s := &specs[i]
			m := []byte(s.magic)
			for j := 0; ; {
				k := bytes.Index(b[j:], m)
				if k < 0 {
					break
				}
				pos := int64(j + k)
				j += k + 1
				if pos >= chunk && base+chunk < size {
					break // the next chunk sees it
				}
				start := base + pos - int64(s.at)
				if start < 0 {
					continue
				}
				cands = append(cands, cand{start, s})
			}
		}
		if len(cands) > opt.Limit*50 {
			break
		}
	}
	sort.SliceStable(cands, func(i, j int) bool { return cands[i].off < cands[j].off })

	var hits []Hit
	var covered int64 // end of the last container: hits inside it are noise
	for _, c := range cands {
		if c.off < covered {
			continue
		}
		var n int64 = -1
		if c.s.extent != nil {
			l, ok := c.s.extent(r, c.off, size)
			if !ok {
				continue
			}
			n = l
		} else if !plausible(r, c) {
			continue
		}
		h := Hit{Off: c.off, Len: n, Ext: c.s.ext, Label: c.s.label}
		if n < 0 {
			h.Approx = true
		} else if n < opt.MinSize && c.s.ext != "pem" {
			continue
		}
		// Only an object with a known end hides what lies inside it; an
		// open-ended one must not swallow the rest of the file.
		if c.s.container && n > 0 {
			covered = c.off + n
		}
		if len(hits) > 0 && hits[len(hits)-1].Off == h.Off {
			continue
		}
		hits = append(hits, h)
		if len(hits) >= opt.Limit {
			break
		}
	}
	// Close open-ended objects at the next object or the end.
	for i := range hits {
		if hits[i].Len < 0 {
			end := size
			if i+1 < len(hits) {
				end = hits[i+1].Off
			}
			hits[i].Len = end - hits[i].Off
		}
		if hits[i].Off+hits[i].Len > size {
			hits[i].Len = size - hits[i].Off
		}
	}
	if opt.SkipSelf && len(hits) > 0 && hits[0].Off == 0 && hits[0].Len >= size-16 {
		hits = hits[1:]
	}
	return hits
}

// plausible guards signatures with no length logic against noise.
func plausible(r io.ReaderAt, c cand) bool {
	h := make([]byte, 0x40)
	n, _ := r.ReadAt(h, c.off)
	h = h[:n]
	switch c.s.ext {
	case "rar":
		return n >= 8 && (h[6] == 0 || h[6] == 1)
	case "ole":
		return n >= 0x20 && (h[0x1E] == 9 || h[0x1E] == 12) && h[0x18] == 0x3E
	case "flac":
		// The first metadata block must be a 34-byte STREAMINFO.
		return n >= 8 && h[4]&0x7F == 0 && h[5] == 0 && h[6] == 0 && h[7] == 34
	case "zst":
		// Frame header descriptor: the reserved bit is always clear.
		return n >= 5 && h[4]&0x08 == 0
	case "xz":
		// Stream flags: a zero byte, a known check type, then CRC32.
		return n >= 12 && h[6] == 0 && (h[7] == 0 || h[7] == 1 || h[7] == 4 || h[7] == 10)
	}
	return true
}

func readAt(r io.ReaderAt, off int64, n int) []byte {
	b := make([]byte, n)
	k, _ := r.ReadAt(b, off)
	return b[:k]
}
