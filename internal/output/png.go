// SPDX-License-Identifier: MIT
// Provenance: original

package output

import (
	"bytes"
	"cmp"
	"context"
	"encoding/xml"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
	"strconv"
	"strings"

	"github.com/ekalinin/gogv/internal/attrs"
	"github.com/ekalinin/gogv/internal/glyphs"
	"github.com/ekalinin/gogv/internal/layout"
	"github.com/ekalinin/gogv/internal/raster"
)

// PNG draws the graph's SVG at 96 dpi.
func PNG(ctx context.Context, res *layout.Result) ([]byte, error) {
	im, err := rasterSVG(ctx, SVG(res))
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	if err := png.Encode(&out, im); err != nil {
		return nil, err
	}
	return out.Bytes(), ctx.Err()
}

const pixelsPerPoint = 96.0 / 72

// This is the vocabulary of writeSVG. Reject additions until their drawing
// is implemented, including new presentation attributes on known elements.
var drawingAttrs = map[string]string{
	"svg": "width height viewBox xmlns xlink",
	"g":   "id class transform", "a": "title", "title": "",
	"polygon":  "points fill stroke stroke-width stroke-dasharray",
	"polyline": "points fill stroke stroke-width stroke-dasharray",
	"ellipse":  "cx cy rx ry fill stroke stroke-width stroke-dasharray",
	"path":     "d fill stroke stroke-width stroke-dasharray",
	"text":     "space text-anchor x y font-family font-weight font-style font-stretch font-size fill",
}

type svgCanvas struct {
	im     *image.NRGBA
	tx, ty float64
}

func rasterSVG(ctx context.Context, svg []byte) (*image.NRGBA, error) {
	dec := xml.NewDecoder(bytes.NewReader(svg))
	dec.Entity = xml.HTMLEntity
	var c svgCanvas
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		e, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		name := e.Name.Local
		allowed, ok := drawingAttrs[name]
		if !ok {
			return nil, fmt.Errorf("png: unknown SVG element %q", name)
		}
		a := make(map[string]string, len(e.Attr))
		for _, attr := range e.Attr {
			k := attr.Name.Local
			if !strings.Contains(" "+allowed+" ", " "+k+" ") {
				return nil, fmt.Errorf("png: unknown attribute %s on %s", k, name)
			}
			a[k] = attr.Value
		}
		if err := c.element(name, a, dec, e); err != nil {
			return nil, fmt.Errorf("png: %s: %w", name, err)
		}
	}
	if c.im == nil {
		return nil, fmt.Errorf("png: missing SVG root")
	}
	return c.im, nil
}

func number(s string) (float64, error) {
	n, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
		return 0, fmt.Errorf("invalid number %q", s)
	}
	return n, nil
}

func (c *svgCanvas) point(x, y float64) (float64, float64) {
	return (x + c.tx) * pixelsPerPoint, (y + c.ty) * pixelsPerPoint
}

func (c *svgCanvas) element(name string, a map[string]string, dec *xml.Decoder, e xml.StartElement) error {
	switch name {
	case "svg":
		w, err := number(strings.TrimSuffix(a["width"], "pt"))
		if err != nil {
			return err
		}
		h, err := number(strings.TrimSuffix(a["height"], "pt"))
		if err != nil {
			return err
		}
		w, h = math.Ceil(w*pixelsPerPoint), math.Ceil(h*pixelsPerPoint)
		if w <= 0 || h <= 0 || w > math.MaxInt32 || h > math.MaxInt32 || w*h >= float64(math.MaxInt/4) {
			return fmt.Errorf("invalid image size %.0f x %.0f", w, h)
		}
		c.im = image.NewNRGBA(image.Rect(0, 0, int(w), int(h)))
		return nil
	case "g":
		if tr := a["transform"]; tr != "" {
			_, err := fmt.Sscanf(tr, "scale(1 1) rotate(0) translate(%f %f)", &c.tx, &c.ty)
			return err
		}
		return nil
	case "a", "title":
		return nil
	}
	fill, err := pngColor(cmp.Or(a["fill"], "black"))
	if err != nil {
		return err
	}
	var p raster.Path
	var stroked *raster.Path
	switch name {
	case "text":
		x, err := number(a["x"])
		if err != nil {
			return err
		}
		y, err := number(a["y"])
		if err != nil {
			return err
		}
		size, err := number(a["font-size"])
		if err != nil {
			return err
		}
		text, err := svgText(dec, e)
		if err != nil {
			return err
		}
		x, y = c.point(x, y)
		raster.Text(c.im, fill, glyphs.Lookup(a["font-family"], a["font-weight"], a["font-style"]), size*pixelsPerPoint, x, y, a["text-anchor"], text)
		return nil
	case "ellipse":
		var v [4]float64
		for i, k := range []string{"cx", "cy", "rx", "ry"} {
			v[i], err = number(a[k])
			if err != nil {
				return err
			}
		}
		x, y := c.point(v[0], v[1])
		rx, ry := v[2]*pixelsPerPoint, v[3]*pixelsPerPoint
		p = *raster.Ellipse(x, y, rx, ry, false)
		stroked = raster.Ellipse(x, y, rx, ry, true)
	case "path", "polyline", "polygon":
		if err := c.path(&p, name, a); err != nil {
			return err
		}
	}
	p.Fill(c.im, fill)
	stroke, err := pngColor(cmp.Or(a["stroke"], "none"))
	if err != nil {
		return err
	}
	width, err := number(cmp.Or(a["stroke-width"], "1"))
	if err != nil {
		return err
	}
	var pattern []float64
	if dash := a["stroke-dasharray"]; dash != "" {
		for part := range strings.SplitSeq(dash, ",") {
			n, err := number(part)
			if err != nil || n <= 0 {
				return fmt.Errorf("invalid dash array %q", dash)
			}
			pattern = append(pattern, n*pixelsPerPoint)
		}
	}
	if stroked == nil || width*pixelsPerPoint <= 1 {
		stroked = &p
	}
	stroked.Stroke(c.im, stroke, width*pixelsPerPoint, pattern)
	return nil
}

// svgText reads the character data written by writeText. A future text
// element with nested markup needs its own drawing code.
func svgText(dec *xml.Decoder, start xml.StartElement) (string, error) {
	var text strings.Builder
	for {
		token, err := dec.Token()
		if err != nil {
			return "", err
		}
		switch t := token.(type) {
		case xml.CharData:
			text.Write(t)
		case xml.EndElement:
			if t.Name == start.Name {
				return text.String(), nil
			}
		case xml.StartElement:
			return "", fmt.Errorf("unknown text child %s", t.Name.Local)
		}
	}
}

func (c *svgCanvas) path(p *raster.Path, name string, a map[string]string) error {
	coords := a["points"]
	if name == "path" {
		start, rest, ok := strings.Cut(a["d"], "C")
		if !strings.HasPrefix(start, "M") || !ok {
			return fmt.Errorf("invalid cubic path %q", a["d"])
		}
		coords = start[1:] + " " + rest
	}
	var control [6]float64
	n := 0
	for pair := range strings.FieldsSeq(coords) {
		xs, ys, _ := strings.Cut(pair, ",")
		x, err := number(xs)
		if err != nil {
			return err
		}
		y, err := number(ys)
		if err != nil {
			return err
		}
		x, y = c.point(x, y)
		switch {
		case n == 0:
			p.MoveTo(x, y)
		case name == "path":
			i := (n - 1) % 3
			control[2*i], control[2*i+1] = x, y
			if i == 2 {
				p.CubicTo(control[0], control[1], control[2], control[3], x, y)
			}
		default:
			p.LineTo(x, y)
		}
		n++
	}
	if name == "path" && (n < 4 || (n-1)%3 != 0) {
		return fmt.Errorf("incomplete cubic curve")
	}
	if name == "polygon" {
		p.Close()
	}
	return nil
}

func pngColor(s string) (color.NRGBA, error) {
	if s == "none" {
		return color.NRGBA{}, nil
	}
	if !strings.HasPrefix(s, "#") {
		// The rasterizer paints SVG. For example, SVG green is #008000.
		if c, ok := attrs.NamedColor(s); ok && c.SVG != "" {
			s = c.SVG
		}
	}
	if len(s) == 7 && s[0] == '#' {
		if n, err := strconv.ParseUint(s[1:], 16, 24); err == nil {
			return color.NRGBA{uint8(n >> 16), uint8(n >> 8), uint8(n), 255}, nil
		}
	}
	return color.NRGBA{}, fmt.Errorf("unknown color %q", s)
}
