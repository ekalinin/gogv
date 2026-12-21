// SPDX-License-Identifier: MIT
// Provenance: doc https://graphviz.org/doc/info/attrs.html
// Provenance: doc https://graphviz.org/docs/attr-types/bool/
// Provenance: observed dot 16.1.0

package layout

import (
	"cmp"
	"strconv"
	"strings"

	"github.com/ekalinin/gogv/internal/attrs"
	"github.com/ekalinin/gogv/internal/graph"
)

// pointsPerInch converts the inches of the size attributes to points.
const pointsPerInch = 72

// parseNumber reads the longest prefix of s that is a number, as the
// reference reads numeric attributes, and reports whether there was one.
func parseNumber(s string) (float64, bool) {
	s = strings.TrimLeft(s, " \t\n")
	end := 0
	seenDigit, seenDot, seenExp := false, false, false
	for end < len(s) {
		c := s[end]
		switch {
		case c >= '0' && c <= '9':
			seenDigit = true
		case (c == '+' || c == '-') && (end == 0 || s[end-1] == 'e' || s[end-1] == 'E'):
		case c == '.' && !seenDot && !seenExp:
			seenDot = true
		case (c == 'e' || c == 'E') && seenDigit && !seenExp:
			seenExp = true
		default:
			goto done
		}
		end++
	}
done:
	for end > 0 {
		if v, err := strconv.ParseFloat(s[:end], 64); err == nil {
			return v, true
		}
		end--
	}
	return 0, false
}

// number returns a numeric attribute value, def when it is empty or not a
// number, and min when it is smaller.
func number(v graph.Value, def, min float64) float64 {
	f, ok := parseNumber(v.S)
	if !ok {
		return def
	}
	return max(f, min)
}

// boolean reads a boolean attribute: "true", "yes" or a non-zero integer is
// true, "false", "no" or zero false, anything else def.
func boolean(v graph.Value, def bool) bool {
	s := strings.ToLower(strings.TrimSpace(v.S))
	switch s {
	case "true", "yes":
		return true
	case "false", "no":
		return false
	}
	if n, err := strconv.Atoi(s); err == nil {
		return n != 0
	}
	return def
}

// supported returns the value when gogv supports it for the attribute, or
// def otherwise.
func supported(k graph.Kind, name string, v graph.Value, def string) string {
	if v.S == "" || v.HTML || !attrs.IsSupported(k, name, v.S) {
		return def
	}
	return v.S
}

func nodeValue(g *graph.Graph, n *graph.Node, name string) graph.Value {
	v, _ := n.Attr(g, name)
	return v
}

func edgeValue(g *graph.Graph, e *graph.Edge, name string) graph.Value {
	v, _ := e.Attr(g, name)
	return v
}

func graphValue(g *graph.Graph, name string) graph.Value {
	v, _ := g.Attr(name)
	return v
}

// isSet reports whether an attribute has a value.
func isSet(v graph.Value) bool { return v.S != "" }

// DrawingStyle holds the attributes used to draw an object. Plain keeps
// the style list as written, xdot emits the explicit line styles in order.
type DrawingStyle struct {
	Style                      string
	LineStyles                 []string
	Invisible, Filled, Rounded bool
	Color, FillColor           string
	PenWidth                   float64 // drawing width in points
	colorSet, widthSet         bool
}

func drawingStyle(k graph.Kind, value func(string) graph.Value) DrawingStyle {
	color := supported(k, "color", value("color"), "")
	style := supported(k, "style", value("style"), "")
	s := DrawingStyle{
		Style: cmp.Or(style, "solid"),
		Color: cmp.Or(color, "black"), colorSet: color != "",
		PenWidth: 1,
	}
	if k != graph.EdgeKind {
		s.FillColor = supported(k, "fillcolor", value("fillcolor"), "")
	}
	if style != "" {
		for _, v := range attrs.Styles(style) {
			switch v {
			case "solid", "dashed", "dotted":
				s.LineStyles = append(s.LineStyles, v)
			case "invis":
				s.Invisible = true
			case "filled":
				s.Filled = true
			case "rounded":
				s.Rounded = true
			case "bold":
				s.PenWidth = 2
			}
		}
	}
	if v := supported(k, "penwidth", value("penwidth"), ""); v != "" {
		s.PenWidth, _ = strconv.ParseFloat(strings.TrimSpace(v), 64)
		s.widthSet = true
	}
	return s
}

// Only an explicit penwidth changes clipping and the curve length.
func (s *DrawingStyle) layoutWidth() float64 {
	if s.widthSet {
		return s.PenWidth
	}
	return 1
}

// Fill returns the fill color for a node or cluster. An explicit color,
// even black, replaces the default lightgrey when fillcolor is absent.
func (s *DrawingStyle) Fill() string {
	if s.FillColor != "" {
		return s.FillColor
	}
	if s.colorSet {
		return s.Color
	}
	return "lightgrey"
}
