package detect

import (
	"bytes"
	"unicode/utf16"
	"unicode/utf8"
)

// textInfo is the outcome of the encoding analysis.
type textInfo struct {
	encoding string
	text     string // decoded sample
}

// analyzeText decides whether h looks like text and decodes it.
func analyzeText(h []byte) (textInfo, bool) {
	switch {
	case bytes.HasPrefix(h, []byte("\xEF\xBB\xBF")):
		return textInfo{"UTF-8 (BOM)", string(h[3:])}, true
	case bytes.HasPrefix(h, []byte("\xFF\xFE\x00\x00")):
		return textInfo{"UTF-32 LE", ""}, true
	case bytes.HasPrefix(h, []byte("\xFF\xFE")):
		return textInfo{"UTF-16 LE", decode16(h[2:], false)}, true
	case bytes.HasPrefix(h, []byte("\xFE\xFF")):
		return textInfo{"UTF-16 BE", decode16(h[2:], true)}, true
	}
	if len(h) == 0 {
		return textInfo{}, false
	}
	// UTF-16 without BOM: every other byte is zero for Latin text.
	if len(h) >= 16 {
		zOdd, zEven := 0, 0
		for i := 0; i+1 < len(h) && i < 4096; i += 2 {
			if h[i] == 0 {
				zEven++
			}
			if h[i+1] == 0 {
				zOdd++
			}
		}
		pairs := min(len(h), 4096) / 2
		if zOdd > pairs*9/10 && zEven < pairs/20 {
			s := decode16(h, false)
			if printableRatio(s) > 0.95 {
				return textInfo{"UTF-16 LE (no BOM)", s}, true
			}
		}
		if zEven > pairs*9/10 && zOdd < pairs/20 {
			s := decode16(h, true)
			if printableRatio(s) > 0.95 {
				return textInfo{"UTF-16 BE (no BOM)", s}, true
			}
		}
	}
	// Trim a possibly cut multibyte sequence at the end of the sample.
	sample := h
	for i := 0; i < 3 && len(sample) > 0 && !utf8.Valid(sample); i++ {
		sample = sample[:len(sample)-1]
	}
	ctrl := 0
	high := 0
	for _, c := range h {
		if c < 0x20 && c != '\n' && c != '\r' && c != '\t' && c != '\f' && c != 0x1B {
			ctrl++
		}
		if c >= 0x80 {
			high++
		}
	}
	if ctrl > len(h)/200 {
		return textInfo{}, false
	}
	if utf8.Valid(sample) {
		if high == 0 {
			return textInfo{"ASCII", string(h)}, true
		}
		return textInfo{"UTF-8", string(sample)}, true
	}
	// 8-bit legacy encodings: accept when high bytes are rare and the
	// rest is clean.
	if high < len(h)/5 {
		return textInfo{"8-bit (Windows-1252 / Latin-1)", latin1(h)}, true
	}
	return textInfo{}, false
}

func decode16(b []byte, be bool) string {
	u := make([]uint16, len(b)/2)
	for i := range u {
		if be {
			u[i] = uint16(b[2*i])<<8 | uint16(b[2*i+1])
		} else {
			u[i] = uint16(b[2*i+1])<<8 | uint16(b[2*i])
		}
	}
	return string(utf16.Decode(u))
}

func latin1(b []byte) string {
	r := make([]rune, len(b))
	for i, c := range b {
		r[i] = rune(c)
	}
	return string(r)
}

func printableRatio(s string) float64 {
	if s == "" {
		return 0
	}
	ok, n := 0, 0
	for _, c := range s {
		n++
		if c >= 0x20 || c == '\n' || c == '\r' || c == '\t' {
			ok++
		}
	}
	return float64(ok) / float64(n)
}
