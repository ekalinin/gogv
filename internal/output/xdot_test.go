// SPDX-License-Identifier: MIT
// Provenance: observed dot 16.1.0

package output

import (
	"regexp"
	"strings"
	"testing"

	"github.com/ekalinin/gogv/internal/layout"
)

func xdotOf(version string) func(*layout.Result) []byte {
	return func(res *layout.Result) []byte { return Xdot(res, version) }
}

func TestNoteFolderComponentXdot(t *testing.T) {
	const pen = "c 7 -#ff0000 "
	const fill = "C 7 -#ffff00 "
	const dash = "S 6 -dashed " + pen
	const width = "S 15 -setlinewidth(3) "
	for _, tc := range []struct {
		shape, polygon string
		lines          []string
	}{
		{"note", "5 69 18 0 18 0 0 72 0 72 15 ", []string{"L 2 69 18 69 15 ", "L 2 72 15 69 15 "}},
		{"folder", "7 72 18 70.5 20 60 20 58.5 18 0 18 0 0 72 0 ", nil},
		{"component", "12 72 18 0 18 0 16 -2 16 -2 14 0 14 0 4 -2 4 -2 2 0 2 0 0 72 0 ",
			[]string{"L 4 0 16 2 16 2 14 0 14 ", "L 4 0 4 2 4 2 2 0 2 "}},
	} {
		for _, style := range []struct{ attrs, start, repeat string }{
			{"", pen + "p ", pen},
			{`style="rounded,filled"`, pen + fill + "P ", pen},
			{`style="dashed,filled" penwidth=3`, width + dash + fill + "P ", dash},
		} {
			want := style.start + tc.polygon
			for _, line := range tc.lines {
				want += style.repeat + line
			}
			src := `digraph { a [shape=` + tc.shape + ` label="" width=1 height=0.25 color=red fillcolor=yellow ` + style.attrs + `] }`
			for _, version := range []string{"1.2", "1.4", "1.7"} {
				node := strings.ReplaceAll(attrsOf(t, render(t, src, xdotOf(version)), "a"), "\\\n", "")
				if !strings.Contains(node, `_draw_="`+want+`"`) {
					t.Errorf("xdot %s %s: %s, want %s", version, tc.shape, node, want)
				}
			}
		}
	}
}

func TestDoubleCircleXdot(t *testing.T) {
	const outer = "c 7 -#ff0000 e 22.01 22.01 22.01 22.01 "
	const filled = "c 7 -#ff0000 C 7 -#ffff00 E 22.01 22.01 18.01 18.01 "
	for _, tc := range []struct{ attrs, want string }{
		{"", "c 7 -#ff0000 e 22.01 22.01 18.01 18.01 " + outer},
		{"style=filled", filled + outer},
		{`style="dashed,filled" penwidth=3`, "S 15 -setlinewidth(3) S 6 -dashed " + filled + "S 6 -dashed " + outer},
	} {
		src := "digraph { a [shape=doublecircle label=A color=red fillcolor=yellow " + tc.attrs + "] }"
		for _, version := range []string{"1.2", "1.4", "1.7"} {
			node := strings.ReplaceAll(attrsOf(t, render(t, src, xdotOf(version)), "a"), "\\\n", "")
			if !strings.Contains(node, `_draw_="`+tc.want+`"`) || strings.Count(node, " 1 -A ") != 1 {
				t.Errorf("xdot %s %s: %s", version, tc.attrs, node)
			}
		}
	}
}

func TestBorderlessXdot(t *testing.T) {
	for _, shape := range []string{"plain", "none", "plaintext"} {
		src := `digraph { node [shape=` + shape + ` label=A fillcolor=yellow]
			a [penwidth=6]
			b [style=filled penwidth=6]
			c [style="rounded,filled"]
		}`
		for _, version := range []string{"1.2", "1.4", "1.7"} {
			out := render(t, src, xdotOf(version))
			a := attrsOf(t, out, "a")
			if strings.Contains(a, "_draw_=") || !strings.Contains(a, "_ldraw_=") {
				t.Errorf("%s xdot %s unfilled: %s", shape, version, a)
			}
			for name, op := range map[string]string{"b": "P 4", "c": "b 25"} {
				node := strings.ReplaceAll(attrsOf(t, out, name), "\\\n", "")
				if !strings.Contains(node, "c 9 -#fffffe00 C 7 -#ffff00 "+op+" ") || !strings.Contains(node, "_ldraw_=") {
					t.Errorf("%s xdot %s want %s: %s", shape, version, op, node)
				}
			}
		}
	}
}

func TestXdotScenarios(t *testing.T) {
	// Node in xdot: the reference's output, byte for byte.
	want := `digraph {
	graph [_draw_="c 9 -#fffffe00 C 7 -#ffffff P 4 0 0 0 36 54 36 54 0 ",
		bb="0,0,54,36",
		xdotversion=1.7
	];
	node [label="\N"];
	a	[_draw_="c 7 -#000000 e 27 18 27 18 ",
		_ldraw_="F 14 11 -Times-Roman c 7 -#000000 T 27 13.8 0 6.21 1 -a ",
		height=0.5,
		pos="27,18",
		width=0.75];
}
`
	if got := render(t, `digraph { a }`, xdotOf("1.7")); got != want {
		t.Errorf("node in xdot:\n%s\nwant\n%s", got, want)
	}

	// Edge in xdot.
	x := render(t, `digraph { a -> b [label="x"] }`, xdotOf("1.7"))
	edge := attrsOf(t, x, "a -> b")
	for _, want := range []string{`_draw_="c 7 -#000000 B 4 `, `_hdraw_="S 5 -solid c 7 -#000000 C 7 -#000000 P 3 `, `_ldraw_="F 14 11 -Times-Roman c 7 -#000000 T `, ` 1 -x "`} {
		if !strings.Contains(edge, want) {
			t.Errorf("edge in xdot lacks %q: %s", want, edge)
		}
	}

	// Table label in xdot: the table's border, the first cell's fill and
	// border, the second cell's border.
	x = render(t, `digraph { a [shape=plaintext, label=<<TABLE><TR><TD PORT="p" BGCOLOR="#000001"></TD><TD WIDTH="20"></TD></TR></TABLE>>] }`, xdotOf("1.7"))
	// Long strings are broken with a backslash and a newline.
	node := strings.ReplaceAll(attrsOf(t, x, "a"), "\\\n", "")
	ops := []string{"S 5 -solid c 7 -#000000 p 4 ", "S 5 -solid c 9 -#fffffe00 C 7 -#000001 P 4 ", "S 5 -solid c 7 -#000000 p 4 ", "S 5 -solid c 7 -#000000 p 4 "}
	rest := node
	for _, op := range ops {
		i := strings.Index(rest, op)
		if i < 0 {
			t.Fatalf("table label in xdot lacks %q in order: %s", op, node)
		}
		rest = rest[i+len(op):]
	}
	if strings.Contains(node, "_draw_") {
		t.Errorf("a plaintext node has an outline: %s", node)
	}

	// Versions.
	src := `digraph { a -> b [label="x"]; subgraph cluster_x { c } }`
	full := render(t, src, xdotOf("1.7"))
	for _, v := range []string{"1.2", "1.4"} {
		if got := render(t, src, xdotOf(v)); got != strings.Replace(full, "xdotversion=1.7", "xdotversion="+v, 1) {
			t.Errorf("xdot%s differs from xdot beyond its version:\n%s", v, got)
		}
	}

	// Pen widths and explicit styles.
	x = render(t, `digraph { a [shape=plaintext, label=<<TABLE BORDER="2" CELLBORDER="3"><TR><TD></TD><TD BORDER="1"></TD></TR></TABLE>>]; b [style=solid] }`, xdotOf("1.7"))
	if node := strings.ReplaceAll(attrsOf(t, x, "a"), "\\\n", ""); !strings.Contains(node, "S 15 -setlinewidth(2) S 5 -solid c 7 -#000000 p 4 ") ||
		!strings.Contains(node, "S 15 -setlinewidth(3) S 5 -solid") || !strings.Contains(node, "S 15 -setlinewidth(1) S 5 -solid") {
		t.Errorf("pen widths: %s", node)
	}
	if node := attrsOf(t, x, "b"); !strings.Contains(node, `_draw_="S 5 -solid c 7 -#000000 e `) {
		t.Errorf("explicit style: %s", node)
	}
}

func TestXdotPprofScenarios(t *testing.T) {
	// Filled node in xdot.
	if x := render(t, `digraph { a [style=filled] }`, xdotOf("1.7")); !strings.Contains(x, `_draw_="c 7 -#000000 C 7 -#d3d3d3 E 27 18 27 18 "`) {
		t.Errorf("filled node in xdot:\n%s", x)
	}
	// Dotted and wide edges in xdot.
	x := render(t, `digraph { a -> b [style=dotted]; c -> d [penwidth=3] }`, xdotOf("1.7"))
	dotted, wide := attrsOf(t, x, "a -> b"), attrsOf(t, x, "c -> d")
	for _, tt := range []struct{ attrs, want string }{
		{dotted, `_draw_="S 6 -dotted c 7 -#000000 B 4 `},
		{dotted, `_hdraw_="S 5 -solid c 7 -#000000 C 7 -#000000 P 3 `},
		{wide, `_draw_="S 15 -setlinewidth(3) c 7 -#000000 B 4 `},
		{wide, `_hdraw_="S 15 -setlinewidth(3) S 5 -solid c 7 -#000000 C 7 -#000000 P 3 `},
	} {
		if !strings.Contains(tt.attrs, tt.want) {
			t.Errorf("dotted and wide edges in xdot: no %s in %s", tt.want, tt.attrs)
		}
	}
	// box3d draws its depth as three lines, each with its pen.
	x = strings.ReplaceAll(render(t, `digraph { a [shape=box3d, style=filled] }`, xdotOf("1.7")), "\\\n", "")
	if !regexp.MustCompile(`_draw_="c 7 -#000000 C 7 -#d3d3d3 P 6 [-\d. ]+(c 7 -#000000 L 2 [-\d. ]+){3}"`).MatchString(x) {
		t.Errorf("box3d in xdot:\n%s", x)
	}
}

func TestPlainStyles(t *testing.T) {
	plain := render(t, `digraph { a [style=filled, fillcolor="#00FF00"]; a -> b [style=dotted] }`, Plain)
	if !regexp.MustCompile(`(?m)^node a .* filled ellipse black #00FF00$`).MatchString(plain) || !regexp.MustCompile(`(?m)^edge a b .* dotted black$`).MatchString(plain) {
		t.Errorf("styles in plain:\n%s", plain)
	}
}

func TestRecordOperations(t *testing.T) {
	x := strings.ReplaceAll(attrsOf(t, render(t, filledRecord, xdotOf("1.7")), "a"), "\\\n", "")
	for _, want := range []string{
		`_draw_="c 7 -#125478 C 7 -#ffff00 b 25 12 0.5`,
		`c 7 -#125478 L 2 0 50.1 54 50.1 c 7 -#125478 L 2 0 25.3 54 25.3 "`,
		`T 27 58.3 0 6.21 1 -a `, `T 27 33.5 0 7 1 -b `, `T 27 8.7 0 6.21 1 -c `,
	} {
		if !strings.Contains(x, want) {
			t.Errorf("missing %q in %s", want, x)
		}
	}
	j := render(t, filledRecord, jsonDraw)
	for _, want := range []string{
		`"points": [[0.000,50.100],[54.000,50.100]]`,
		`"points": [[0.000,25.300],[54.000,25.300]]`,
		`"pt": [27.000,58.300]`, `"pt": [27.000,33.500]`, `"pt": [27.000,8.700]`,
	} {
		if !strings.Contains(j, want) {
			t.Errorf("missing %q in %s", want, j)
		}
	}
}

const styledObjects = `digraph {
	subgraph cluster_x {
		style="filled,bold,dashed"; color=blue; fillcolor=yellow
		a [style="dashed,solid,bold", penwidth=0.5]
		b [shape=record, label="x|y", style=dotted, penwidth=3]
		a -> b [style="bold,dashed"]
	}
}`

func TestXdotDrawingStyles(t *testing.T) {
	x := strings.ReplaceAll(renderResolved(t, styledObjects, xdotOf("1.7")), "\\\n", "")
	for _, want := range []string{
		`graph [_draw_="S 15 -setlinewidth(2) S 6 -dashed c 7 -#0000ff C 7 -#ffff00 P 4 `,
		`_draw_="S 17 -setlinewidth(0.5) S 6 -dashed S 5 -solid c 7 -#000000 e `,
		`_draw_="S 15 -setlinewidth(3) S 6 -dotted c 7 -#000000 p 4 `,
		`S 6 -dotted c 7 -#000000 L 2 `,
		`_draw_="S 15 -setlinewidth(2) S 6 -dashed c 7 -#000000 B 4 `,
		`_hdraw_="S 15 -setlinewidth(2) S 5 -solid c 7 -#000000 C 7 -#000000 P 3 `,
	} {
		if !strings.Contains(x, want) {
			t.Errorf("xdot lacks %q:\n%s", want, x)
		}
	}
	x = renderResolved(t, invisibleObjects, xdotOf("1.7"))
	if !strings.Contains(x, `graph [_draw_=""`) || !strings.Contains(x, `_ldraw_=""`) ||
		strings.Contains(attrsOf(t, x, "a"), "draw_") || !strings.Contains(attrsOf(t, x, "b"), "_draw_") {
		t.Errorf("invisible cluster or node in xdot:\n%s", x)
	}
}
