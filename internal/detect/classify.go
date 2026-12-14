package detect

import (
	"encoding/base64"
	"regexp"
	"strings"

	"github.com/xmhrnx/giode/v2/ui/i18n"
)

var (
	reEmailHeader = regexp.MustCompile(`(?mi)^(from|to|subject|date|received|message-id|mime-version|return-path|delivered-to|x-[a-z-]+):\s`)
	reSRT         = regexp.MustCompile(`(?m)^\d+\r?\n\d\d:\d\d:\d\d[,.]\d{3} --> \d\d:\d\d:\d\d`)
	reBase64      = regexp.MustCompile(`^[A-Za-z0-9+/\r\n]+=*\s*$`)
	reINISection  = regexp.MustCompile(`(?m)^\s*\[[^\]\r\n]+\]\s*$`)
	reINIKey      = regexp.MustCompile(`(?m)^\s*[\w.\- ]+\s*=`)
	reYAMLKey     = regexp.MustCompile(`(?m)^[\w\-]+:(\s|$)`)
	reMarkdown    = regexp.MustCompile(`(?m)^(#{1,6} |\* |- |\d+\. |> |` + "```" + `)`)
)

// classifyText fills r for a text file. full reports whether s is the
// whole file (so validators such as JSON can run on all of it).
func classifyText(ti textInfo, name string, full bool, r *Result) {
	s := ti.text
	trim := strings.TrimSpace(s)
	low := strings.ToLower(trim[:min(len(trim), 4096)])
	r.detail("Encoding", ti.encoding)
	if lf := strings.Count(s, "\n"); lf > 0 {
		crlf := strings.Count(s, "\r\n")
		switch {
		case crlf == lf:
			r.detail("Line endings", "CRLF (Windows)")
		case crlf == 0:
			r.detail("Line endings", "LF (Unix)")
		default:
			r.detail("Line endings", "Mixed")
		}
	}
	set := func(label, ext, mime string, cat Category, conf float64) {
		r.set(label, ext, mime, cat, conf, SrcHeuristic)
	}

	switch {
	case strings.HasPrefix(low, "<?xml") || strings.HasPrefix(low, "<svg") || strings.HasPrefix(low, "<!doctype") || strings.HasPrefix(low, "<html") || strings.HasPrefix(low, "<"):
		if classifyMarkup(low, set) {
			return
		}
	case strings.HasPrefix(trim, "{") || strings.HasPrefix(trim, "["):
		if classifyJSON(trim, low, full, set) {
			return
		}
	}

	switch {
	case strings.HasPrefix(trim, "#!"):
		line := strings.ToLower(strings.SplitN(trim, "\n", 2)[0])
		lang := map[string][2]string{
			"python": {"Python script", "py"}, "node": {"JavaScript (Node.js) script", "js"},
			"perl": {"Perl script", "pl"}, "ruby": {"Ruby script", "rb"}, "php": {"PHP script", "php"},
			"pwsh": {"PowerShell script", "ps1"}, "lua": {"Lua script", "lua"}, "deno": {"TypeScript (Deno) script", "ts"},
		}
		for k, v := range lang {
			if strings.Contains(line, k) {
				set(v[0], v[1], "text/plain", CatCode, 0.9)
				return
			}
		}
		set("Shell script", "sh", "application/x-sh", CatCode, 0.88)
	case strings.HasPrefix(low, "<?php"):
		set("PHP script", "php", "application/x-php", CatCode, 0.9)
	case strings.HasPrefix(trim, "From ") && strings.Contains(s, "\nFrom:"):
		set("Mailbox (mbox)", "mbox", "application/mbox", CatEmail, 0.85)
	case len(reEmailHeader.FindAllStringIndex(s[:min(len(s), 8192)], -1)) >= 3 && reEmailHeader.MatchString(s[:min(len(s), 200)]):
		if strings.Contains(low, "multipart/related") && strings.Contains(low, "content-location") {
			set("MHTML web archive", "mht", "multipart/related", CatDocument, 0.9)
		} else {
			set("Email message (MIME)", "eml", "message/rfc822", CatEmail, 0.88)
		}
	case strings.HasPrefix(trim, "WEBVTT"):
		set("WebVTT subtitles", "vtt", "text/vtt", CatText, 0.95)
	case reSRT.MatchString(s[:min(len(s), 2048)]):
		set("SubRip subtitles", "srt", "application/x-subrip", CatText, 0.92)
	case strings.HasPrefix(trim, "[Script Info]"):
		set("Advanced SubStation subtitles", "ass", "text/x-ssa", CatText, 0.95)
	case strings.HasPrefix(trim, "BEGIN:VCARD"):
		set("vCard contact", "vcf", "text/vcard", CatData, 0.95)
	case strings.HasPrefix(trim, "BEGIN:VCALENDAR"):
		set("iCalendar", "ics", "text/calendar", CatData, 0.95)
	case strings.HasPrefix(trim, "Windows Registry Editor") || strings.HasPrefix(trim, "REGEDIT4"):
		set("Registry script", "reg", "text/plain", CatData, 0.95)
	case strings.HasPrefix(low, "@echo off"):
		set("Windows batch script", "bat", "application/x-bat", CatCode, 0.85)
	case strings.Contains(low, "\\documentclass") || strings.Contains(low, "\\begin{document}"):
		set("LaTeX document", "tex", "application/x-tex", CatDocument, 0.9)
	case isBase64Blob(trim):
		set("Base64-encoded data", "b64", "text/plain", CatData, 0.75)
		if raw, err := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(trim[:min(len(trim), 4096)/4*4]), "")); err == nil {
			if inner := matchSig(raw); inner != nil {
				r.Label = "Base64-encoded " + inner.label
				r.note(i18n.Intl("The text decodes to {type}; explore the file to extract it.", "type", inner.label))
			}
		}
	default:
		if classifyTabular(s, set) || classifyCode(trim, name, set) {
			return
		}
		switch {
		case reINISection.MatchString(s) && len(reINIKey.FindAllString(s, 5)) >= 2:
			set("INI configuration", "ini", "text/plain", CatText, 0.75)
		case strings.HasPrefix(trim, "---") || len(reYAMLKey.FindAllString(s, 6)) >= 5 && !strings.Contains(s, "{"):
			set("YAML document", "yaml", "application/yaml", CatText, 0.6)
		case len(reMarkdown.FindAllString(s, 8)) >= 4:
			set("Markdown document", "md", "text/markdown", CatText, 0.6)
		default:
			set("Plain text", "txt", "text/plain", CatText, 0.85)
		}
	}
}

func isBase64Blob(s string) bool {
	if len(s) < 64 {
		return false
	}
	sample := s[:min(len(s), 8192)]
	if !reBase64.MatchString(sample) && !reBase64.MatchString(sample+"=") {
		// The sample may end mid-line; check just the characters.
		for _, c := range sample {
			if !(c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '+' || c == '/' || c == '=' || c == '\r' || c == '\n') {
				return false
			}
		}
	}
	// Prose never lacks spaces; base64 always does.
	return !strings.Contains(sample, " ")
}
