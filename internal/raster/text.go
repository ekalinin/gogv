// SPDX-License-Identifier: MIT
// Provenance: gopuml internal/klimt/g2d/dejavu/outline.go
// Provenance: gopuml internal/klimt/g2d/text.go

package raster

import (
	"image"
	"image/color"

	"github.com/ekalinin/gogv/internal/glyphs"
)

// Text draws a kerned run on the baseline. Size and coordinates are in pixels.
func Text(im *image.NRGBA, ink color.NRGBA, face *glyphs.Face, size, x, y float64, anchor, text string) {
	scale := size / float64(face.Units)
	if anchor == "middle" || anchor == "end" {
		var prev glyphs.Glyph
		width := 0
		for _, r := range text {
			g := face.Glyph(r)
			width += int(face.Kern(prev, g)) + int(g.Advance)
			prev = g
		}
		shift := float64(float64(width) * scale)
		if anchor == "middle" {
			shift /= 2
		}
		x -= shift
	}
	var prev glyphs.Glyph
	pen := 0
	for _, r := range text {
		g := face.Glyph(r)
		pen += int(face.Kern(prev, g))
		var p Path
		for _, points := range g.Contours {
			glyphContour(&p, points, x+float64(float64(pen)*scale), y, scale)
		}
		composite(im, ink, rasterExact(fillEdges(&p), bounds(im)))
		pen += int(g.Advance)
		prev = g
	}
}

// Adjacent off-curve points imply an on-curve midpoint. The contour wraps
// around at its start, including when both the first and last are controls.
func glyphContour(p *Path, points []glyphs.Point, ox, oy, scale float64) {
	pos := func(pt glyphs.Point) (float64, float64) {
		return ox + float64(float64(pt.X)*scale), oy - float64(float64(pt.Y)*scale)
	}
	first, last := points[0], points[len(points)-1]
	sx, sy := pos(first)
	if first.On {
		points = points[1:]
	} else {
		lx, ly := pos(last)
		if last.On {
			sx, sy = lx, ly
			points = points[:len(points)-1]
		} else {
			sx, sy = (sx+lx)/2, (sy+ly)/2
		}
	}
	p.MoveTo(sx, sy)
	var cx, cy float64
	control := false
	for _, pt := range points {
		x, y := pos(pt)
		if pt.On {
			if control {
				p.quadTo(cx, cy, x, y)
			} else {
				p.LineTo(x, y)
			}
		} else {
			if control {
				p.quadTo(cx, cy, (cx+x)/2, (cy+y)/2)
			}
			cx, cy = x, y
		}
		control = !pt.On
	}
	if control {
		p.quadTo(cx, cy, sx, sy)
	}
	p.Close()
}
