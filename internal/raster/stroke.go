// SPDX-License-Identifier: MIT
// Provenance: gopuml internal/klimt/g2d/stroke.go

package raster

import (
	"image"
	"image/color"
	"math"
)

// polyline is a flattened subpath: points (x, y pairs) without consecutive
// duplicates; closed when the subpath ends with a close segment. Zero-length subpaths draw nothing with butt caps.
type polyline struct {
	pts    []float64
	closed bool
}

// Stroke draws the flattened Path with butt caps and SVG's miter limit of 4.
// Dashes restart at each subpath and continue across segment boundaries.
func (p *Path) Stroke(im *image.NRGBA, ink color.NRGBA, width float64, pattern []float64) {
	if width <= 0 || ink.A == 0 {
		return
	}
	st := stroker{hw: width / 2}
	for _, pl := range flattenSubpaths(p, flatness) {
		if len(pattern) > 0 {
			for _, piece := range dash(pl, pattern) {
				st.polyline(piece, false)
			}
		} else {
			st.polyline(pl.pts, pl.closed)
		}
	}
	composite(im, ink, rasterSampled(polyEdges(st.out), bounds(im)))
}

// flattenSubpaths splits a Path into flattened subpaths. A segment after a
// close starts a new subpath at the start of the closed one.
func flattenSubpaths(p *Path, tol float64) []polyline {
	var out []polyline
	var cur []float64
	var sx, sy, cx, cy float64
	open := false

	add := func(x, y float64) {
		n := len(cur)
		if n >= 2 && cur[n-2] == x && cur[n-1] == y {
			return
		}
		cur = append(cur, x, y)
	}
	flush := func(closed bool) {
		if !open {
			return
		}
		if len(cur) >= 4 {
			// The closing segment of a closed polyline is implied.
			if closed && cur[0] == cur[len(cur)-2] && cur[1] == cur[len(cur)-1] {
				cur = cur[:len(cur)-2]
			}
			out = append(out, polyline{pts: cur, closed: closed})
		}
		cur = nil
		open = false
	}
	start := func(x, y float64) {
		cur = []float64{x, y}
		open = true
	}
	at := 0
	for _, c := range p.cmds {
		pts := p.pts[at : at+2*c.points()]
		at += 2 * c.points()
		switch c {
		case cmdMove:
			flush(false)
			sx, sy, cx, cy = pts[0], pts[1], pts[0], pts[1]
			start(cx, cy)
			continue
		case cmdClose:
			if open {
				add(sx, sy)
			}
			flush(true)
			cx, cy = sx, sy
			continue
		}
		if !open {
			start(cx, cy)
		}

		switch c {
		case cmdLine:
			add(pts[0], pts[1])
			cx, cy = pts[0], pts[1]
		case cmdQuad:
			var q []float64
			q = flattenQuad(q, cx, cy, pts[0], pts[1], pts[2], pts[3], tol)
			for i := 0; i < len(q); i += 2 {
				add(q[i], q[i+1])
			}
			cx, cy = pts[2], pts[3]
		case cmdCubic:
			var q []float64
			q = flattenCubic(q, cx, cy, pts[0], pts[1], pts[2], pts[3], pts[4], pts[5], tol)
			for i := 0; i < len(q); i += 2 {
				add(q[i], q[i+1])
			}
			cx, cy = pts[4], pts[5]
		}
	}
	flush(false)
	return out
}

// dash cuts a flattened subpath into the polylines of the "on" intervals
// of a dash pattern starting with its first interval. On a closed subpath the
// closing segment is dashed too, and a dash running at the end continues
// into the first dash.
func dash(pl polyline, d []float64) [][]float64 {
	pts := pl.pts
	if pl.closed {
		pts = append(append([]float64(nil), pts...), pts[0], pts[1])
	}
	// The dash index and the length left in it.
	idx := 0
	on := true
	left := d[0]
	var pieces [][]float64
	cur := []float64{pts[0], pts[1]}
	firstDone := false // the first dash of a closed subpath is complete
	var first []float64
	emit := func() {
		if len(cur) >= 4 {
			if pl.closed && !firstDone {
				first = cur
			} else {
				pieces = append(pieces, cur)
			}
		}
		firstDone = true
		cur = nil
	}
	for i := 0; i+3 < len(pts); i += 2 {
		x0, y0, x1, y1 := pts[i], pts[i+1], pts[i+2], pts[i+3]
		dx, dy := x1-x0, y1-y0
		length := math.Sqrt(float64(dx*dx) + float64(dy*dy))
		t := 0.0
		for length-t > left {
			t += left
			f := t / length
			x, y := x0+float64(dx*f), y0+float64(dy*f)
			if on {
				cur = append(cur, x, y)
				emit()
			} else {
				cur = []float64{x, y}
				if !firstDone {
					firstDone = true
				}
			}
			idx = (idx + 1) % len(d)
			on = !on
			left = d[idx]
		}
		left -= length - t
		if on {
			cur = append(cur, x1, y1)
		}
	}
	if on && len(cur) >= 4 {
		if pl.closed && first != nil {
			// The last dash runs through the start into the first one.
			cur = append(cur, first[2:]...)
			pieces = append(pieces, cur)
			first = nil
		} else {
			pieces = append(pieces, cur)
		}
	}
	if first != nil {
		pieces = append(pieces, first)
	}
	return pieces
}

// stroker collects the polygons of a stroke.
type stroker struct {
	hw  float64
	out [][]float64
}

// add adds a polygon, oriented with a positive signed area.
func (st *stroker) add(poly ...float64) {
	area := 0.0
	n := len(poly) / 2
	for i := range n {
		j := (i + 1) % n
		area += float64(poly[2*i]*poly[2*j+1]) - float64(poly[2*j]*poly[2*i+1])
	}
	if area == 0 {
		return
	}
	if area < 0 {
		for i, j := 0, n-1; i < j; i, j = i+1, j-1 {
			poly[2*i], poly[2*j] = poly[2*j], poly[2*i]
			poly[2*i+1], poly[2*j+1] = poly[2*j+1], poly[2*i+1]
		}
	}
	st.out = append(st.out, poly)
}

// unit returns the unit direction from (x0, y0) to (x1, y1).
func unit(x0, y0, x1, y1 float64) (float64, float64) {
	dx, dy := x1-x0, y1-y0
	l := math.Sqrt(float64(dx*dx) + float64(dy*dy))
	return dx / l, dy / l
}

// polyline strokes a polyline: a quadrilateral per segment, the joins, and
// caps at the ends of an open one. Repeated points are skipped; a piece of
// zero length draws nothing.
func (st *stroker) polyline(raw []float64, closed bool) {
	pts := make([]float64, 0, len(raw))
	for i := 0; i+1 < len(raw); i += 2 {
		if n := len(pts); n >= 2 && pts[n-2] == raw[i] && pts[n-1] == raw[i+1] {
			continue
		}
		pts = append(pts, raw[i], raw[i+1])
	}
	if closed && len(pts) >= 4 && pts[0] == pts[len(pts)-2] && pts[1] == pts[len(pts)-1] {
		pts = pts[:len(pts)-2]
	}
	n := len(pts) / 2
	if n < 2 {
		return
	}
	for i := 0; i+1 < n; i++ {
		st.segment(pts[2*i], pts[2*i+1], pts[2*i+2], pts[2*i+3])
	}
	if closed {
		st.segment(pts[2*n-2], pts[2*n-1], pts[0], pts[1])
		for i := range n {
			p := (i + n - 1) % n
			q := (i + 1) % n
			st.join(pts[2*p], pts[2*p+1], pts[2*i], pts[2*i+1], pts[2*q], pts[2*q+1])
		}
		return
	}
	for i := 1; i+1 < n; i++ {
		st.join(pts[2*i-2], pts[2*i-1], pts[2*i], pts[2*i+1], pts[2*i+2], pts[2*i+3])
	}
}

// segment covers a segment with a quadrilateral of the stroke width.
func (st *stroker) segment(x0, y0, x1, y1 float64) {
	dx, dy := unit(x0, y0, x1, y1)
	nx, ny := float64(-dy*st.hw), float64(dx*st.hw)
	st.add(x0+nx, y0+ny, x1+nx, y1+ny, x1-nx, y1-ny, x0-nx, y0-ny)
}

// join covers the outer side of the turn at (x1, y1) between the segment
// from (x0, y0) and the segment to (x2, y2).
func (st *stroker) join(x0, y0, x1, y1, x2, y2 float64) {
	d0x, d0y := unit(x0, y0, x1, y1)
	d1x, d1y := unit(x1, y1, x2, y2)
	cross := float64(d0x*d1y) - float64(d0y*d1x)
	dot := float64(d0x*d1x) + float64(d0y*d1y)
	if cross == 0 && dot > 0 {
		return
	}
	hw := st.hw
	// The outer side is on the right of a left turn and on the left of a
	// right turn.
	s := hw
	if cross > 0 {
		s = -hw
	}
	o0x, o0y := float64(-d0y*s), float64(d0x*s)
	o1x, o1y := float64(-d1y*s), float64(d1x*s)
	// The tip is hw / cos(a / 2) away, a the angle between the
	// normals: within the limit when 1 + cos(a) >= 2 / limit^2.
	const limit = 4
	if 1+dot >= 2.0/(limit*limit) {
		tx, ty := x1+(o0x+o1x)/(1+dot), y1+(o0y+o1y)/(1+dot)
		st.add(x1, y1, x1+o0x, y1+o0y, tx, ty, x1+o1x, y1+o1y)
		return
	}
	st.add(x1, y1, x1+o0x, y1+o0y, x1+o1x, y1+o1y)
}
