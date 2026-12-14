package pdf

import (
	"bytes"
	"regexp"
	"strconv"
)

// scanPDF finds every "N G obj" in the file.
func scanPDF(data []byte) []*pdfObj {
	var out []*pdfObj
	locs := reObj.FindAllSubmatchIndex(data, -1)
	for _, m := range locs {
		num, _ := strconv.Atoi(string(data[m[2]:m[3]]))
		p := skipWS(data, m[1])
		o := &pdfObj{num: num}
		if bytes.HasPrefix(data[p:], []byte("<<")) {
			end := dictEnd(data, p)
			if end < 0 {
				continue
			}
			o.dict = data[p:end]
			q := skipWS(data, end)
			if bytes.HasPrefix(data[q:], []byte("stream")) {
				q += 6
				if q < len(data) && data[q] == '\r' {
					q++
				}
				if q < len(data) && data[q] == '\n' {
					q++
				}
				o.stream = streamData(data, q, o.dict, locs)
			}
		} else {
			end := bytes.Index(data[p:], []byte("endobj"))
			if end < 0 {
				continue
			}
			o.dict = data[p : p+end]
		}
		out = append(out, o)
	}
	return out
}

func streamData(data []byte, start int, dict []byte, locs [][]int) []byte {
	if m := reLength.FindSubmatch(dict); m != nil && m[2] == nil {
		n, _ := strconv.Atoi(string(m[1]))
		if end := start + n; end <= len(data) {
			if bytes.HasPrefix(data[skipWS(data, end):], []byte("endstream")) {
				return data[start:end]
			}
		}
	}
	// Indirect or wrong /Length: trust the endstream keyword instead.
	i := bytes.Index(data[start:], []byte("endstream"))
	if i < 0 {
		return nil
	}
	end := start + i
	if end > start && data[end-1] == '\n' {
		end--
	}
	if end > start && data[end-1] == '\r' {
		end--
	}
	return data[start:end]
}

func skipWS(b []byte, i int) int {
	for i < len(b) && (b[i] == ' ' || b[i] == '\r' || b[i] == '\n' || b[i] == '\t' || b[i] == '\f' || b[i] == 0) {
		i++
	}
	return i
}

// dictEnd returns the index after the ">>" closing the dict at i.
func dictEnd(b []byte, i int) int {
	depth := 0
	for i < len(b)-1 {
		switch {
		case b[i] == '(':
			i = stringEnd(b, i)
			continue
		case b[i] == '<' && b[i+1] == '<':
			depth++
			i += 2
			continue
		case b[i] == '>' && b[i+1] == '>':
			depth--
			i += 2
			if depth == 0 {
				return i
			}
			continue
		}
		i++
	}
	return -1
}

func stringEnd(b []byte, i int) int {
	depth := 0
	for ; i < len(b); i++ {
		switch b[i] {
		case '\\':
			i++
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i + 1
			}
		}
	}
	return i
}

func hasName(dict []byte, key, val string) bool {
	return regexp.MustCompile(`/` + key + `\s*/` + val + `\b`).Match(dict)
}

func intOf(re *regexp.Regexp, b []byte) (int, bool) {
	m := re.FindSubmatch(b)
	if m == nil {
		return 0, false
	}
	n, err := strconv.Atoi(string(m[1]))
	return n, err == nil
}
