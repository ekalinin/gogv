// SPDX-License-Identifier: MIT
// Provenance: original

package raster

import (
	"github.com/ekalinin/gogv/internal/glyphs"
	"image"
	"image/color"
	"testing"
)

var black = color.NRGBA{A: 255}

func TestNonzeroCoverage(t *testing.T) {
	im := image.NewNRGBA(image.Rect(0, 0, 10, 10))
	var p Path
	for _, x := range []float64{1.5, 3.5} {
		p.MoveTo(x, 1)
		p.LineTo(x+4, 1)
		p.LineTo(x+4, 5)
		p.LineTo(x, 5)
		p.Close()
	}
	p.Fill(im, black)
	for _, x := range []int{2, 3, 4, 5, 6} {
		if a := im.NRGBAAt(x, 2).A; a != 255 {
			t.Errorf("x=%d: alpha %d", x, a)
		}
	}
	if a := im.NRGBAAt(1, 2).A; a < 126 || a > 129 {
		t.Errorf("edge alpha %d", a)
	}
	if a := im.NRGBAAt(8, 2).A; a != 0 {
		t.Errorf("outside alpha %d", a)
	}
}

func TestStroke(t *testing.T) {
	im := image.NewNRGBA(image.Rect(0, 0, 20, 8))
	var p Path
	p.MoveTo(1, 3.5)
	p.LineTo(5, 3.5)
	p.LineTo(19, 3.5)
	p.Stroke(im, black, 3, []float64{1, 5})
	for y := range 8 {
		for x := range 20 {
			var want uint8
			if y >= 2 && y <= 4 && x%6 == 1 && x < 19 {
				want = 255
			}
			if a := im.NRGBAAt(x, y).A; a != want {
				t.Fatalf("(%d,%d) alpha %d, want %d", x, y, a, want)
			}
		}
	}
	var st = stroker{hw: 1}
	st.join(1, 1, 10, 1, 1, 2)
	if len(st.out) != 1 || len(st.out[0]) != 6 {
		t.Errorf("sharp join should bevel: %v", st.out)
	}
}

func TestCenteredKernedText(t *testing.T) {
	f := glyphs.Lookup("Times", "", "")
	im := image.NewNRGBA(image.Rect(0, 0, 200, 80))
	Text(im, black, f, 64, 100, 65, "middle", "AV")
	left, right := 200, 0
	for y := range 80 {
		for x := range 200 {
			if im.NRGBAAt(x, y).A != 0 {
				left = min(left, x)
				right = max(right, x)
			}
		}
	}
	advances := float64(f.Glyph('A').Advance+f.Glyph('V').Advance) * 64 / float64(f.Units)
	if right <= left || float64(right-left+1) >= advances || left+right < 197 || left+right > 203 {
		t.Errorf("ink [%d,%d], advances %.2f, anchor 100", left, right, advances)
	}
}
