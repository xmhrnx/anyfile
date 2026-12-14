package ui

import (
	"github.com/xmhrnx/anyfile/internal/detect"
)

func dash(s string, empty bool) string {
	if empty {
		return tr("None")
	}
	return s
}

func engineText(r *detect.Result) string {
	switch r.Source {
	case detect.SrcSignature:
		return tr("Built-in signature database")
	case detect.SrcStructure:
		return tr("Built-in structural analysis")
	case detect.SrcTrID:
		return "TrID"
	case detect.SrcMagika:
		return tr("Magika (deep-learning model)")
	}
	var asked []string
	if r.MagikaRan {
		asked = append(asked, "Magika")
	}
	if r.TrIDRan {
		asked = append(asked, "TrID")
	}
	switch len(asked) {
	case 1:
		return tr("AnyFile heuristics ({engine} consulted)", "engine", asked[0])
	case 2:
		return tr("AnyFile heuristics ({engine} and {engine2} consulted)", "engine", asked[0], "engine2", asked[1])
	}
	return tr("AnyFile heuristics")
}

func entropyWord(e float64) string {
	switch {
	case e > 7.9:
		return "compressed or encrypted"
	case e > 7:
		return "dense binary"
	case e > 5:
		return "mixed"
	case e > 3:
		return "text-like"
	}
	return "sparse"
}
