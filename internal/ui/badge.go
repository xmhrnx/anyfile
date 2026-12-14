package ui

import (
	"strings"

	"github.com/xmhrnx/anyfile/internal/detect"
	"github.com/xmhrnx/anyfile/internal/session"
)

// badgeFor flags items whose real type differs from their name.
func badgeFor(n *session.Node) string {
	r := n.Result
	if r == nil || r.Ext == "" || r.Ext == "bin" || r.Category == detect.CatText && r.Ext == "txt" {
		return ""
	}
	if strings.HasSuffix(strings.ToLower(n.Name), "."+r.Ext) {
		return ""
	}
	for _, c := range r.Candidates {
		if c.Ext == n.Ext() {
			return ""
		}
	}
	return strings.ToUpper(r.Ext)
}
