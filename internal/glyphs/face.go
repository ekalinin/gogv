// SPDX-License-Identifier: MIT
// Provenance: original

package glyphs

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"io"
	"strings"
	"sync"
)

// Point is a quadratic contour point in font units, with y growing upward.
type Point struct {
	X, Y int16
	On   bool
}

type Glyph struct {
	Contours [][]Point
	Advance  uint16
	id       uint16
}

type Face struct {
	Units   uint16
	missing Glyph
	glyphs  map[rune]Glyph
	pairs   map[[2]uint16]int16
}

func (f *Face) Glyph(r rune) Glyph {
	if g, ok := f.glyphs[r]; ok {
		return g
	}
	return f.missing
}

func (f *Face) Kern(left, right Glyph) int16 { return f.pairs[[2]uint16{left.id, right.id}] }

// Lookup resolves the font attributes written by the SVG renderer with
// Liberation as the only available font collection.
func Lookup(family, weight, style string) *Face {
	i := 0
	for entry := range strings.SplitSeq(family, ",") {
		name := strings.TrimSpace(entry)
		switch {
		case name == "sans-serif", strings.EqualFold(name, "Liberation Sans"):
			i = 4
		case name == "monospace", strings.EqualFold(name, "Liberation Mono"):
			i = 8
		case name == "serif", strings.EqualFold(name, "Liberation Serif"):
			i = 0
		default:
			continue
		}
		break
	}
	if weight == "bold" {
		i++
	}
	if style == "italic" || style == "oblique" {
		i += 2
	}
	return &faces()[i]
}

var faces = sync.OnceValue(decode)

// decode reads only the embedded, generation-checked tables. A malformed
// table is a build error.
func decode() *[12]Face {
	z, err := gzip.NewReader(bytes.NewReader(outlines))
	if err != nil {
		panic(err)
	}
	data, err := io.ReadAll(z)
	if err != nil {
		panic(err)
	}
	if err := z.Close(); err != nil {
		panic(err)
	}
	word := func() uint16 {
		v := binary.LittleEndian.Uint16(data)
		data = data[2:]
		return v
	}
	var out [12]Face
	for i := range out {
		f := &out[i]
		f.Units = word()
		f.missing.Advance = word()
		n := word()
		f.glyphs = make(map[rune]Glyph, n)
		for range n {
			r := rune(word())
			g := Glyph{id: word(), Advance: word(), Contours: make([][]Point, word())}
			for j := range g.Contours {
				points := make([]Point, word())
				var x, y int16
				for k := range points {
					dx := int16(word())
					x += dx >> 1
					y += int16(word())
					points[k] = Point{x, y, dx&1 != 0}
				}
				g.Contours[j] = points
			}
			f.glyphs[r] = g
		}
		n = word()
		f.pairs = make(map[[2]uint16]int16, n)
		for range n {
			pair := [2]uint16{word(), word()}
			f.pairs[pair] = int16(word())
		}
	}
	if len(data) != 0 {
		panic("glyphs: trailing outline data")
	}
	return &out
}
