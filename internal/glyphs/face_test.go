// SPDX-License-Identifier: MIT
// Provenance: original

package glyphs

import "testing"

func TestFaces(t *testing.T) {
	for i, f := range faces() {
		for _, r := range "AéБΩ" {
			if g := f.Glyph(r); len(g.Contours) == 0 || g.Advance == 0 {
				t.Errorf("face %d: missing %c", i, r)
			}
		}
		if g := f.Glyph('中'); len(g.Contours) != 0 || g.Advance != f.missing.Advance || g.Advance == 0 {
			t.Errorf("face %d: missing glyph %+v", i, g)
		}
	}
	for _, tt := range []struct {
		family, weight, style string
		index                 int
	}{
		{"Helvetica,sans-Serif", "bold", "", 1}, {"Helvetica,sans-serif", "bold", "", 5}, {"Liberation Sans", "bold", "", 5}, {"Arial", "", "", 0}, {"Courier,monospace", "", "oblique", 10},
	} {
		if Lookup(tt.family, tt.weight, tt.style) != &faces()[tt.index] {
			t.Errorf("incorrect face for %+v", tt)
		}
	}
	f := Lookup("Times,serif", "", "")
	if k := f.Kern(f.Glyph('A'), f.Glyph('V')); k >= 0 {
		t.Errorf("AV kerning = %d", k)
	}
}
