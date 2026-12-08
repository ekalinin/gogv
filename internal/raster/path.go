// SPDX-License-Identifier: MIT
// Provenance: gopuml internal/klimt/g2d/geom.go

package raster

type pathCmd uint8

const (
	cmdMove pathCmd = iota
	cmdLine
	cmdQuad
	cmdCubic
	cmdClose
)

// points returns the number of points of a segment.
func (c pathCmd) points() int {
	switch c {
	case cmdMove, cmdLine:
		return 1
	case cmdQuad:
		return 2
	case cmdCubic:
		return 3
	}
	return 0
}

// Path holds a sequence of segments in pixel coordinates.
type Path struct {
	cmds []pathCmd
	pts  []float64 // x, y of each point
}

func (p *Path) MoveTo(x, y float64) {
	p.cmds = append(p.cmds, cmdMove)
	p.pts = append(p.pts, x, y)
}

func (p *Path) LineTo(x, y float64) {
	p.cmds = append(p.cmds, cmdLine)
	p.pts = append(p.pts, x, y)
}

func (p *Path) quadTo(x1, y1, x2, y2 float64) {
	p.cmds = append(p.cmds, cmdQuad)
	p.pts = append(p.pts, x1, y1, x2, y2)
}

func (p *Path) CubicTo(x1, y1, x2, y2, x3, y3 float64) {
	p.cmds = append(p.cmds, cmdCubic)
	p.pts = append(p.pts, x1, y1, x2, y2, x3, y3)
}

func (p *Path) Close() { p.cmds = append(p.cmds, cmdClose) }

// kappa is the length of the control vectors of the cubic curve that
// approximates a quarter of a unit circle, 4/3 * (sqrt(2) - 1).
const kappa = 0.5522847498307933

// Ellipse returns four cubic curves centered at (cx, cy).
func Ellipse(cx, cy, rx, ry float64) *Path {
	p := new(Path)
	dx, dy := float64(kappa*rx), float64(kappa*ry)
	p.MoveTo(cx+rx, cy)
	p.CubicTo(cx+rx, cy+dy, cx+dx, cy+ry, cx, cy+ry)
	p.CubicTo(cx-dx, cy+ry, cx-rx, cy+dy, cx-rx, cy)
	p.CubicTo(cx-rx, cy-dy, cx-dx, cy-ry, cx, cy-ry)
	p.CubicTo(cx+dx, cy-ry, cx+rx, cy-dy, cx+rx, cy)
	p.Close()
	return p
}

func quadAt(p0, p1, p2, t float64) float64 {
	u := 1 - t
	return float64(u*u*p0) + float64(2*u*t*p1) + float64(t*t*p2)
}

func cubicAt(p0, p1, p2, p3, t float64) float64 {
	u := 1 - t
	return float64(u*u*u*p0) + float64(3*u*u*t*p1) + float64(3*u*t*t*p2) + float64(t*t*t*p3)
}
