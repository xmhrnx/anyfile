package detect

import (
	"bytes"
	"encoding/binary"
	"strings"
)

// refineRIFF identifies the RIFF form type.
func refineRIFF(h []byte, r *Result) bool {
	if len(h) < 12 {
		return false
	}
	set := func(label, ext, mime string, cat Category) { r.set(label, ext, mime, cat, 0.97, SrcStructure) }
	switch string(h[8:12]) {
	case "WAVE":
		set("WAVE audio", "wav", "audio/wav", CatAudio)
	case "AVI ":
		set("AVI video", "avi", "video/x-msvideo", CatVideo)
	case "WEBP":
		set("WebP image", "webp", "image/webp", CatImage)
	case "RMID":
		set("RIFF MIDI", "rmi", "audio/midi", CatAudio)
	case "ACON":
		set("Animated cursor", "ani", "application/x-navi-animation", CatImage)
	case "CDR9", "CDRA", "cdr9":
		set("CorelDRAW drawing", "cdr", "application/vnd.corel-draw", CatImage)
	case "AMV ":
		set("AMV video", "amv", "video/x-amv", CatVideo)
	case "CDXA":
		set("Video CD track", "dat", "video/mpeg", CatVideo)
	default:
		set("RIFF container ("+strings.TrimSpace(string(h[8:12]))+")", "riff", "application/octet-stream", CatData)
		r.Confidence = 0.8
	}
	return true
}

// refineFtyp maps ISO base media file brands.
func refineFtyp(h []byte, r *Result) bool {
	if len(h) < 16 || string(h[4:8]) != "ftyp" {
		return false
	}
	brand := string(h[8:12])
	n := int(binary.BigEndian.Uint32(h[:4]))
	compat := ""
	if n <= len(h) && n > 16 {
		compat = string(h[16:n])
	}
	r.detail("Brand", strings.TrimSpace(brand))
	set := func(label, ext, mime string, cat Category) { r.set(label, ext, mime, cat, 0.96, SrcStructure) }
	switch {
	case brand == "heic" || brand == "heix" || brand == "heim" || brand == "heis" || brand == "mif1" && strings.Contains(compat, "heic"):
		set("HEIC image", "heic", "image/heic", CatImage)
	case brand == "avif" || brand == "avis":
		set("AVIF image", "avif", "image/avif", CatImage)
	case brand == "mif1" || brand == "msf1":
		set("HEIF image", "heif", "image/heif", CatImage)
	case brand == "crx ":
		set("Canon RAW 3 image", "cr3", "image/x-canon-cr3", CatImage)
	case brand == "qt  ":
		set("QuickTime movie", "mov", "video/quicktime", CatVideo)
	case brand == "M4A " || brand == "M4B " || brand == "M4P ":
		set("MPEG-4 audio", "m4a", "audio/mp4", CatAudio)
	case brand == "M4V " || brand == "M4VH" || brand == "M4VP":
		set("MPEG-4 video (iTunes)", "m4v", "video/x-m4v", CatVideo)
	case strings.HasPrefix(brand, "3gp") || strings.HasPrefix(brand, "3ge") || strings.HasPrefix(brand, "3gg"):
		set("3GPP media", "3gp", "video/3gpp", CatVideo)
	case strings.HasPrefix(brand, "3g2"):
		set("3GPP2 media", "3g2", "video/3gpp2", CatVideo)
	case brand == "f4v ":
		set("Flash MP4 video", "f4v", "video/mp4", CatVideo)
	case brand == "jp2 ":
		set("JPEG 2000 image", "jp2", "image/jp2", CatImage)
	default:
		set("MPEG-4 media", "mp4", "video/mp4", CatVideo)
	}
	return true
}

func refineEBML(h []byte, r *Result) {
	if bytes.Contains(h[:min(len(h), 64)], []byte("webm")) {
		r.set("WebM video", "webm", "video/webm", CatVideo, 0.97, SrcStructure)
		return
	}
	r.set("Matroska media", "mkv", "video/x-matroska", CatVideo, 0.95, SrcStructure)
	if bytes.Contains(h[:min(len(h), 64)], []byte("matroska")) {
		r.Confidence = 0.97
	}
}

func refineOgg(h []byte, r *Result) {
	head := h[:min(len(h), 256)]
	switch {
	case bytes.Contains(head, []byte("OpusHead")):
		r.set("Ogg Opus audio", "opus", "audio/ogg", CatAudio, 0.97, SrcStructure)
	case bytes.Contains(head, []byte("\x01vorbis")):
		r.set("Ogg Vorbis audio", "ogg", "audio/ogg", CatAudio, 0.97, SrcStructure)
	case bytes.Contains(head, []byte("\x7FFLAC")):
		r.set("Ogg FLAC audio", "oga", "audio/ogg", CatAudio, 0.97, SrcStructure)
	case bytes.Contains(head, []byte("\x80theora")):
		r.set("Ogg Theora video", "ogv", "video/ogg", CatVideo, 0.97, SrcStructure)
	case bytes.Contains(head, []byte("Speex")):
		r.set("Ogg Speex audio", "spx", "audio/ogg", CatAudio, 0.95, SrcStructure)
	default:
		r.set("Ogg media", "ogg", "application/ogg", CatAudio, 0.9, SrcStructure)
	}
}
