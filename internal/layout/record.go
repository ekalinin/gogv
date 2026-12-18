// SPDX-License-Identifier: MIT
// Provenance: observed dot 16.1.0

package layout

import (
	"math"

	"github.com/ekalinin/gogv/internal/label"
)

// RecordField is a leaf of a record, relative to the node center.
// Each field after the first has a divider before it, which may span
// several fields when it separates groups.
type RecordField struct {
	Label                 Text
	LowerLeft, UpperRight Point
	Divider               [2]Point
}

// Center returns the center of the field relative to the node center.
func (f *RecordField) Center() Point {
	return scale(add(f.LowerLeft, f.UpperRight), 0.5)
}

type recordBox struct {
	text     Text
	children []recordBox
	w, h     float64
}

func measureRecord(r label.Record, horizontal bool, measure func(string) Text) recordBox {
	if len(r.Fields) == 0 {
		t := measure(r.Text)
		return recordBox{text: t, w: t.Width + labelMarginX, h: t.Height + labelMarginY}
	}
	var b recordBox
	for _, field := range r.Fields {
		c := measureRecord(field, !horizontal, measure)
		b.children = append(b.children, c)
		if horizontal {
			b.w += c.w
			b.h = max(b.h, c.h)
		} else {
			b.w = max(b.w, c.w)
			b.h += c.h
		}
	}
	return b
}

// place divides the box from its upper left corner. The reference adds
// whole points along the group's axis, rounding down the cumulative share.
func (b *recordBox) place(fields []RecordField, x, y, w, h float64, horizontal bool) []RecordField {
	if len(b.children) == 0 {
		return append(fields, RecordField{Label: b.text, LowerLeft: Point{x, y - h}, UpperRight: Point{x + w, y}})
	}
	extra := w - b.w
	if !horizontal {
		extra = h - b.h
	}
	used := 0.0
	for i := range b.children {
		c := &b.children[i]
		total := math.Floor(float64(i+1) * extra / float64(len(b.children)))
		share := total - used
		used = total
		start := len(fields)
		if horizontal {
			fields = c.place(fields, x, y, c.w+share, h, false)
			if i > 0 {
				fields[start].Divider = [2]Point{{x, y - h}, {x, y}}
			}
			x += c.w + share
		} else {
			fields = c.place(fields, x, y, w, c.h+share, true)
			if i > 0 {
				fields[start].Divider = [2]Point{{x, y}, {x + w, y}}
			}
			y -= c.h + share
		}
	}
	return fields
}
