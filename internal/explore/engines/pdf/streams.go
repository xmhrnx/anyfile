package pdf

import (
	"bytes"
	"encoding/ascii85"
	"strconv"
	"strings"
	"unicode/utf16"
)

func unpackObjStm(dict, raw []byte) []*pdfObj {
	n, _ := intOf(reN, dict)
	first, ok := intOf(reFirst, dict)
	if !ok || first > len(raw) || n <= 0 || n > 100000 {
		return nil
	}
	nums := strings.Fields(string(raw[:first]))
	var out []*pdfObj
	for i := 0; i+1 < len(nums) && i/2 < n; i += 2 {
		num, err1 := strconv.Atoi(nums[i])
		off, err2 := strconv.Atoi(nums[i+1])
		if err1 != nil || err2 != nil || first+off > len(raw) {
			continue
		}
		end := len(raw)
		if i+3 < len(nums) {
			if next, err := strconv.Atoi(nums[i+3]); err == nil && first+next <= len(raw) {
				end = first + next
			}
		}
		if end < first+off {
			continue
		}
		out = append(out, &pdfObj{num: num, dict: raw[first+off : end]})
	}
	return out
}

// filespecName pulls /UF or /F out of a file specification.
func filespecName(dict []byte) string {
	for _, key := range []string{"/UF", "/F"} {
		for i := 0; ; {
			j := bytes.Index(dict[i:], []byte(key))
			if j < 0 {
				break
			}
			i += j + len(key)
			rest := dict[i:]
			rest = rest[skipWS(rest, 0):]
			if len(rest) > 0 && (rest[0] == '(' || rest[0] == '<' && (len(rest) < 2 || rest[1] != '<')) {
				if s, ok := pdfStringAt(rest); ok && s != "" {
					return s
				}
			}
		}
	}
	return ""
}

// pdfStringAt decodes a literal or hex string at the start of b.
func pdfStringAt(b []byte) (string, bool) {
	b = b[skipWS(b, 0):]
	if len(b) == 0 {
		return "", false
	}
	var raw []byte
	switch b[0] {
	case '(':
		end := stringEnd(b, 0)
		s := b[1:max(1, end-1)]
		for i := 0; i < len(s); i++ {
			if s[i] != '\\' || i+1 >= len(s) {
				raw = append(raw, s[i])
				continue
			}
			i++
			switch c := s[i]; c {
			case 'n':
				raw = append(raw, '\n')
			case 'r':
				raw = append(raw, '\r')
			case 't':
				raw = append(raw, '\t')
			case 'b':
				raw = append(raw, '\b')
			case 'f':
				raw = append(raw, '\f')
			case '\r', '\n':
			default:
				if c >= '0' && c <= '7' {
					v := 0
					k := 0
					for ; k < 3 && i+k < len(s) && s[i+k] >= '0' && s[i+k] <= '7'; k++ {
						v = v*8 + int(s[i+k]-'0')
					}
					i += k - 1
					raw = append(raw, byte(v))
				} else {
					raw = append(raw, c)
				}
			}
		}
	case '<':
		raw = hexDecode(b[1:])
	default:
		return "", false
	}
	if len(raw) >= 2 && raw[0] == 0xFE && raw[1] == 0xFF {
		u := make([]uint16, (len(raw)-2)/2)
		for i := range u {
			u[i] = uint16(raw[2+2*i])<<8 | uint16(raw[3+2*i])
		}
		return string(utf16.Decode(u)), true
	}
	return string(raw), true
}

func a85Decode(b []byte) []byte {
	b = bytes.TrimSpace(b)
	b = bytes.TrimPrefix(b, []byte("<~"))
	if i := bytes.Index(b, []byte("~>")); i >= 0 {
		b = b[:i]
	}
	out := make([]byte, len(b))
	n, _, _ := ascii85.Decode(out, b, true)
	return out[:n]
}

func rlDecode(b []byte) []byte {
	var out []byte
	for i := 0; i < len(b); {
		n := int(b[i])
		i++
		switch {
		case n == 128:
			return out
		case n < 128:
			end := min(len(b), i+n+1)
			out = append(out, b[i:end]...)
			i = end
		default:
			if i < len(b) {
				out = append(out, bytes.Repeat(b[i:i+1], 257-n)...)
			}
			i++
		}
	}
	return out
}
