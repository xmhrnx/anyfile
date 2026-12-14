package detect

import (
	"regexp"
)

var codeExts = map[string]string{
	"go": "Go source", "c": "C source", "h": "C/C++ header", "cpp": "C++ source", "cc": "C++ source", "hpp": "C++ header",
	"cs": "C# source", "java": "Java source", "kt": "Kotlin source", "py": "Python source", "js": "JavaScript source",
	"mjs": "JavaScript module", "ts": "TypeScript source", "tsx": "TypeScript JSX", "jsx": "JavaScript JSX", "rs": "Rust source",
	"rb": "Ruby source", "php": "PHP source", "swift": "Swift source", "m": "Objective-C source", "lua": "Lua source",
	"sh": "Shell script", "bash": "Bash script", "ps1": "PowerShell script", "psm1": "PowerShell module", "bat": "Batch script",
	"cmd": "Batch script", "sql": "SQL script", "css": "CSS stylesheet", "scss": "Sass stylesheet", "less": "Less stylesheet",
	"vue": "Vue component", "dart": "Dart source", "scala": "Scala source", "r": "R script", "pl": "Perl script",
	"toml": "TOML configuration", "yaml": "YAML document", "yml": "YAML document", "ini": "INI configuration", "cfg": "Configuration",
	"conf": "Configuration", "md": "Markdown document", "rst": "reStructuredText", "log": "Log file", "txt": "Plain text",
	"gradle": "Gradle script", "cmake": "CMake script", "mk": "Makefile", "asm": "Assembly source", "s": "Assembly source",
	"vb": "Visual Basic source", "vbs": "VBScript", "fs": "F# source", "hs": "Haskell source", "ex": "Elixir source",
	"erl": "Erlang source", "clj": "Clojure source", "zig": "Zig source", "nim": "Nim source", "jl": "Julia source",
	"proto": "Protocol Buffers schema", "graphql": "GraphQL schema", "tf": "Terraform configuration", "dockerfile": "Dockerfile",
	"nfo": "NFO text", "html": "HTML document", "htm": "HTML document", "xhtml": "XHTML document", "diz": "Description text", "properties": "Java properties", "env": "Environment file",
}

var codeHints = []struct {
	re    *regexp.Regexp
	label string
	ext   string
}{
	{regexp.MustCompile(`(?m)^package \w+\s*$[\s\S]*\bfunc\b`), "Go source", "go"},
	{regexp.MustCompile(`(?m)^#include\s*[<"]`), "C/C++ source", "c"},
	{regexp.MustCompile(`(?m)^using System[\w.]*;`), "C# source", "cs"},
	{regexp.MustCompile(`(?m)^(import java\.|public (final )?class \w+)`), "Java source", "java"},
	{regexp.MustCompile(`(?m)^(fn main\(\)|use std::|pub fn |impl\b)`), "Rust source", "rs"},
	{regexp.MustCompile(`(?m)^(def \w+\(.*\):|from [\w.]+ import |import \w+$|class \w+(\(.*\))?:)`), "Python source", "py"},
	{regexp.MustCompile(`(?m)^(import .* from ['"]|export (default |const |function )|const \w+ = require\()`), "JavaScript / TypeScript source", "js"},
	{regexp.MustCompile(`(?m)^\s*(function \w+\(|var \w+ = |document\.|window\.)`), "JavaScript source", "js"},
	{regexp.MustCompile(`(?mi)^(select|insert into|create table|update \w+ set|alter table)\b`), "SQL script", "sql"},
	{regexp.MustCompile(`(?m)^[.#]?[\w-]+\s*\{\s*$[\s\S]*:\s*[^;]+;`), "CSS stylesheet", "css"},
	{regexp.MustCompile(`(?m)^(param\(|\$\w+ = |Write-Host |Get-\w+)`), "PowerShell script", "ps1"},
	{regexp.MustCompile(`(?m)^\w+:.*\n\t`), "Makefile", "mk"},
	{regexp.MustCompile(`(?m)^FROM \S+(\s+AS \w+)?\s*$`), "Dockerfile", "dockerfile"},
}

func classifyCode(trim, name string, set func(string, string, string, Category, float64)) bool {
	ext := extOf(name)
	if l, ok := codeExts[ext]; ok {
		cat, conf := CatCode, 0.65
		switch ext {
		case "txt", "log", "md", "nfo", "rst":
			cat, conf = CatText, 0.85
		case "html", "htm", "xhtml":
			cat, conf = CatDocument, 0.8
		}
		set(l, ext, "text/plain", cat, conf)
		return true
	}
	sample := trim[:min(len(trim), 16384)]
	for _, h := range codeHints {
		if h.re.MatchString(sample) {
			set(h.label, h.ext, "text/plain", CatCode, 0.65)
			return true
		}
	}
	return false
}
