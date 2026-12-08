// SPDX-License-Identifier: MIT
// Provenance: gopuml internal/klimt/g2d/dejavu/outline.go

package main

import "encoding/binary"

func (f font) glyphData(gid int) []byte {
	loca := f.tables["loca"]
	offset := func(i int) uint32 {
		if binary.BigEndian.Uint16(f.tables["head"][50:]) == 0 {
			return 2 * uint32(binary.BigEndian.Uint16(loca[2*i:]))
		}
		return binary.BigEndian.Uint32(loca[4*i:])
	}
	return f.tables["glyf"][offset(gid):offset(gid+1)]
}

// mulFix is FreeType's FT_MulFix: a * b / 65536 rounded half away from
// zero.
func mulFix(a, b int64) int64 {
	ab := a * b
	if ab < 0 {
		return -((-ab + 0x8000) >> 16)
	}
	return (ab + 0x8000) >> 16
}

// glyphPoint is a scaled point of a TrueType contour.
type glyphPoint struct {
	x, y int64
	on   bool
}

// glyphPoints are the contours of a glyph, y growing upward.
type glyphPoints struct {
	points []glyphPoint
	ends   []int
}

// The composite glyph flags.
const (
	argsAreWords      = 0x0001
	argsAreXYValues   = 0x0002
	haveScale         = 0x0008
	moreComponents    = 0x0020
	haveXYScale       = 0x0040
	haveTwoByTwo      = 0x0080
	scaledCompoOffset = 0x0800
)

// loadGlyph loads the points of a glyph, recursing into the
// components of a composite glyph as FreeType's TrueType loader does for
// unhinted loads.
func (f font) loadGlyph(gid, depth int) glyphPoints {
	data := f.glyphData(gid)
	if len(data) < 10 || depth > 8 {
		return glyphPoints{}
	}
	nContours := int(int16(binary.BigEndian.Uint16(data)))
	if nContours >= 0 {
		return parseSimple(data, nContours)
	}
	var base glyphPoints
	p := 10
	for {
		if p+4 > len(data) {
			break
		}
		flags := binary.BigEndian.Uint16(data[p:])
		component := int(binary.BigEndian.Uint16(data[p+2:]))
		p += 4
		var arg1, arg2 int64
		if flags&argsAreWords != 0 {
			if p+4 > len(data) {
				break
			}
			if flags&argsAreXYValues != 0 {
				arg1 = int64(int16(binary.BigEndian.Uint16(data[p:])))
				arg2 = int64(int16(binary.BigEndian.Uint16(data[p+2:])))
			} else {
				arg1 = int64(binary.BigEndian.Uint16(data[p:]))
				arg2 = int64(binary.BigEndian.Uint16(data[p+2:]))
			}
			p += 4
		} else {
			if p+2 > len(data) {
				break
			}
			if flags&argsAreXYValues != 0 {
				arg1 = int64(int8(data[p]))
				arg2 = int64(int8(data[p+1]))
			} else {
				arg1 = int64(data[p])
				arg2 = int64(data[p+1])
			}
			p += 2
		}
		// The 2x2 transform in 16.16 (FreeType reads F2Dot14 values << 2).
		xx, xy, yx, yy := int64(0x10000), int64(0), int64(0), int64(0x10000)
		f2dot14 := func(o int) int64 { return int64(int16(binary.BigEndian.Uint16(data[o:]))) << 2 }
		transformed := false
		switch {
		case flags&haveScale != 0 && p+2 <= len(data):
			xx = f2dot14(p)
			yy = xx
			p += 2
			transformed = true
		case flags&haveXYScale != 0 && p+4 <= len(data):
			xx = f2dot14(p)
			yy = f2dot14(p + 2)
			p += 4
			transformed = true
		case flags&haveTwoByTwo != 0 && p+8 <= len(data):
			xx = f2dot14(p)
			yx = f2dot14(p + 2)
			xy = f2dot14(p + 4)
			yy = f2dot14(p + 6)
			p += 8
			transformed = true
		}
		comp := f.loadGlyph(component, depth+1)
		if transformed {
			for i := range comp.points {
				x, y := comp.points[i].x, comp.points[i].y
				comp.points[i].x = mulFix(x, xx) + mulFix(y, xy)
				comp.points[i].y = mulFix(x, yx) + mulFix(y, yy)
			}
		}
		var dx, dy int64
		if flags&argsAreXYValues != 0 {
			x, y := arg1, arg2
			if transformed && flags&scaledCompoOffset != 0 {
				x, y = mulFix(arg1, xx)+mulFix(arg2, xy), mulFix(arg1, yx)+mulFix(arg2, yy)
			}
			dx, dy = x, y
		} else {
			// Point matching: the component point arg2 lands on the point
			// arg1 of the glyph built so far.
			p1, p2 := int(arg1), int(arg2)
			if p1 < len(base.points) && p2 < len(comp.points) {
				dx = base.points[p1].x - comp.points[p2].x
				dy = base.points[p1].y - comp.points[p2].y
			}
		}
		offset := len(base.points)
		for _, pt := range comp.points {
			base.points = append(base.points, glyphPoint{x: pt.x + dx, y: pt.y + dy, on: pt.on})
		}
		for _, e := range comp.ends {
			base.ends = append(base.ends, e+offset)
		}
		if flags&moreComponents == 0 {
			break
		}
	}
	return base
}

// parseSimple decodes the contours of a simple glyph record, in font
// units.
func parseSimple(g []byte, nContours int) glyphPoints {
	if nContours == 0 || len(g) < 12+2*nContours {
		return glyphPoints{}
	}
	u16 := func(o int) int { return int(binary.BigEndian.Uint16(g[o:])) }
	ends := make([]int, nContours)
	for i := range ends {
		ends[i] = u16(10 + 2*i)
	}
	nPoints := ends[nContours-1] + 1
	p := 12 + 2*nContours + u16(10+2*nContours)
	flags := make([]byte, 0, nPoints)
	for len(flags) < nPoints {
		if p >= len(g) {
			return glyphPoints{}
		}
		fl := g[p]
		p++
		flags = append(flags, fl)
		if fl&8 != 0 {
			if p >= len(g) {
				return glyphPoints{}
			}
			repeat := int(g[p])
			p++
			for range repeat {
				flags = append(flags, fl)
			}
		}
	}
	flags = flags[:nPoints]
	points := make([]glyphPoint, nPoints)
	ok := true
	coord := func(short, same byte, set func(i int, v int64)) {
		var v int64
		for i, fl := range flags {
			switch {
			case fl&short != 0:
				if p >= len(g) {
					ok = false
					return
				}
				d := int64(g[p])
				p++
				if fl&same == 0 {
					d = -d
				}
				v += d
			case fl&same == 0:
				if p+2 > len(g) {
					ok = false
					return
				}
				v += int64(int16(binary.BigEndian.Uint16(g[p:])))
				p += 2
			}
			set(i, v)
		}
	}
	coord(0x02, 0x10, func(i int, v int64) {
		points[i].x = v
		points[i].on = flags[i]&1 != 0
	})
	coord(0x04, 0x20, func(i int, v int64) { points[i].y = v })
	if !ok {
		return glyphPoints{}
	}
	return glyphPoints{points: points, ends: ends}
}
