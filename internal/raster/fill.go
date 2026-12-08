// SPDX-License-Identifier: MIT
// Provenance: gopuml internal/klimt/g2d/image.go
// Provenance: gopuml internal/klimt/g2d/graphics.go

package raster

import (
	"image"
	"image/color"
)

// flatness is the maximum curve approximation error in device pixels.
const flatness = 1.0 / 32

func bounds(im *image.NRGBA) irect {
	b := im.Bounds()
	return irect{b.Min.X, b.Min.Y, b.Max.X, b.Max.Y}
}

func (p *Path) Fill(im *image.NRGBA, ink color.NRGBA) {
	if ink.A != 0 {
		composite(im, ink, rasterSampled(fillEdges(p), bounds(im)))
	}
}

// composite blends solid paint through the coverage mask with 8-bit SrcOver.
func composite(im *image.NRGBA, ink color.NRGBA, m *mask) {
	if m == nil {
		return
	}
	for y := m.r.y0; y < m.r.y1; y++ {
		for x := m.r.x0; x < m.r.x1; x++ {
			a := (int(ink.A)*int(m.at(x, y)) + 127) / 255
			if a == 0 {
				continue
			}
			c := ink
			if a < 255 {
				d := im.NRGBAAt(x, y)
				da := (int(d.A)*(255-a) + 127) / 255
				mix := func(s, t uint8) uint8 { return uint8((int(s)*a + int(t)*da + (a+da)/2) / (a + da)) }
				c = color.NRGBA{mix(c.R, d.R), mix(c.G, d.G), mix(c.B, d.B), uint8(a + da)}
			}
			im.SetNRGBA(x, y, c)
		}
	}
}
