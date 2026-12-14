package pdf

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"regexp"
	"strconv"
	"strings"

	"github.com/xmhrnx/anyfile/internal/explore"
)

func pdfImage(o *pdfObj, byNum map[int]*pdfObj) *explore.Entry {
	filters := pdfFilters(o.dict)
	last := ""
	if len(filters) > 0 {
		last = filters[len(filters)-1]
	}
	w, _ := intOf(reWidth, o.dict)
	h, _ := intOf(reHeight, o.dict)
	note := fmt.Sprintf("%dx%d", w, h)
	base := fmt.Sprintf("Images/image_%d", o.num)
	switch last {
	case "DCTDecode":
		return lazyPDF(base+".jpg", note+" JPEG", o, nil)
	case "JPXDecode":
		return lazyPDF(base+".jp2", note+" JPEG 2000", o, nil)
	case "JBIG2Decode":
		return lazyPDF(base+".jb2", note+" JBIG2", o, nil)
	case "CCITTFaxDecode":
		return lazyPDF(base+".g4", note+" CCITT fax data", o, nil)
	}
	comps := colorComponents(o.dict, byNum)
	bpc, _ := intOf(reBPC, o.dict)
	if comps == 0 || bpc != 8 || w <= 0 || h <= 0 {
		return lazyPDF(base+".raw", note+" raw pixel data", o, nil)
	}
	return lazyPDF(base+".png", note+" (converted to PNG)", o, func(b []byte) ([]byte, error) {
		return pixelsToPNG(b, w, h, comps)
	})
}

func colorComponents(dict []byte, byNum map[int]*pdfObj) int {
	s := string(dict)
	switch {
	case strings.Contains(s, "/DeviceRGB") || strings.Contains(s, "/CalRGB"):
		return 3
	case strings.Contains(s, "/DeviceGray") || strings.Contains(s, "/CalGray"):
		return 1
	case strings.Contains(s, "/DeviceCMYK"):
		return 4
	case strings.Contains(s, "/Indexed"):
		return 0
	}
	if m := regexp.MustCompile(`/ICCBased\s+(\d+)\s+\d+\s+R`).FindStringSubmatch(s); m != nil {
		n, _ := strconv.Atoi(m[1])
		if ref := byNum[n]; ref != nil {
			if c, ok := intOf(reN, ref.dict); ok {
				return c
			}
		}
	}
	if m := reRef("ColorSpace").FindStringSubmatch(s); m != nil {
		n, _ := strconv.Atoi(m[1])
		if ref := byNum[n]; ref != nil && ref.num != 0 {
			return colorComponents(ref.dict, map[int]*pdfObj{})
		}
	}
	return 0
}

func pixelsToPNG(b []byte, w, h, comps int) ([]byte, error) {
	if len(b) < w*h*comps {
		return nil, errors.New("image data is shorter than its dimensions")
	}
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := (y*w + x) * comps
			var c color.NRGBA
			switch comps {
			case 1:
				c = color.NRGBA{b[i], b[i], b[i], 255}
			case 3:
				c = color.NRGBA{b[i], b[i+1], b[i+2], 255}
			case 4:
				k := 255 - int(b[i+3])
				c = color.NRGBA{uint8((255 - int(b[i])) * k / 255), uint8((255 - int(b[i+1])) * k / 255), uint8((255 - int(b[i+2])) * k / 255), 255}
			default:
				return nil, errors.New("unsupported colour space")
			}
			img.SetNRGBA(x, y, c)
		}
	}
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
