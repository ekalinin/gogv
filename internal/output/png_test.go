// SPDX-License-Identifier: MIT
// Provenance: original

package output

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/ekalinin/gogv/internal/conformance"
	"github.com/ekalinin/gogv/internal/dotlang"
	"github.com/ekalinin/gogv/internal/glyphs"
	"github.com/ekalinin/gogv/internal/layout"
)

func pngGraph(t *testing.T, src string) *layout.Result {
	t.Helper()
	f, _, err := dotlang.Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	res, err := layout.Layout(t.Context(), dotlang.Build(f.Graphs[0]))
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func renderPNG(t *testing.T, src string) image.Image {
	t.Helper()
	data, err := PNG(t.Context(), pngGraph(t, src))
	if err != nil {
		t.Fatal(err)
	}
	im, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	return im
}

func TestPNGDrawing(t *testing.T) {
	im := renderPNG(t, `digraph { a [shape=box style=filled fillcolor="#ff0000" label=""] }`)
	if b := im.Bounds(); b != image.Rect(0, 0, 83, 59) {
		t.Fatalf("bounds %v", b)
	}
	for _, tc := range []struct {
		x, y int
		want color.NRGBA
	}{
		{41, 29, color.NRGBA{255, 0, 0, 255}}, {0, 0, color.NRGBA{255, 255, 255, 255}},
	} {
		if got := color.NRGBAModel.Convert(im.At(tc.x, tc.y)); got != tc.want {
			t.Errorf("(%d,%d) = %v", tc.x, tc.y, got)
		}
	}
	if _, _, _, a := im.At(82, 58).RGBA(); a == 0 || a == 65535 {
		t.Errorf("partial background alpha %d", a)
	}
	im = renderPNG(t, `digraph { a -> b [style=dotted] }`)
	// The vertical shaft lies at x=41; the solid tip is below its last gap.
	dark := func(x, y int) bool { r, _, _, _ := im.At(x, y).RGBA(); return r < 0x9000 }
	transitions := 0
	for y := 56; y < 90; y++ {
		if dark(41, y) != dark(41, y-1) {
			transitions++
		}
	}
	if transitions < 4 {
		t.Errorf("only %d dash transitions", transitions)
	}
	for y := range 6 {
		if !dark(41, 94+y) {
			t.Errorf("gap in arrowhead at y=%d", 94+y)
		}
	}
}

func TestNoteFolderComponentPNG(t *testing.T) {
	white := color.NRGBA{255, 255, 255, 255}
	red := color.NRGBA{255, 0, 0, 255}
	yellow := color.NRGBA{255, 255, 0, 255}
	// The four points of padding hold the raised tab and both left tabs.
	for _, tc := range []struct {
		shape string
		x, y  int
		want  color.NRGBA
	}{
		{"note", 75, 7, white},
		{"note", 69, 9, red},
		{"folder", 53, 2, yellow},
		{"folder", 35, 2, white},
		{"component", 2, 13, yellow},
		{"component", 10, 13, red},
		{"component", 2, 25, white},
		{"component", 2, 45, yellow},
	} {
		im := renderPNG(t, `digraph { a [shape=`+tc.shape+` label="" style=filled color=red fillcolor=yellow] }`)
		if got := color.NRGBAModel.Convert(im.At(tc.x, tc.y)); got != tc.want {
			t.Errorf("%s (%d,%d): got %v, want %v", tc.shape, tc.x, tc.y, got, tc.want)
		}
	}
}

func TestDoubleCirclePNG(t *testing.T) {
	im := renderPNG(t, `digraph { a [shape=doublecircle label="" style=filled color=red fillcolor=yellow] }`)
	// At 96 dpi the center is at 34.67 and the radii are 24 and 29.33 pixels.
	for _, tc := range []struct {
		x    int
		want color.NRGBA
	}{
		{34, color.NRGBA{255, 255, 0, 255}},
		{58, color.NRGBA{255, 0, 0, 255}},
		{61, color.NRGBA{255, 255, 255, 255}},
		{5, color.NRGBA{255, 0, 0, 255}},
	} {
		if got := color.NRGBAModel.Convert(im.At(tc.x, 34)); got != tc.want {
			t.Errorf("x=%d: got %v, want %v", tc.x, got, tc.want)
		}
	}
}

func TestBorderlessPNG(t *testing.T) {
	im := renderPNG(t, `digraph { a [shape=none label="" style=filled color=red fillcolor=yellow penwidth=6] }`)
	// A six-point stroke would cover both sides of the left edge at x = 5.33.
	for _, tc := range []struct {
		x    int
		want color.NRGBA
	}{
		{4, color.NRGBA{255, 255, 255, 255}},
		{7, color.NRGBA{255, 255, 0, 255}},
	} {
		if got := color.NRGBAModel.Convert(im.At(tc.x, 29)); got != tc.want {
			t.Errorf("x=%d: got %v, want %v", tc.x, got, tc.want)
		}
	}
}

func TestPNGCuratedSVG(t *testing.T) {
	cases, err := conformance.LoadCases("../../testdata/conformance/cases")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		t.Run(c.ID, func(t *testing.T) {
			f, _, _ := dotlang.Parse(string(c.Source))
			for _, d := range f.Graphs {
				g := dotlang.Build(d)
				g.ResolveClusters()
				res, err := layout.Layout(t.Context(), g)
				if err != nil {
					t.Fatal(err)
				}
				if _, err = rasterSVG(t.Context(), SVG(res)); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
	for _, svg := range []string{`<svg width="1pt" height="1pt"><circle/></svg>`, `<svg width="1pt" height="1pt" opacity="0.5"/>`} {
		if _, err := rasterSVG(t.Context(), []byte(svg)); err == nil {
			t.Errorf("accepted unknown SVG: %s", svg)
		}
	}
}

func TestPNGQuality(t *testing.T) {
	r := conformance.Resvg{Path: "../../.cache/tools/resvg", FontsDir: "../../.cache/fonts/liberation"}
	if _, err := os.Stat(r.Path); os.IsNotExist(err) {
		t.Skip("fetch resvg with tools/reference/fetch-tools.sh")
	}
	if _, err := os.Stat(r.FontsDir + "/LiberationSerif-Regular.ttf"); err != nil {
		t.Fatal("fetch Liberation fonts with go generate ./internal/textmetrics")
	}
	var graph strings.Builder
	graph.WriteString(`digraph { subgraph cluster_all { node [style=filled fillcolor="#dfccaa"]; `)
	for i, s := range strings.Fields("box rect rectangle box3d plaintext point ellipse oval circle diamond hexagon octagon") {
		fmt.Fprintf(&graph, "n%d [shape=%s]; ", i, s)
	}
	graph.WriteString(`tbl [label=<<TABLE><TR><TD WIDTH="12"></TD></TR></TABLE>>]; n0 -> n1 [style=dotted label="dotted"]; n1 -> tbl [penwidth=3 label="wide"] } }`)
	for _, tc := range []struct{ name, src string }{
		{"record", filledRecord},
		{"note-folder-component", `digraph {
			node [label=A style=filled color=red fillcolor=yellow]
			a [shape=note]; b [shape=folder]; c [shape=component]
		}`},
		{"doublecircle", `digraph { a [shape=circle label=A]; b [shape=doublecircle label=A style=filled color=red fillcolor=yellow]; a -> b }`},
		{"borderless", `digraph {
			node [label=A color=red fillcolor=yellow]
			a [shape=plain style="rounded,filled"]
			b [shape=none style=filled penwidth=6]
			c [shape=plaintext]
		}`},
		{"BT", `digraph { rankdir=BT; subgraph cluster_a { label="Group"; a -> b [label="edge"] } }`},
		{"RL", `digraph { rankdir=RL; a [shape=record, label="A|{B|C}"]; a -> b [dir=both, arrowtail=empty] }`},
		{"strokes", `digraph {
			subgraph cluster_a {
				style="filled,dashed"; fillcolor=yellow; penwidth=2
				a [style=dotted]; b [shape=box3d, style=dashed, penwidth=2]
				a -> b [style="bold,dashed"]; b -> c [style=invis]; c [style=invis]
			}
		}`},
		{"drawing", graph.String()}, {"Cyrillic", `digraph { a [label="Привет"] }`},
		{"wide ellipse", `digraph { a [label="` + strings.Repeat("x", 300) + `"] }`},
		{"bold", `digraph { a [label="AVOW" fontname="Helvetica-Bold"] }`},
		{"Arial", `digraph { a [label="AVOW" fontname="Arial"] }`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			im := renderPNG(t, tc.src)
			ref, err := conformance.Rasterize96(r, SVG(pngGraph(t, tc.src)))
			if err != nil {
				t.Fatal(err)
			}
			score := conformance.ImageSSIM(ref, im)
			t.Logf("SSIM %.6f", score)
			if score < 0.95 {
				t.Errorf("SSIM %.6f < 0.95", score)
			}
		})
	}
}

func TestPNGMissingGlyph(t *testing.T) {
	// The same face draws I at either end of the label. A missing character
	// must move the second I by its missing advance without leaving any ink.
	im := renderPNG(t, `digraph { a [shape=plaintext label="I中I" fontsize=32] }`)
	var spans [][2]int
	for x := range im.Bounds().Dx() {
		ink := false
		for y := range im.Bounds().Dy() {
			r, _, _, _ := im.At(x, y).RGBA()
			if r < 0x9000 {
				ink = true
				break
			}
		}
		if ink {
			if len(spans) == 0 || x > spans[len(spans)-1][1]+1 {
				spans = append(spans, [2]int{x, x})
			} else {
				spans[len(spans)-1][1] = x
			}
		}
	}
	f := glyphs.Lookup("Times,serif", "", "")
	advance := float64(f.Glyph('I').Advance+f.Glyph('中').Advance) * 32 * pixelsPerPoint / float64(f.Units)
	if len(spans) != 2 || math.Abs(float64(spans[1][0]-spans[0][0])-advance) > 1 {
		t.Errorf("ink spans %v, want two glyphs %.2f pixels apart", spans, advance)
	}
}

func TestYellowFill(t *testing.T) {
	const src = `digraph { a [shape=diamond, style="rounded,filled", fillcolor=yellow, label=""] }`
	for _, tc := range []struct{ got, want string }{
		{render(t, src, Plain), "diamond black yellow"},
		{render(t, src, SVG), `fill="yellow"`},
		{render(t, src, xdotOf("1.7")), "C 7 -#ffff00"},
		{render(t, src, jsonDraw), `"color": "#ffff00"`},
	} {
		if !strings.Contains(tc.got, tc.want) {
			t.Errorf("missing %q in %s", tc.want, tc.got)
		}
	}
	im := renderPNG(t, src)
	if got := color.NRGBAModel.Convert(im.At(im.Bounds().Dx()/2, im.Bounds().Dy()/2)); got != (color.NRGBA{255, 255, 0, 255}) {
		t.Errorf("yellow center = %v", got)
	}
}

func TestNamedColorOutputs(t *testing.T) {
	const src = `digraph { a [shape=box, style=filled, color=ReD, fillcolor=gray52] }`
	for _, tc := range []struct{ got, want string }{
		{render(t, src, Plain), "box ReD gray52"},
		{render(t, src, SVG), `fill="#858585" stroke="ReD"`},
		{render(t, src, xdotOf("1.7")), "c 7 -#ff0000 C 7 -#858585"},
		{render(t, src, jsonDraw), `"color": "#858585"`},
	} {
		if !strings.Contains(tc.got, tc.want) {
			t.Errorf("missing %q in %s", tc.want, tc.got)
		}
	}
}

func TestNamedFills(t *testing.T) {
	for _, tc := range []struct{ name, x11, svg string }{
		{"red", "#ff0000", "#ff0000"},
		{"BLUE", "#0000ff", "#0000ff"},
		{"yellow", "#ffff00", "#ffff00"},
		{"gray", "#c0c0c0", "#808080"},
		{"grey", "#c0c0c0", "#808080"},
		{"green", "#00ff00", "#008000"},
		{"maroon", "#b03060", "#800000"},
		{"purple", "#a020f0", "#800080"},
		{"/x11/green", "#00ff00", "#00ff00"},
		{"gray52", "#858585", "#858585"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const box = `digraph { a [shape=box, style=filled, fillcolor="%s", label=""] }`
			src := fmt.Sprintf(box, tc.name)
			if got := render(t, src, xdotOf("1.7")); !strings.Contains(got, "C 7 -"+tc.x11) {
				t.Errorf("want xdot fill %s in %s", tc.x11, got)
			}
			if got := render(t, src, jsonDraw); !strings.Contains(got, `"color": "`+tc.x11+`"`) {
				t.Errorf("want JSON fill %s in %s", tc.x11, got)
			}
			got := renderPNG(t, src)
			want := renderPNG(t, fmt.Sprintf(box, tc.svg))
			if got.At(41, 29) != want.At(41, 29) {
				t.Errorf("PNG center = %v, want %s", got.At(41, 29), tc.svg)
			}
		})
	}
}

func TestTransparentColors(t *testing.T) {
	const src = `digraph { node [shape=box, style=filled, fillcolor=none, color=transparent, fontcolor=invis]; a -> b [color=transparent] }`
	if got := render(t, src, xdotOf("1.7")); !strings.Contains(got, "c 9 -#fffffe00 C 9 -#fffffe00 P") || !strings.Contains(got, "c 9 -#fffffe00 T") {
		t.Errorf("missing transparent fill or text in %s", got)
	}
	im := renderPNG(t, src)
	for y := range im.Bounds().Dy() {
		for x := range im.Bounds().Dx() {
			if r, g, b, a := im.At(x, y).RGBA(); r != a || g != a || b != a {
				t.Fatalf("unexpected paint at %d,%d: %v", x, y, im.At(x, y))
			}
		}
	}
}
