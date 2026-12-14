package cfb

import (
	"fmt"
)

func (f *File) sector(n uint32) ([]byte, error) {
	off := int64(n+1) * int64(f.secSize)
	if off+int64(f.secSize) > f.size+int64(f.secSize) {
		return nil, fmt.Errorf("cfb: sector %d out of range", n)
	}
	b := make([]byte, f.secSize)
	k, err := f.r.ReadAt(b, off)
	if k == 0 && err != nil {
		return nil, err
	}
	return b, nil
}

// chain reads a FAT sector chain; limit < 0 reads it all.
func (f *File) chain(start uint32, limit int64) ([]byte, error) {
	var out []byte
	seen := map[uint32]bool{}
	for s := start; s < endOfChain-2; {
		if seen[s] {
			break
		}
		seen[s] = true
		b, err := f.sector(s)
		if err != nil {
			return out, err
		}
		out = append(out, b...)
		if limit >= 0 && int64(len(out)) >= limit {
			return out[:limit], nil
		}
		if int(s) >= len(f.fat) {
			break
		}
		s = f.fat[s]
	}
	if limit >= 0 && int64(len(out)) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (f *File) miniChain(start uint32, size int64) ([]byte, error) {
	if !f.loaded {
		f.loaded = true
		m, err := f.chain(f.miniStart, f.miniLen)
		if err != nil {
			return nil, err
		}
		f.ministrm = m
	}
	out := make([]byte, 0, size)
	seen := map[uint32]bool{}
	for s := start; s < endOfChain-2 && int64(len(out)) < size; {
		if seen[s] {
			break
		}
		seen[s] = true
		off := int(s) * f.miniSize
		if off+f.miniSize > len(f.ministrm) {
			break
		}
		out = append(out, f.ministrm[off:off+f.miniSize]...)
		if int(s) >= len(f.miniFAT) {
			break
		}
		s = f.miniFAT[s]
	}
	if int64(len(out)) > size {
		out = out[:size]
	}
	return out, nil
}
