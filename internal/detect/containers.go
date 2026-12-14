package detect

import (
	"compress/gzip"
	"io"
	"os"
	"strings"

	"github.com/xmhrnx/anyfile/internal/codec"
)

// refineCompressed peeks into a compressed stream to spot tarballs and
// report the original name.
func refineCompressed(p string, r *Result) {
	f, err := os.Open(p)
	if err != nil {
		return
	}
	defer f.Close()
	var rd io.Reader
	switch r.Ext {
	case "gz":
		gr, err := gzip.NewReader(f)
		if err != nil {
			return
		}
		if gr.Name != "" {
			r.detail("Original name", gr.Name)
		}
		rd = gr
	case "bz2", "xz", "zst":
		cr, done, err := codec.Open(r.Ext, f)
		if err != nil {
			return
		}
		defer done()
		rd = cr
	default:
		return
	}
	head := make([]byte, 512)
	n, _ := io.ReadFull(rd, head)
	head = head[:n]
	if n >= 262 && string(head[257:262]) == "ustar" {
		r.Label = "TAR archive (" + strings.ToUpper(r.Ext) + " compressed)"
		r.Ext = "tar." + r.Ext
		r.Category = CatArchive
		return
	}
	if inner := matchSig(head); inner != nil {
		r.detail("Contains", inner.label)
	}
}

func refineISO(h []byte, r *Result) bool {
	for _, off := range []int{0x8001, 0x8801, 0x9001} {
		if len(h) >= off+5 && string(h[off:off+5]) == "CD001" {
			r.set("ISO 9660 disc image", "iso", "application/x-iso9660-image", CatDiskImage, 0.97, SrcStructure)
			vol := strings.TrimSpace(string(h[0x8028:0x8048]))
			r.detail("Volume", vol)
			return true
		}
		if len(h) >= off+5 && (string(h[off:off+5]) == "BEA01" || string(h[off:off+5]) == "NSR02" || string(h[off:off+5]) == "NSR03") {
			r.set("UDF disc image", "iso", "application/x-iso9660-image", CatDiskImage, 0.95, SrcStructure)
			return true
		}
	}
	return false
}

func refineMBR(h []byte, r *Result) bool {
	if len(h) < 512 || h[510] != 0x55 || h[511] != 0xAA {
		return false
	}
	if len(h) >= 520 && string(h[512:520]) == "EFI PART" {
		r.set("Disk image (GPT)", "img", "application/octet-stream", CatDiskImage, 0.9, SrcStructure)
		return true
	}
	if string(h[3:11]) == "NTFS    " {
		r.set("NTFS volume image", "img", "application/octet-stream", CatDiskImage, 0.9, SrcStructure)
		return true
	}
	if string(h[0x36:0x3B]) == "FAT12" || string(h[0x36:0x3B]) == "FAT16" || string(h[0x52:0x57]) == "FAT32" {
		r.set("FAT volume image", "img", "application/octet-stream", CatDiskImage, 0.9, SrcStructure)
		return true
	}
	// A plausible partition table: status bytes 0x00 or 0x80.
	for i := 0; i < 4; i++ {
		s := h[446+16*i]
		if s != 0 && s != 0x80 {
			return false
		}
	}
	if h[450] == 0 && h[466] == 0 {
		return false
	}
	r.set("Disk image (MBR)", "img", "application/octet-stream", CatDiskImage, 0.75, SrcStructure)
	return true
}
