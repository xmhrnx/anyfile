package detect

import (
	"encoding/json"
	"strings"
)

func classifyMarkup(low string, set func(string, string, string, Category, float64)) bool {
	body := low
	if strings.HasPrefix(body, "<?xml") {
		if i := strings.Index(body, "?>"); i > 0 {
			body = strings.TrimSpace(body[i+2:])
		}
	}
	for strings.HasPrefix(body, "<!--") {
		i := strings.Index(body, "-->")
		if i < 0 {
			break
		}
		body = strings.TrimSpace(body[i+3:])
	}
	switch {
	case strings.Contains(low, "<svg"):
		set("SVG vector image", "svg", "image/svg+xml", CatImage, 0.92)
	case strings.HasPrefix(body, "<!doctype html") || strings.HasPrefix(body, "<html") || strings.Contains(low[:min(len(low), 1024)], "<head") || strings.Contains(low[:min(len(low), 1024)], "<body"):
		set("HTML document", "html", "text/html", CatDocument, 0.9)
	case strings.Contains(low, "progid=\"excel.sheet\"") || strings.Contains(low, "urn:schemas-microsoft-com:office:spreadsheet"):
		set("Excel 2003 XML spreadsheet", "xml", "application/vnd.ms-excel", CatSpreadsheet, 0.9)
	case strings.Contains(low, "progid=\"word.document\"") || strings.HasPrefix(body, "<w:worddocument") || strings.HasPrefix(body, "<pkg:package"):
		set("Word XML document", "xml", "application/msword", CatDocument, 0.9)
	case strings.HasPrefix(body, "<rss"):
		set("RSS feed", "rss", "application/rss+xml", CatText, 0.92)
	case strings.HasPrefix(body, "<feed"):
		set("Atom feed", "atom", "application/atom+xml", CatText, 0.9)
	case strings.HasPrefix(body, "<plist") || strings.HasPrefix(body, "<!doctype plist"):
		set("Property list (XML)", "plist", "application/x-plist", CatData, 0.92)
	case strings.HasPrefix(body, "<gpx"):
		set("GPS track (GPX)", "gpx", "application/gpx+xml", CatData, 0.92)
	case strings.HasPrefix(body, "<kml"):
		set("KML geodata", "kml", "application/vnd.google-earth.kml+xml", CatData, 0.92)
	case strings.HasPrefix(body, "<project") && strings.Contains(low, "maven"):
		set("Maven project", "xml", "application/xml", CatCode, 0.9)
	case strings.HasPrefix(body, "<project") || strings.Contains(low, "<itemgroup"):
		set("MSBuild project", "xml", "application/xml", CatCode, 0.8)
	case strings.HasPrefix(body, "<assembly"):
		set("Windows manifest", "manifest", "application/xml", CatData, 0.85)
	case strings.HasPrefix(body, "<x:xmpmeta") || strings.HasPrefix(body, "<?xpacket"):
		set("XMP metadata", "xmp", "application/rdf+xml", CatData, 0.9)
	case strings.HasPrefix(low, "<?xml"):
		set("XML document", "xml", "application/xml", CatText, 0.88)
	default:
		return false
	}
	return true
}

func classifyJSON(trim, low string, full bool, set func(string, string, string, Category, float64)) bool {
	valid := false
	if full {
		valid = json.Valid([]byte(trim))
		if !valid {
			// JSON Lines: every line is a document.
			lines := strings.Split(trim, "\n")
			ok := len(lines) > 1
			for _, l := range lines {
				if l = strings.TrimSpace(l); l != "" && !json.Valid([]byte(l)) {
					ok = false
					break
				}
			}
			if ok {
				set("JSON Lines", "jsonl", "application/jsonl", CatData, 0.9)
				return true
			}
			return false
		}
	}
	conf := 0.75
	if valid {
		conf = 0.95
	}
	switch {
	case strings.Contains(low, `"nbformat"`):
		set("Jupyter notebook", "ipynb", "application/x-ipynb+json", CatCode, conf)
	case strings.Contains(low, `"featurecollection"`) || strings.Contains(low, `"type": "feature"`):
		set("GeoJSON", "geojson", "application/geo+json", CatData, conf)
	case strings.Contains(low, `"asset"`) && strings.Contains(low, `"gltf`) || strings.Contains(low, `"asset":{"version"`):
		set("glTF 3D model", "gltf", "model/gltf+json", CatData, conf)
	case strings.Contains(low, `"log"`) && strings.Contains(low, `"entries"`) && strings.Contains(low, `"creator"`):
		set("HTTP archive (HAR)", "har", "application/json", CatData, conf)
	case strings.Contains(low, `"$schema"`):
		set("JSON document (with schema)", "json", "application/json", CatData, conf)
	default:
		set("JSON document", "json", "application/json", CatData, conf)
	}
	return true
}

// classifyTabular spots CSV/TSV by a consistent delimiter count.
func classifyTabular(s string, set func(string, string, string, Category, float64)) bool {
	lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	if len(lines) > 50 {
		lines = lines[:50]
	}
	var use []string
	for _, l := range lines {
		if strings.TrimSpace(l) != "" {
			use = append(use, l)
		}
	}
	if len(use) > 2 {
		use = use[:len(use)-1] // the sample may cut the last line
	}
	if len(use) < 2 {
		return false
	}
	for _, d := range []struct {
		sep        string
		label, ext string
		mime       string
	}{{"\t", "Tab-separated values", "tsv", "text/tab-separated-values"}, {",", "Comma-separated values", "csv", "text/csv"}, {";", "Semicolon-separated values", "csv", "text/csv"}, {"|", "Pipe-separated values", "csv", "text/csv"}} {
		n := strings.Count(use[0], d.sep)
		if n == 0 {
			continue
		}
		ok := true
		for _, l := range use[1:] {
			if strings.Count(l, d.sep) != n {
				ok = false
				break
			}
		}
		if ok {
			set(d.label, d.ext, d.mime, CatSpreadsheet, 0.8)
			return true
		}
	}
	return false
}
