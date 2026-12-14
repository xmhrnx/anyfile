// Package pdf extracts what a user would call the contents of a PDF:
// attached files, images, embedded fonts, scripts and XMP metadata.
package pdf

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"

	"github.com/xmhrnx/anyfile/internal/detect"
	"github.com/xmhrnx/anyfile/internal/explore"
	"github.com/xmhrnx/anyfile/internal/settings"
	"github.com/xmhrnx/giode/v2/ui/i18n"
)

func init() {
	explore.Register(explore.Engine{Name: "PDF", Priority: 40, Match: func(d *detect.Result, h []byte) bool {
		return bytes.HasPrefix(h, []byte("%PDF-"))
	}, List: listPDF})
}

// The reader is deliberately small: it scans for objects instead of
// trusting the xref table, which also makes it tolerant of damaged
// files. It extracts what a user would call the "contents" of a PDF:
// attached files, images, embedded fonts, scripts and XMP metadata.

type pdfObj struct {
	num    int
	dict   []byte // the object's dictionary (or whole body for non-dicts)
	stream []byte // raw stream bytes, nil if none
}

var (
	reObj      = regexp.MustCompile(`(\d+)\s+(\d+)\s+obj\b`)
	reLength   = regexp.MustCompile(`/Length\s+(\d+)(\s+(\d+)\s+R)?`)
	reRef      = func(key string) *regexp.Regexp { return regexp.MustCompile(`/` + key + `\s+(\d+)\s+\d+\s+R`) }
	reFontFile = regexp.MustCompile(`/(FontFile[23]?)\s+(\d+)\s+\d+\s+R`)
	reFontName = regexp.MustCompile(`/FontName\s*/([^\s/<>\[\]()]+)`)
	reJS       = regexp.MustCompile(`/JS\s+(\d+)\s+\d+\s+R`)
	reEF       = regexp.MustCompile(`/EF\s*<<[^>]*?/(?:UF|F)\s+(\d+)\s+\d+\s+R`)
	reInt      = func(key string) *regexp.Regexp { return regexp.MustCompile(`/` + key + `\s+(\d+)`) }
	reWidth    = reInt("Width")
	reHeight   = reInt("Height")
	reBPC      = reInt("BitsPerComponent")
	rePred     = reInt("Predictor")
	reColumns  = reInt("Columns")
	reColors   = reInt("Colors")
	reN        = reInt("N")
	reFirst    = reInt("First")
)

func listPDF(p string, d *detect.Result) (*explore.Listing, error) {
	if limit := settings.Get().MaxPDFMB; d.Size > settings.MB(limit) {
		return nil, fmt.Errorf("larger than the %d MB PDF limit; raise it in Settings", limit)
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	objs := scanPDF(data)
	if len(objs) == 0 {
		return nil, errors.New("no PDF objects found")
	}
	l := &explore.Listing{Engine: "PDF (built-in)"}
	if bytes.Contains(data, []byte("/Encrypt")) {
		l.Notes = append(l.Notes, i18n.Intl("This PDF is encrypted; embedded streams cannot be decoded without its password."))
		return l, errors.New("encrypted PDF")
	}
	byNum := map[int]*pdfObj{}
	for _, o := range objs {
		byNum[o.num] = o
	}
	// Objects packed inside object streams (dictionaries only).
	for _, o := range objs {
		if o.stream == nil || !hasName(o.dict, "Type", "ObjStm") {
			continue
		}
		raw, err := pdfDecode(o.dict, o.stream)
		if err != nil {
			continue
		}
		for _, in := range unpackObjStm(o.dict, raw) {
			if _, ok := byNum[in.num]; !ok {
				byNum[in.num] = in
				objs = append(objs, in)
			}
		}
	}

	// Classify referenced streams.
	fileName := map[int]string{}
	fontKind := map[int]string{}
	fontName := map[int]string{}
	jsObj := map[int]bool{}
	for _, o := range objs {
		if m := reEF.FindSubmatch(o.dict); m != nil {
			n, _ := strconv.Atoi(string(m[1]))
			fileName[n] = filespecName(o.dict)
		}
		for _, m := range reFontFile.FindAllSubmatch(o.dict, -1) {
			n, _ := strconv.Atoi(string(m[2]))
			fontKind[n] = string(m[1])
			if fm := reFontName.FindSubmatch(o.dict); fm != nil {
				fontName[n] = string(fm[1])
			}
		}
		for _, m := range reJS.FindAllSubmatch(o.dict, -1) {
			n, _ := strconv.Atoi(string(m[1]))
			jsObj[n] = true
		}
		// Inline JavaScript strings.
		if i := bytes.Index(o.dict, []byte("/JS")); i >= 0 && !reJS.Match(o.dict) {
			if s, ok := pdfStringAt(o.dict[i+3:]); ok && len(s) > 0 {
				js := []byte(s)
				l.Entries = append(l.Entries, &explore.Entry{Path: fmt.Sprintf("Scripts/inline_%d.js", o.num), Size: int64(len(js)), Note: "JavaScript action", Open: explore.BytesOpener(js)})
			}
		}
	}

	images := 0
	for _, o := range objs {
		if o.stream == nil {
			continue
		}
		o := o
		switch {
		case hasName(o.dict, "Type", "EmbeddedFile") || fileName[o.num] != "":
			name := fileName[o.num]
			if name == "" {
				name = fmt.Sprintf("attachment_%d.bin", o.num)
			}
			l.Entries = append(l.Entries, lazyPDF("Attachments/"+explore.SafeName(name), "attached file", o, nil))
		case hasName(o.dict, "Subtype", "Image"):
			images++
			l.Entries = append(l.Entries, pdfImage(o, byNum))
		case fontKind[o.num] != "":
			ext := map[string]string{"FontFile": "pfb", "FontFile2": "ttf", "FontFile3": "cff"}[fontKind[o.num]]
			if hasName(o.dict, "Subtype", "OpenType") {
				ext = "otf"
			}
			name := fontName[o.num]
			if name == "" {
				name = fmt.Sprintf("font_%d", o.num)
			}
			l.Entries = append(l.Entries, lazyPDF("Fonts/"+explore.SafeName(name)+"."+ext, "embedded font", o, nil))
		case jsObj[o.num]:
			l.Entries = append(l.Entries, lazyPDF(fmt.Sprintf("Scripts/script_%d.js", o.num), "JavaScript", o, nil))
		case hasName(o.dict, "Type", "Metadata"):
			l.Entries = append(l.Entries, lazyPDF(fmt.Sprintf("Metadata/xmp_%d.xml", o.num), "XMP metadata", o, nil))
		}
	}
	if images > 0 {
		l.Notes = append(l.Notes, i18n.Intl("{count} images extracted as stored; JPEG and JPEG 2000 images are bit-exact.", "count", images))
	}
	if len(l.Entries) == 0 {
		return l, errors.New("the PDF has no attachments, images or embedded fonts")
	}
	return l, nil
}

func lazyPDF(path, note string, o *pdfObj, conv func([]byte) ([]byte, error)) *explore.Entry {
	e := &explore.Entry{Path: path, Size: -1, Note: note}
	e.Open = func() (io.ReadCloser, error) {
		b, err := pdfDecode(o.dict, o.stream)
		if err != nil {
			return nil, err
		}
		if conv != nil {
			if b, err = conv(b); err != nil {
				return nil, err
			}
		}
		return io.NopCloser(bytes.NewReader(b)), nil
	}
	return e
}
