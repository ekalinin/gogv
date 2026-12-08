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

// Ellipse uses eight cubic arcs, as observed by comparing the pinned
// rasterizer's ellipse to explicit paths. For a stroke wider than one pixel
// it draws the nearly horizontal octants of a very wide ellipse as chords;
// the corresponding vertical octants behave the same way on tall ellipses.
// Fills keep the curves. See the measurements in the PNG change design.
func Ellipse(cx, cy, rx, ry float64, stroke bool) *Path {
	const diagonal = 0.7071067811865475244 // sqrt(1/2)
	const tangent = 0.265216489839544      // (4/3) tan(pi/16)
	octants := [...]struct{ x, y float64 }{
		{1, 0}, {diagonal, diagonal}, {0, 1}, {-diagonal, diagonal}, {-1, 0},
		{-diagonal, -diagonal}, {0, -1}, {diagonal, -diagonal}, {1, 0},
	}
	p := new(Path)
	p.MoveTo(cx+rx, cy)
	for i, a := range octants[:8] {
		b := octants[i+1]
		ex, ey := cx+float64(rx*b.x), cy+float64(ry*b.y)
		nearHorizontal := a.x == 0 || b.x == 0
		if stroke && ((nearHorizontal && rx >= 50*ry) || (!nearHorizontal && ry >= 50*rx)) {
			p.LineTo(ex, ey)
			continue
		}
		ax, ay := a.x-float64(tangent*a.y), a.y+float64(tangent*a.x)
		bx, by := b.x+float64(tangent*b.y), b.y-float64(tangent*b.x)
		p.CubicTo(cx+float64(rx*ax), cy+float64(ry*ay), cx+float64(rx*bx), cy+float64(ry*by), ex, ey)
	}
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
