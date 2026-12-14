package ui

import (
	"image"
	"slices"
	"testing"

	"gioui.org/layout"
	"gioui.org/op"
	"github.com/xmhrnx/anyfile/internal/detect"
	"github.com/xmhrnx/anyfile/internal/session"
	"github.com/xmhrnx/giode/v2/ui/elements"
)

// Render through Gio so the test exercises the compiled GOX visibility rules.
func TestIdentityWhileDetecting(t *testing.T) {
	in := new(inspector)
	n := &session.Node{Name: "photo.png"}
	labels := func() []string {
		gtx := layout.Context{Ops: new(op.Ops), Constraints: layout.Constraints{Max: image.Pt(900, 1200)}}
		elements.BeginSemantics()
		in.identity(n).Layout(gtx)
		var labels []string
		for _, node := range elements.EndSemantics() {
			labels = append(labels, node.Label)
		}
		return labels
	}
	if got := labels(); !slices.Contains(got, "Analysing…") || slices.Contains(got, "Media type") {
		t.Fatalf("pending labels: %v", got)
	}
	n.Result = &detect.Result{Label: "PNG image", Ext: "png", MIME: "image/png", Category: detect.CatImage}
	if got := labels(); slices.Contains(got, "Analysing…") || !slices.Contains(got, "image/png") {
		t.Fatalf("identified labels: %v", got)
	}
}
