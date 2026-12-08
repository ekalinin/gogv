// SPDX-License-Identifier: MIT
// Provenance: original

package conformance

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
)

// Rasterize96 keeps the SVG's transform at 96 dpi and rounds only its
// viewport up. resvg's -w and -h alone fit the drawing to a rounded size.
func Rasterize96(r Rasterizer, svg []byte) (image.Image, error) {
	w, h, ok := SVGSize(svg)
	start := bytes.Index(svg, []byte("<svg"))
	if !ok || start < 0 {
		return nil, fmt.Errorf("SVG size not found")
	}
	w, h = (4*w+2)/3, (4*h+2)/3
	var page bytes.Buffer
	fmt.Fprintf(&page, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d">`, w, h)
	page.Write(svg[start:])
	page.WriteString("</svg>")
	im, err := r.Rasterize(page.Bytes(), w, h)
	if err == nil && (im.Bounds().Dx() != w || im.Bounds().Dy() != h) {
		return nil, fmt.Errorf("reference raster size %v, want %dx%d", im.Bounds(), w, h)
	}
	return im, err
}

// comparePNGs pairs each reference SVG with one complete image in the PNG
// stream. png.Decode reads through IEND and leaves the next image untouched.
func comparePNGs(r Rasterizer, svg, data []byte) error {
	stream := bytes.NewReader(data)
	for doc := range bytes.SplitAfterSeq(svg, []byte("</svg>")) {
		doc = bytes.TrimSpace(doc)
		if len(doc) == 0 {
			continue
		}
		im, err := png.Decode(stream)
		if err != nil {
			return err
		}
		ref, err := Rasterize96(r, doc)
		if err != nil {
			return err
		}
		rb, gb := ref.Bounds(), im.Bounds()
		if err := judgeImage("png", rb.Dx(), rb.Dy(), gb.Dx(), gb.Dy(), ImageSSIM(ref, im)); err != nil {
			return err
		}
	}
	if stream.Len() != 0 {
		return fmt.Errorf("%d trailing PNG bytes", stream.Len())
	}
	return nil
}
