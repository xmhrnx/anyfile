package pdf

import (
	"bytes"
	"compress/zlib"
	"errors"
	"fmt"
	"io"
	"strings"
)

func pdfFilters(dict []byte) []string {
	i := bytes.Index(dict, []byte("/Filter"))
	if i < 0 {
		return nil
	}
	rest := dict[i+7:]
	rest = rest[skipWS(rest, 0):]
	var span []byte
	if len(rest) > 0 && rest[0] == '[' {
		j := bytes.IndexByte(rest, ']')
		if j < 0 {
			return nil
		}
		span = rest[1:j]
	} else {
		j := 1
		for j < len(rest) && !strings.ContainsRune(" /\r\n\t>[", rune(rest[j])) {
			j++
		}
		span = rest[:j]
	}
	var out []string
	for _, f := range bytes.Split(span, []byte("/")) {
		if f = bytes.TrimSpace(f); len(f) > 0 {
			out = append(out, string(f))
		}
	}
	return out
}

// pdfDecode applies the stream's decoding filters, stopping at image
// codecs that are meaningful file formats on their own.
func pdfDecode(dict, raw []byte) ([]byte, error) {
	b := raw
	for _, f := range pdfFilters(dict) {
		switch f {
		case "FlateDecode", "Fl":
			zr, err := zlib.NewReader(bytes.NewReader(b))
			if err != nil {
				return nil, fmt.Errorf("flate: %w", err)
			}
			out, err := io.ReadAll(zr)
			if err != nil && len(out) == 0 {
				return nil, fmt.Errorf("flate: %w", err)
			}
			b = out
			if pred, _ := intOf(rePred, dict); pred >= 10 {
				cols, _ := intOf(reColumns, dict)
				colors, ok := intOf(reColors, dict)
				if !ok {
					colors = 1
				}
				bpc, ok := intOf(reBPC, dict)
				if !ok {
					bpc = 8
				}
				b = unpredict(b, cols, colors*bpc)
			}
		case "ASCIIHexDecode", "AHx":
			b = hexDecode(b)
		case "ASCII85Decode", "A85":
			b = a85Decode(b)
		case "RunLengthDecode", "RL":
			b = rlDecode(b)
		case "DCTDecode", "JPXDecode", "JBIG2Decode", "CCITTFaxDecode", "DCT":
			return b, nil
		default:
			return nil, errors.New("unsupported PDF filter " + f)
		}
	}
	return b, nil
}

// unpredict reverses PNG row predictors.
func unpredict(b []byte, cols, bitsPerPixel int) []byte {
	if cols <= 0 {
		return b
	}
	bpp := max(1, bitsPerPixel/8)
	row := (cols*bitsPerPixel + 7) / 8
	var out []byte
	prev := make([]byte, row)
	for p := 0; p+1+row <= len(b); p += 1 + row {
		ft := b[p]
		cur := append([]byte(nil), b[p+1:p+1+row]...)
		for i := range cur {
			var a, c byte
			if i >= bpp {
				a, c = cur[i-bpp], prev[i-bpp]
			}
			up := prev[i]
			switch ft {
			case 1:
				cur[i] += a
			case 2:
				cur[i] += up
			case 3:
				cur[i] += byte((int(a) + int(up)) / 2)
			case 4:
				pa, pb, pc := abs(int(up)-int(c)), abs(int(a)-int(c)), abs(int(a)+int(up)-2*int(c))
				switch {
				case pa <= pb && pa <= pc:
					cur[i] += a
				case pb <= pc:
					cur[i] += up
				default:
					cur[i] += c
				}
			}
		}
		out = append(out, cur...)
		prev = cur
	}
	return out
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func hexDecode(b []byte) []byte {
	var out []byte
	hi := -1
	for _, c := range b {
		var v int
		switch {
		case c >= '0' && c <= '9':
			v = int(c - '0')
		case c >= 'a' && c <= 'f':
			v = int(c-'a') + 10
		case c >= 'A' && c <= 'F':
			v = int(c-'A') + 10
		case c == '>':
			if hi >= 0 {
				out = append(out, byte(hi<<4))
			}
			return out
		default:
			continue
		}
		if hi < 0 {
			hi = v
		} else {
			out = append(out, byte(hi<<4|v))
			hi = -1
		}
	}
	return out
}
