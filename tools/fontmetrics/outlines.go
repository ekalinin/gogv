// SPDX-License-Identifier: MIT
// Provenance: original

package main

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"os"
	"path/filepath"
)

// Each face starts with its em size and missing advance. Each mapped character
// carries the source glyph ID (for kerning), advance, and its simple contours.
// Coordinate deltas are in font units; the low bit of x marks an on-curve point.
func writeOutlines(dir, out string) error {
	var raw []byte
	word := func(v int) { raw = binary.LittleEndian.AppendUint16(raw, uint16(v)) }
	for _, name := range faces {
		data, err := os.ReadFile(filepath.Join(dir, name+".ttf"))
		if err != nil {
			return err
		}
		f, err := parseFont(data)
		if err != nil {
			return err
		}
		word(int(f.unitsPerEm))
		word(int(f.advances[0]))
		mapped := map[int]bool{}
		var chars []rune
		for r := rune(0); r <= 0x4ff; r++ {
			if r > 0x17f && r < 0x370 {
				continue
			}
			if gid := f.glyphs[r]; gid != 0 {
				chars = append(chars, r)
				mapped[int(gid)] = true
			}
		}
		word(len(chars))
		for _, r := range chars {
			gid := int(f.glyphs[r])
			word(int(r))
			word(gid)
			word(int(f.advance(r)))
			g := f.loadGlyph(gid, 0)
			word(len(g.ends))
			first := 0
			for _, last := range g.ends {
				word(last + 1 - first)
				var prevX, prevY int64
				for _, pt := range g.points[first : last+1] {
					x := int(pt.x-prevX) * 2
					if pt.on {
						x++
					}
					word(x)
					word(int(pt.y - prevY))
					prevX, prevY = pt.x, pt.y
				}
				first = last + 1
			}
		}
		pairs := kernPairs(f.tables["kern"], mapped)
		word(len(pairs))
		for _, pair := range pairs {
			for _, v := range pair {
				word(int(v))
			}
		}
	}
	var buf bytes.Buffer
	z, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		return err
	}
	if _, err = z.Write(raw); err != nil {
		return err
	}
	if err = z.Close(); err != nil {
		return err
	}
	return os.WriteFile(out, buf.Bytes(), 0644)
}

// Liberation's horizontal version-zero kerning subtables hold sorted triples
// of left glyph, right glyph and signed adjustment, all 16-bit words.
func kernPairs(data []byte, mapped map[int]bool) (pairs [][3]uint16) {
	if len(data) == 0 {
		return nil
	}
	be := binary.BigEndian
	for n, tab := int(be.Uint16(data[2:])), data[4:]; n > 0; n-- {
		if be.Uint16(tab[4:]) == 1 {
			for i := range int(be.Uint16(tab[6:])) {
				p := tab[14+6*i:]
				left, right := be.Uint16(p), be.Uint16(p[2:])
				if mapped[int(left)] && mapped[int(right)] {
					pairs = append(pairs, [3]uint16{left, right, be.Uint16(p[4:])})
				}
			}
		}
		tab = tab[be.Uint16(tab[2:]):]
	}
	return pairs
}
