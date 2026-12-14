package fonts

import (
	"embed"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"gioui.org/font"
	"gioui.org/font/gofont"
	"gioui.org/font/opentype"
	"github.com/xmhrnx/giode/v2"
)

// Family identifies AnyFile’s registered UI typeface.
const Family = "AnyFile UI"

// notoFonts are Noto fonts, and Hind Siliguri for Bengali, cut down to
// the characters of AnyFile's translations (subset.py), so every
// language draws the same on every system: left to the system's
// fonts, Korean fell to a Windows font without real Hangul glyphs.
//
//go:embed *.ttf *.txt
var notoFonts embed.FS

// WithLicenses returns licensesJSON, which lists Go modules, with the
// bundled fonts' licenses added.
func WithLicenses(licensesJSON []byte) []byte {
	var list []map[string]string
	if err := json.Unmarshal(licensesJSON, &list); err != nil {
		return licensesJSON
	}
	for _, f := range []struct{ name, file string }{
		{"Noto Sans fonts", "OFL-Noto.txt"},
		{"Hind Siliguri font", "OFL-HindSiliguri.txt"},
	} {
		if b, err := notoFonts.ReadFile(f.file); err == nil {
			list = append(list, map[string]string{"module": f.name, "type": "OFL-1.1", "text": string(b)})
		}
	}
	b, err := json.Marshal(list)
	if err != nil {
		return licensesJSON
	}
	return b
}

// notoOrder is the order the Noto fonts are tried in. Japanese and
// Chinese share most characters but draw them differently, so the
// interface language's comes first (Load).
var notoOrder = []string{"NotoSans", "NotoSansSC", "NotoSansJP", "NotoSansKR", "NotoSansArabic",
	"NotoSansHebrew", "NotoSansDevanagari", "HindSiliguri", "NotoSansTamil", "NotoSansThai",
	"NotoSansArmenian", "NotoSansGeorgian"}

// Load prefers the platform UI font for a native feel and keeps
// the Go fonts for monospace text and as a fallback, then the Noto
// fonts for the scripts those lack. lang is the interface language.
func Load(lang string) {
	faces := []font.FontFace{}
	dir := filepath.Join(os.Getenv("WINDIR"), "Fonts")
	for _, f := range []struct {
		file   string
		weight font.Weight
		style  font.Style
	}{
		{"segoeui.ttf", font.Normal, font.Regular},
		{"seguisb.ttf", font.SemiBold, font.Regular},
		{"segoeuib.ttf", font.Bold, font.Regular},
		{"segoeuil.ttf", font.Light, font.Regular},
		{"segoeuii.ttf", font.Normal, font.Italic},
	} {
		b, err := os.ReadFile(filepath.Join(dir, f.file))
		if err != nil {
			continue
		}
		parsed, err := opentype.ParseCollection(b)
		if err != nil {
			continue
		}
		for _, p := range parsed {
			p.Font.Typeface = Family
			p.Font.Weight = f.weight
			p.Font.Style = f.style
			faces = append(faces, p)
		}
	}
	var noto []font.FontFace
	order := notoOrder
	if strings.HasPrefix(lang, "ja") {
		order = append([]string{"NotoSansJP"}, notoOrder...)
	}
	seen := map[string]bool{}
	for _, name := range order {
		if seen[name] {
			continue
		}
		seen[name] = true
		for _, w := range []struct {
			style  string
			weight font.Weight
		}{{"Regular", font.Normal}, {"Bold", font.Bold}} {
			b, err := notoFonts.ReadFile(name + "-" + w.style + ".ttf")
			if err != nil {
				continue
			}
			parsed, err := opentype.ParseCollection(b)
			if err != nil {
				continue
			}
			for _, p := range parsed {
				// The prefix keeps the system's own Noto fonts (macOS
				// ships Noto Sans Armenian and Georgian) from being
				// picked instead: font names match ignoring spaces.
				p.Font.Typeface = font.Typeface("AnyFile " + name)
				p.Font.Weight = w.weight
				noto = append(noto, p)
			}
		}
	}
	if len(faces) == 0 {
		// No Segoe UI: Noto Sans is the interface font.
		for _, p := range noto {
			if p.Font.Typeface == "AnyFile NotoSans" {
				p.Font.Typeface = Family
				faces = append(faces, p)
			}
		}
	}
	// The interface font comes first: text that names no family, like
	// giode's own components, uses the first face (the Go fonts' wide
	// hyphen showed on macOS).
	faces = append(faces, gofont.Collection()...)
	faces = append(faces, noto...)
	giode.RegisterFonts(faces)
}
