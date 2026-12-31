// SPDX-License-Identifier: MIT
// Provenance: observed dot 16.1.0

package output

import (
	"context"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/ekalinin/gogv/internal/dotlang"
	"github.com/ekalinin/gogv/internal/layout"
)

func render(t *testing.T, src string, write func(*layout.Result) []byte) string {
	t.Helper()
	f, _, err := dotlang.Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	for _, d := range f.Graphs {
		res, err := layout.Layout(context.Background(), dotlang.Build(d))
		if err != nil {
			t.Fatal(err)
		}
		out.Write(write(res))
	}
	return out.String()
}

func TestSVGDocument(t *testing.T) {
	svg := render(t, "digraph { a -> b }", SVG)
	for _, want := range []string{
		`<svg width="62pt" height="116pt"`,
		`viewBox="0.00 0.00 62.00 116.00"`,
		`<g id="graph0" class="graph" transform="scale(1 1) rotate(0) translate(4 112)">`,
		`<g id="node1" class="node">` + "\n<title>a</title>",
		`<g id="node2" class="node">` + "\n<title>b</title>",
		`<g id="edge1" class="edge">` + "\n<title>a&#45;&gt;b</title>",
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("SVG lacks %q:\n%s", want, svg)
		}
	}
}

// TestSVGForGopuml reads the output with the patterns of gopuml's
// SvgResult: the size in whole points, node titles, polygon points, path
// data, and the colors that identify objects.
func TestSVGForGopuml(t *testing.T) {
	src := `digraph { a [shape=rect, label="", width=1, height=0.5, color="#00000A"]; b [shape=rect, label="", color="#00000B"]; a -> b [color="#00000C", arrowhead=none] }`
	svg := render(t, src, SVG)
	if !regexp.MustCompile(`(?m)<svg\s+width="(\d+)pt"\s+height="(\d+)pt"`).MatchString(svg) {
		t.Error("no size in whole points")
	}
	for _, want := range []string{"<title>a</title>", "<title>b</title>", `points="`, `d="M`, `stroke="#00000a"`, `stroke="#00000b"`, `stroke="#00000c"`} {
		if !strings.Contains(svg, want) {
			t.Errorf("SVG lacks %q", want)
		}
	}
	path := regexp.MustCompile(`d="M[-0-9.]+,[-0-9.]+C[-0-9., ]+"`)
	if !path.MatchString(svg) {
		t.Error("edge path is not M x,y C ...")
	}
}

func TestSVGDrawing(t *testing.T) {
	svg := render(t, `digraph { a [color="#FF0000", fontcolor="#0000FF"]; b [shape=diamond]; a -> b [arrowhead=empty] }`, SVG)
	for _, want := range []string{
		`<ellipse fill="none" stroke="#ff0000"`,
		`fill="#0000ff">a</text>`,
		`<polygon fill="none" stroke="black" points=`,
		`<path fill="none" stroke="black" d="M`,
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("SVG lacks %q:\n%s", want, svg)
		}
	}
	if strings.Count(svg, `<polygon fill="none"`) != 2 {
		t.Errorf("want the diamond and the empty arrowhead as unfilled polygons:\n%s", svg)
	}
}

func TestPlainLines(t *testing.T) {
	plain := render(t, "digraph { a -> b }", Plain)
	lines := strings.Split(strings.TrimSpace(plain), "\n")
	if len(lines) != 5 || !strings.HasPrefix(lines[0], "graph 1 ") || !strings.HasPrefix(lines[1], "node a ") ||
		!strings.HasPrefix(lines[2], "node b ") || !strings.HasPrefix(lines[3], "edge a b 4 ") || lines[4] != "stop" {
		t.Errorf("plain output:\n%s", plain)
	}
}

func TestSeveralGraphs(t *testing.T) {
	src := "digraph A { a }\ndigraph B { b }\n"
	svg := render(t, src, SVG)
	if strings.Count(svg, "<svg ") != 2 || strings.Index(svg, "<title>A</title>") > strings.Index(svg, "<title>B</title>") {
		t.Errorf("svg of two graphs:\n%s", svg)
	}
	plain := render(t, src, Plain)
	if strings.Count(plain, "stop\n") != 2 || strings.Index(plain, "node a") > strings.Index(plain, "node b") {
		t.Errorf("plain of two graphs:\n%s", plain)
	}
	f, _, _ := dotlang.Parse(src)
	var canon strings.Builder
	for _, d := range f.Graphs {
		canon.Write(Canon(dotlang.Build(d)))
	}
	if !strings.HasPrefix(canon.String(), "digraph A {") || !strings.Contains(canon.String(), "}\ndigraph B {") {
		t.Errorf("canon of two graphs:\n%s", canon.String())
	}
}

func TestSVGClusters(t *testing.T) {
	svg := render(t, "digraph { subgraph cluster_a { subgraph cluster_b { a } } }", SVG)
	ia := strings.Index(svg, `<g id="clust1" class="cluster">`+"\n<title>cluster_a</title>")
	ib := strings.Index(svg, `<g id="clust2" class="cluster">`+"\n<title>cluster_b</title>")
	in := strings.Index(svg, `<g id="node1" class="node">`)
	if ia < 0 || ib < ia || in < ib {
		t.Errorf("cluster groups are not before the node, outer first:\n%s", svg)
	}

	svg = render(t, `digraph { subgraph cluster_a { color="#FF0000"; label="A"; a } }`, SVG)
	box := regexp.MustCompile(`<g id="clust1" class="cluster">\n<title>cluster_a</title>\n<polygon fill="none" stroke="#ff0000" points="[^"]+"/>\n<text [^>]*>A</text>\n</g>`)
	if !box.MatchString(svg) {
		t.Errorf("cluster box:\n%s", svg)
	}
}

func TestSVGEdgeLabels(t *testing.T) {
	svg := render(t, `digraph { a -> b [label="x"] }`, SVG)
	if !regexp.MustCompile(`(?s)<g id="edge1" class="edge">.*<polygon fill="black"[^>]*/>\n<text [^>]*>x</text>\n</g>`).MatchString(svg) {
		t.Errorf("edge label after the arrowhead:\n%s", svg)
	}
	svg = render(t, `digraph { a -> b [label=<<TABLE BGCOLOR="#000009" FIXEDSIZE="TRUE" WIDTH="57" HEIGHT="17"><TR><TD></TD></TR></TABLE>>] }`, SVG)
	m := regexp.MustCompile(`<polygon fill="#000009" stroke="none" points="([-\d.]+),([-\d.]+) [-\d.]+,([-\d.]+) ([-\d.]+),[-\d.]+ [^"]*"/>\n<polygon fill="none" stroke="black" points="[^"]+"/>\n<polygon fill="none" stroke="black" points="[^"]+"/>`).FindStringSubmatch(svg)
	if m == nil {
		t.Fatalf("table label polygons:\n%s", svg)
	}
	num := func(s string) float64 { v, _ := strconv.ParseFloat(s, 64); return v }
	if w, h := num(m[4])-num(m[1]), num(m[2])-num(m[3]); w != 57 || h != 17 {
		t.Errorf("table box %v x %v, want 57 x 17", w, h)
	}
}

func TestPlainEdgeLabel(t *testing.T) {
	plain := render(t, `digraph { a -> b [label="x"] }`, Plain)
	if !regexp.MustCompile(`(?m)^edge a b 4( [-\d.]+){8} x [-\d.]+ [-\d.]+ solid black$`).MatchString(plain) {
		t.Errorf("edge line:\n%s", plain)
	}
}

// TestSVGTables checks the table drawings against the reference's: the
// order of the polygons, their colors, stroke widths and insets.
func TestSVGTables(t *testing.T) {
	for _, tt := range []struct {
		src  string
		want []string
	}{
		{`digraph { a [shape=plaintext, label=<<TABLE BGCOLOR="#000009" COLOR="#00000F"><TR><TD BGCOLOR="#000001" COLOR="#00000E"></TD><TD BGCOLOR="#000002"></TD></TR></TABLE>>] }`, []string{
			`<polygon fill="#000009" stroke="none" points="17,-12 17,-24 37,-24 37,-12 17,-12"/>`,
			`<polygon fill="none" stroke="#00000f" points="17,-12 17,-24 37,-24 37,-12 17,-12"/>`,
			`<polygon fill="#000001" stroke="none" points="20,-15 20,-21 26,-21 26,-15 20,-15"/>`,
			`<polygon fill="none" stroke="#00000e" points="20,-15 20,-21 26,-21 26,-15 20,-15"/>`,
			`<polygon fill="#000002" stroke="none" points="28,-15 28,-21 34,-21 34,-15 28,-15"/>`,
			`<polygon fill="none" stroke="#00000f" points="28,-15 28,-21 34,-21 34,-15 28,-15"/>`,
		}},
		{`digraph { a [shape=plaintext, label=<<TABLE BORDER="2" CELLBORDER="3" CELLSPACING="4" CELLPADDING="5"><TR><TD></TD><TD WIDTH="30"></TD></TR></TABLE>>] }`, []string{
			`<polygon fill="none" stroke="black" stroke-width="2" points="9,-5 9,-31 69,-31 69,-5 9,-5"/>`,
			`<polygon fill="none" stroke="black" stroke-width="3" points="15.5,-11.5 15.5,-24.5 28.5,-24.5 28.5,-11.5 15.5,-11.5"/>`,
			`<polygon fill="none" stroke="black" stroke-width="3" points="35.5,-11.5 35.5,-24.5 62.5,-24.5 62.5,-11.5 35.5,-11.5"/>`,
		}},
		{`digraph { a [shape=plaintext, label=<<TABLE BORDER="0" CELLBORDER="0"><TR><TD></TD><TD BGCOLOR="#000006"></TD><TD></TD></TR></TABLE>>] }`, []string{
			`<polygon fill="#000006" stroke="none" points="25,-16 25,-20 29,-20 29,-16 25,-16"/>`,
		}},
	} {
		svg := render(t, tt.src, SVG)
		node := svg[strings.Index(svg, `<g id="node1"`):]
		var got []string
		for _, line := range strings.Split(node, "\n") {
			if strings.HasPrefix(line, "<polygon") {
				got = append(got, line)
			}
		}
		if strings.Join(got, "\n") != strings.Join(tt.want, "\n") {
			t.Errorf("%s: polygons\n%s\nwant\n%s", tt.src, strings.Join(got, "\n"), strings.Join(tt.want, "\n"))
		}
	}
}

func TestSVGEdgeTitleWithPorts(t *testing.T) {
	svg := render(t, `digraph { a [shape=rect]; a:P -> b }`, SVG)
	if !strings.Contains(svg, "<!-- a&#45;&gt;b -->\n<g id=\"edge1\" class=\"edge\">\n<title>a:P&#45;&gt;b</title>") {
		t.Errorf("edge title with a port:\n%s", svg)
	}
	svg = render(t, `digraph { a [shape=plaintext, label=<<TABLE><TR><TD PORT="p"></TD></TR></TABLE>>]; b -> a [headport=p] }`, SVG)
	if !strings.Contains(svg, "<title>b&#45;&gt;a:p</title>") {
		t.Errorf("edge title with a head port:\n%s", svg)
	}
}

func TestNoteFolderComponentSVG(t *testing.T) {
	const stroke = ` stroke="red" stroke-width="3" stroke-dasharray="5,2" points="`
	for _, tc := range []struct {
		shape, polygon string
		lines          []string
	}{
		{"note", "48,-36 0,-36 0,0 54,0 54,-30 48,-36", []string{"48,-36 48,-30", "54,-30 48,-30"}},
		{"folder", "54,-36 51,-40 30,-40 27,-36 0,-36 0,0 54,0 54,-36", nil},
		{"component", "54,-36 0,-36 0,-32 -4,-32 -4,-28 0,-28 0,-8 -4,-8 -4,-4 0,-4 0,0 54,0 54,-36",
			[]string{"0,-32 4,-32 4,-28 0,-28", "0,-8 4,-8 4,-4 0,-4"}},
	} {
		want := `<polygon fill="yellow"` + stroke + tc.polygon + `"/>` + "\n"
		for _, line := range tc.lines {
			want += `<polyline fill="none"` + stroke + line + `"/>` + "\n"
		}
		for _, write := range []func(*layout.Result) []byte{SVG, SVGInline} {
			src := `digraph { a [shape=` + tc.shape + ` label=A style="dashed,filled" color=red fillcolor=yellow penwidth=3] }`
			svg := render(t, src, write)
			if !strings.Contains(svg, `viewBox="0.00 0.00 62.00 44.00"`) || !strings.Contains(svg, want+"<text ") ||
				!strings.Contains(svg, `x="27" y="-13.8"`) || strings.Count(svg, ">A</text>") != 1 {
				t.Errorf("%s drawing: %s", tc.shape, svg)
			}
			svg = render(t, "digraph { a [shape="+tc.shape+" style=invis] }", write)
			if strings.Contains(svg, `class="node"`) || strings.Contains(svg, "<polyline ") || strings.Contains(svg, "<text ") {
				t.Errorf("invisible %s: %s", tc.shape, svg)
			}
		}
	}
}

func TestDoubleCircleSVG(t *testing.T) {
	for _, write := range []func(*layout.Result) []byte{SVG, SVGInline} {
		for _, tc := range []struct{ attrs, fill, stroke string }{
			{"", "none", `stroke="black"`},
			{"style=filled", "lightgrey", `stroke="black"`},
			{"style=filled color=red", "red", `stroke="red"`},
			{"style=filled color=red fillcolor=yellow", "yellow", `stroke="red"`},
			{`style="dashed,filled" penwidth=3 color=red fillcolor=yellow`, "yellow", `stroke="red" stroke-width="3" stroke-dasharray="5,2"`},
			{"style=bold", "none", `stroke="black" stroke-width="2"`},
		} {
			svg := render(t, "digraph { a [shape=doublecircle label=A "+tc.attrs+"] }", write)
			want := `<ellipse fill="` + tc.fill + `" ` + tc.stroke + ` cx="22.01" cy="-22.01" rx="18.01" ry="18.01"/>
<ellipse fill="none" ` + tc.stroke + ` cx="22.01" cy="-22.01" rx="22.01" ry="22.01"/>
<text `
			if !strings.Contains(svg, want) || strings.Count(svg, "<ellipse ") != 2 || strings.Count(svg, ">A</text>") != 1 {
				t.Errorf("doublecircle %s: %s", tc.attrs, svg)
			}
		}
		svg := render(t, "digraph { a [shape=doublecircle style=invis] }", write)
		if strings.Contains(svg, "<ellipse ") || strings.Contains(svg, "<text ") {
			t.Errorf("invisible doublecircle: %s", svg)
		}
	}
}

func TestBorderlessSVG(t *testing.T) {
	for _, write := range []func(*layout.Result) []byte{SVG, SVGInline} {
		for _, shape := range []string{"plain", "none", "plaintext"} {
			for _, tc := range []struct{ style, background string }{
				{"rounded", ""},
				{"filled", `<polygon fill="yellow" stroke="none"`},
				{"rounded,filled", `<path fill="yellow" stroke="none"`},
			} {
				src := `digraph { a [shape=` + shape + ` label=A style="` + tc.style + `" color=red fillcolor=yellow penwidth=6] }`
				_, node, _ := strings.Cut(render(t, src, write), "<title>a</title>\n")
				if tc.background == "" {
					if !strings.HasPrefix(node, "<text ") {
						t.Errorf("unexpected outline for %s: %s", shape, node)
					}
				} else if !strings.HasPrefix(node, tc.background) {
					t.Errorf("%s %s background: %s", shape, tc.style, node)
				}
				if !strings.Contains(node, ">A</text>") {
					t.Errorf("missing %s label: %s", shape, node)
				}
			}
		}
		svg := render(t, `digraph { a [shape=plain label=""] }`, write)
		if !strings.Contains(svg, `<svg width="8pt" height="8pt"`) || strings.Contains(svg, "<text") {
			t.Errorf("empty plain node: %s", svg)
		}
	}
	svg := render(t, `digraph { a [shape=plain style=filled color=red fillcolor=blue
		label=<<TABLE BORDER="1" CELLBORDER="1"><TR><TD BGCOLOR="#FFFF00"></TD></TR></TABLE>>] }`, SVG)
	if !strings.Contains(svg, `fill="blue" stroke="none"`) || !strings.Contains(svg, `fill="#ffff00" stroke="none"`) ||
		strings.Count(svg, `fill="none" stroke="red"`) != 2 {
		t.Errorf("table and cell inside a borderless node: %s", svg)
	}
}

func TestPlainExtAndInlineSVG(t *testing.T) {
	// Port on an edge line.
	for _, shape := range []string{"plaintext", "plain", "none"} {
		src := `digraph { a [shape=` + shape + `, label=<<TABLE><TR><TD PORT="p"></TD></TR></TABLE>>]; a:p -> b }`
		plain, ext := render(t, src, Plain), render(t, src, PlainExt)
		if !strings.Contains(ext, "\nedge a:p b ") || strings.Replace(ext, "edge a:p b ", "edge a b ", 1) != plain {
			t.Errorf("%s plain-ext:\n%s\nplain:\n%s", shape, ext, plain)
		}
	}

	// No prolog.
	svg, inline := render(t, `digraph G { a }`, SVG), render(t, `digraph G { a }`, SVGInline)
	if !strings.HasPrefix(inline, "<!-- Generated by graphviz version") || !strings.Contains(inline, `<svg width="62pt" height="44pt"`) || strings.Contains(inline, "xmlns") {
		t.Errorf("svg_inline:\n%s", inline)
	}
	_, rest, _ := strings.Cut(svg, "<!-- Generated by graphviz version")
	rest = strings.Replace(rest, ` xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink"`, "", 1)
	if inline != "<!-- Generated by graphviz version"+rest {
		t.Errorf("svg_inline differs from svg beyond its prolog:\n%s", inline)
	}
}

// TestSVGPprofDrawing checks the drawing scenarios of the pprof parity
// change: fills, box3d, dotted edges and wider pens.
func TestSVGPprofDrawing(t *testing.T) {
	svg := render(t, `digraph { a [style=filled]; b [style=filled, color="#FF0000"]; c [fillcolor="#00FF00"]; d [shape=box, style=filled, fillcolor="#0000FF"]; f [shape=plaintext, style=filled, fillcolor="#00FF00"] }`, SVG)
	for _, want := range []string{`<ellipse fill="lightgrey" stroke="black"`, `<ellipse fill="#ff0000" stroke="#ff0000"`, `<ellipse fill="none" stroke="black"`, `<polygon fill="#0000ff" stroke="black"`, `<polygon fill="#00ff00" stroke="none"`} {
		if !strings.Contains(svg, want) {
			t.Errorf("filled nodes: no %s in\n%s", want, svg)
		}
	}
	svg = render(t, `digraph { a [shape=box3d] }`, SVG)
	if !regexp.MustCompile(`<polygon fill="none" stroke="black" points="([-\d.]+,[-\d.]+ ){6}[-\d.]+,[-\d.]+"/>\n(<polyline fill="none" stroke="black" points="[^"]+"/>\n){3}`).MatchString(svg) {
		t.Errorf("box with depth:\n%s", svg)
	}
	svg = render(t, `digraph { a -> b [style=dotted]; c -> d [penwidth=3] }`, SVG)
	for _, re := range []string{
		`<path fill="none" stroke="black" stroke-dasharray="1,5" d="[^"]+"/>\n<polygon fill="black" stroke="black" points=`,
		`<path fill="none" stroke="black" stroke-width="3" d="[^"]+"/>\n<polygon fill="black" stroke="black" stroke-width="3" points=`,
	} {
		if !regexp.MustCompile(re).MatchString(svg) {
			t.Errorf("dotted and wide edges: no %s in\n%s", re, svg)
		}
	}
}

// TestSVGPprofStructure checks the ids, the tooltips and the order of the
// groups that the pprof parity change brings.
func TestSVGPprofStructure(t *testing.T) {
	svg := render(t, `digraph { N1 [id="node1"]; N1_0 [id="N1_0", tooltip="10ms", shape=box3d]; N1 -> N1_0 [tooltip="10ms", labeltooltip="10ms", label=" 10ms"] }`, SVG)
	for _, re := range []string{
		`<g id="N1_0" class="node">\n<title>N1_0</title>\n<g id="a_N1_0"><a xlink:title="10ms">\n<polygon [^\n]*\n(<polyline [^\n]*\n){3}<text [^\n]*\n</a>\n</g>\n</g>`,
		`<g id="edge1" class="edge">\n<title>N1&#45;&gt;N1_0</title>\n<g id="a_edge1"><a xlink:title="10ms">\n<path [^\n]*\n<polygon [^\n]*\n</a>\n</g>\n<g id="a_edge1&#45;label"><a xlink:title="10ms">\n<text [^\n]*\n</a>\n</g>\n</g>`,
	} {
		if !regexp.MustCompile(re).MatchString(svg) {
			t.Errorf("tooltips and ids: no %s in\n%s", re, svg)
		}
	}
	svg = render(t, `digraph { a -> c; b -> a; a -> b }`, SVG)
	var order []string
	for _, m := range regexp.MustCompile(`<g id="([^"]+)" class="(?:node|edge)">\n<title>([^<]+)</title>`).FindAllStringSubmatch(svg, -1) {
		order = append(order, m[1]+":"+strings.ReplaceAll(m[2], "&#45;&gt;", "->"))
	}
	if got := strings.Join(order, " "); got != "node1:a node2:c edge1:a->c node3:b edge3:a->b edge2:b->a" {
		t.Errorf("edge groups in edge order: %s", got)
	}
}

func TestRoundedDiamonds(t *testing.T) {
	for _, tc := range []struct{ attrs, path, op string }{
		{`width=1 height=0.5 style="rounded,filled"`, "M25.27,-30.63C25.27,-30.63 10.73,-23.37 10.73,-23.37 5.37,-20.68 5.37,-15.32 10.73,-12.63", "b 25 "},
		{`width=0.25 height=0.25 style=rounded`, "M6,-15C6,-15 3,-12 3,-12 1.5,-10.5 1.5,-7.5 3,-6", "B 25 "},
	} {
		src := `digraph { a [shape=diamond label="" ` + tc.attrs + `] }`
		if svg := render(t, src, SVG); !strings.Contains(svg, tc.path) {
			t.Errorf("rounded outline missing in %s", svg)
		}
		if xd := render(t, src, xdotOf("1.7")); !strings.Contains(xd, tc.op) {
			t.Errorf("missing %q in %s", tc.op, xd)
		}
	}
}

const filledRecord = `digraph { node [style="rounded,filled", color="#125478", fillcolor=yellow]; a [shape=record, label="{ a | b | c }"] }`

func TestRecordDrawing(t *testing.T) {
	svg := render(t, filledRecord, SVG)
	if strings.Count(svg, "<text ") != 3 || strings.Count(svg, "<polyline ") != 2 {
		t.Fatalf("record fields and lines:\n%s", svg)
	}
	rest := svg
	for _, want := range []string{
		`<path fill="yellow" stroke="#125478" d="M12,-0.5C`,
		`x="27" y="-58.3"`, `>a</text>`,
		`<polyline fill="none" stroke="#125478" points="0,-50.1 54,-50.1"/>`,
		`x="27" y="-33.5"`, `>b</text>`,
		`<polyline fill="none" stroke="#125478" points="0,-25.3 54,-25.3"/>`,
		`x="27" y="-8.7"`, `>c</text>`,
	} {
		var ok bool
		_, rest, ok = strings.Cut(rest, want)
		if !ok {
			t.Fatalf("missing or out of order %q in\n%s", want, svg)
		}
	}
	for _, tc := range []struct{ src, want string }{
		{`digraph { "a|b" [shape=record] }`, `>a|b</text>`},
		{`digraph { a [shape=record,label="a\|b| c |"] }`, `>a|b</text>`},
		{`digraph { a [shape=box,label="{ a | b | c }"] }`, `>{ a | b | c }</text>`},
	} {
		if got := render(t, tc.src, SVG); !strings.Contains(got, tc.want) {
			t.Errorf("missing %q in %s", tc.want, got)
		}
	}
}

func TestSVGCommonStyles(t *testing.T) {
	svg := renderResolved(t, `digraph {
		node [style="filled,dashed", penwidth=3]
		subgraph cluster_a { style=filled; a }
		subgraph cluster_b { style="bold,filled,dotted"; color=red; b [shape=box3d] }
		subgraph cluster_c { style=filled; color=blue; fillcolor=yellow; c [shape=record, label="a|b"] }
		a -> b [style="bold,dashed"]
		d [style="dashed,solid,bold", penwidth=0.5]
		e [shape=point, style="bold,dashed", penwidth=1]
		f [shape=diamond, style="rounded,dashed"]
	}`, SVG)
	for _, want := range []string{
		`<polygon fill="lightgrey" stroke="black" points=`,
		`<polygon fill="red" stroke="red" stroke-width="2" stroke-dasharray="1,5"`,
		`<polygon fill="yellow" stroke="blue" points=`,
		`<ellipse fill="lightgrey" stroke="black" stroke-width="3" stroke-dasharray="5,2"`,
		`<polygon fill="lightgrey" stroke="black" stroke-width="3" stroke-dasharray="5,2"`,
		`<path fill="none" stroke="black" stroke-width="2" stroke-dasharray="5,2"`,
		`<polygon fill="black" stroke="black" stroke-width="2" points=`,
		`<ellipse fill="none" stroke="black" stroke-width="0.5" cx=`,
		`<ellipse fill="black" stroke="black" cx=`,
		`<path fill="none" stroke="black" stroke-width="3" stroke-dasharray="5,2"`,
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("SVG lacks %q:\n%s", want, svg)
		}
	}
	if strings.Count(svg, `<polyline fill="none" stroke="black" stroke-width="3" stroke-dasharray="5,2"`) != 4 {
		t.Errorf("expected three depth lines and one record divider:\n%s", svg)
	}
}

const invisibleObjects = `digraph {
	subgraph cluster_x {
		style=invis; label="hidden group";
		a [style=invis, label="hidden node", tooltip="hidden tip", xlabel="hidden xlabel"]
		a -> b [label="visible"]
	}
}`

func TestSVGInvisibleObjects(t *testing.T) {
	svg := renderResolved(t, invisibleObjects, SVG)
	for _, want := range []string{"<title>cluster_x</title>\n</g>", "<!-- a -->", `id="node2"`, `class="edge"`, ">visible</text>"} {
		if !strings.Contains(svg, want) {
			t.Errorf("SVG lacks %q:\n%s", want, svg)
		}
	}
	if strings.Contains(svg, "hidden") || strings.Contains(svg, `id="node1"`) {
		t.Errorf("invisible label, tooltip or node drawn:\n%s", svg)
	}
}
