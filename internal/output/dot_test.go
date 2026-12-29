// SPDX-License-Identifier: MIT
// Provenance: observed dot 16.1.0

package output

import (
	"regexp"
	"strings"
	"testing"

	"github.com/ekalinin/gogv/internal/layout"
)

// attrsOf returns the attribute list of the statement of an object in DOT
// output: the text from its name to the end of its statement.
func attrsOf(t *testing.T, dot, object string) string {
	t.Helper()
	m := regexp.MustCompile(`(?s)\n\t*` + regexp.QuoteMeta(object) + `\t\[(.*?)\];`).FindStringSubmatch(dot)
	if m == nil {
		t.Fatalf("no statement for %s in\n%s", object, dot)
	}
	return m[1]
}

func TestBorderlessOutputSizes(t *testing.T) {
	for _, tc := range []struct{ shape, width, height string }{
		{"plain", "0.14042", "0.23333"},
		{"none", "2", "1"},
		{"plaintext", "2", "1"},
	} {
		src := `digraph { a [shape=` + tc.shape + ` label=A width=2 height=1] }`
		for _, write := range []func(*layout.Result) []byte{Plain, PlainExt} {
			got := render(t, src, write)
			if !strings.Contains(got, " "+tc.width+" "+tc.height+" A solid "+tc.shape+" ") {
				t.Errorf("%s size or shape: %s", tc.shape, got)
			}
		}
		a := attrsOf(t, render(t, src, Dot), "a")
		for _, want := range []string{"shape=" + tc.shape, "width=" + tc.width, "height=" + tc.height} {
			if !strings.Contains(a, want) {
				t.Errorf("%s lacks %s: %s", tc.shape, want, a)
			}
		}
		for _, format := range []struct {
			write func(*layout.Result) []byte
			w, h  string
		}{{json0, tc.width, tc.height}, {graphJSON, "2", "1"}} {
			o := decode(t, render(t, src, format.write))["objects"].([]any)[0].(map[string]any)
			if o["shape"] != tc.shape || o["width"] != format.w || o["height"] != format.h {
				t.Errorf("%s size or shape: %v", tc.shape, o)
			}
		}
	}
	if got := render(t, `digraph { a [shape=plain label=""] }`, Dot); !strings.Contains(got, `bb="0,0,0,0"`) {
		t.Errorf("empty plain bounds: %s", got)
	}
}

func TestDotScenarios(t *testing.T) {
	// Layout attributes.
	dot := render(t, `digraph G { a -> b [label="x"]; a [shape=rect, color="#FF0000"] }`, Dot)
	if !strings.Contains(dot, "\tgraph [bb=\"0,0,") {
		t.Errorf("no bb on the graph:\n%s", dot)
	}
	for _, n := range []string{"a", "b"} {
		as := attrsOf(t, dot, n)
		for _, want := range []string{"height=", "pos=\"", "width="} {
			if !strings.Contains(as, want) {
				t.Errorf("node %s lacks %s: %s", n, want, as)
			}
		}
	}
	if as := attrsOf(t, dot, "a -> b"); !strings.Contains(as, "lp=\"") || !strings.Contains(as, "pos=\"e,") {
		t.Errorf("edge attributes: %s", as)
	}

	// Clusters and external labels.
	dot = render(t, `digraph G { label="Title"; subgraph cluster_x { label="C"; a } a -> b [headlabel="H"] }`, Dot)
	graphAttrs := regexp.MustCompile(`(?s)^digraph G \{\n\tgraph \[(.*?)\];`).FindStringSubmatch(dot)
	clusterAttrs := regexp.MustCompile(`(?s)subgraph cluster_x \{\n\t\tgraph \[(.*?)\];`).FindStringSubmatch(dot)
	if graphAttrs == nil || clusterAttrs == nil {
		t.Fatalf("no graph attributes:\n%s", dot)
	}
	for _, as := range []string{graphAttrs[1], clusterAttrs[1]} {
		for _, want := range []string{"bb=", "lheight=", "lp=", "lwidth="} {
			if !strings.Contains(as, want) {
				t.Errorf("graph or cluster lacks %s: %s", want, as)
			}
		}
	}
	if as := attrsOf(t, dot, "a -> b"); !strings.Contains(as, "head_lp=") {
		t.Errorf("edge lacks head_lp: %s", as)
	}

	// Numbers.
	for _, tt := range []struct {
		v    float64
		want string
	}{{88.65123, "88.651"}, {124.8, "124.8"}, {36.41, "36.41"}, {0, "0"}, {1.08528, "1.0853"}} {
		if got := plainNumber(tt.v); got != tt.want {
			t.Errorf("plainNumber(%v) = %q, want %q", tt.v, got, tt.want)
		}
	}
	for _, tt := range []struct {
		points float64
		want   string
	}{{16.8, "0.23"}, {26.43, "0.37"}, {36, "0.5"}, {72.72, "1.01"}} {
		if got := labelInches(tt.points).S; got != tt.want {
			t.Errorf("labelInches(%v) = %q, want %q", tt.points, got, tt.want)
		}
	}
}

func TestEdgePositions(t *testing.T) {
	for _, tc := range []struct{ body, want string }{
		{"a -> b", "e,27,36.104 27,71.697 27,64.407 27,55.726 27,47.536"},
		{"a -> b [dir=both]", "s,27,71.697 e,27,36.104 27,60.24 27,56.012 27,51.659 27,47.438"},
		{"a -> b [dir=back]", "s,27,71.697 27,60.24 27,52.041 27,43.369 27,36.104"},
		{"a -> b [dir=none]", "27,71.697 27,60.846 27,46.917 27,36.104"},
		{"a -> b [penwidth=3]", "e,27,36.104 27,71.697 27,65.254 27,57.726 27,50.41"},
		{"rankdir=RL; a -> b [dir=both]", "s,89.597,18 e,54.384,18 78.179,18 74.045,18 69.837,18 65.705,18"},
		{`a -> b; label="Root"`, "e,27,60.904 27,96.497 27,89.207 27,80.526 27,72.336"},
		{`a -> b; a [xlabel="node"]`, "e,54.214,36.104 54.214,71.697 54.214,64.407 54.214,55.726 54.214,47.536"},
	} {
		src := "digraph { " + tc.body + " }"
		for _, write := range []func(*layout.Result) []byte{Dot, xdotOf("1.7")} {
			as := attrsOf(t, render(t, src, write), "a -> b")
			if !strings.Contains(as, `pos="`+tc.want+`"`) {
				t.Errorf("%s: edge attributes %s, want pos %q", tc.body, as, tc.want)
			}
		}
		for _, write := range []func(*layout.Result) []byte{json0, jsonDraw} {
			v := decode(t, render(t, src, write))
			e := v["edges"].([]any)[0].(map[string]any)
			if e["pos"] != tc.want {
				t.Errorf("%s: JSON pos %v, want %q", tc.body, e["pos"], tc.want)
			}
		}
	}
	const src = "digraph { a -> b }"
	if x := render(t, src, xdotOf("1.7")); !strings.Contains(x, "P 3 30.5 47.62 27 37.62 23.5 47.62") {
		t.Errorf("xdot arrow: %s", x)
	}
	if j := render(t, src, jsonDraw); !strings.Contains(j, "[[30.500,47.620],[27.000,37.620],[23.500,47.620]]") {
		t.Errorf("JSON arrow: %s", j)
	}
}

func TestDotKeepsAnonymousSubgraphs(t *testing.T) {
	// As the reference writes them after the layout: those of the root and
	// of clusters, not those nested in other subgraphs.
	dot := render(t, `digraph { a; {} { {b} } subgraph cluster_x { {c} } }`, Dot)
	if n := strings.Count(dot, "{\n"); n != 5 {
		t.Errorf("%d graphs and subgraphs written, want 5:\n%s", n, dot)
	}
	canon := render(t, `digraph { a; {} { {b} } }`, func(res *layout.Result) []byte { return Canon(res.Graph) })
	if strings.Count(canon, "{\n") != 1 {
		t.Errorf("canon writes anonymous subgraphs:\n%s", canon)
	}
}

func TestRecordAttributes(t *testing.T) {
	for _, tc := range []struct{ src, label, rects string }{
		{filledRecord, `"{ a | b | c }"`, "0,50.1,54,74.9 0,25.3,54,50.1 0,0.5,54,25.3"},
		{`digraph { a [shape=record] }`, `"\N"`, "0,0.5,53.214,36.5"},
		{`digraph { a [shape=record,label="left|{top|bottom}|right"] }`, `"left|{top|bottom}|right"`,
			"0,0.5,34.655,50.1 34.655,25.3,90.324,50.1 34.655,0.5,90.324,25.3 90.324,0.5,132.77,50.1"},
	} {
		if got := render(t, tc.src, Plain); !strings.Contains(got, " "+tc.label+" ") || !strings.Contains(got, " record ") {
			t.Errorf("plain: %s", got)
		}
		if got := render(t, tc.src, Dot); !strings.Contains(got, `rects="`+tc.rects+`"`) {
			t.Errorf("dot: %s", got)
		}
		for _, write := range []func(*layout.Result) []byte{json0, jsonDraw} {
			v := decode(t, render(t, tc.src, write))
			if got := v["objects"].([]any)[0].(map[string]any)["rects"]; got != tc.rects {
				t.Errorf("JSON rects = %v, want %q", got, tc.rects)
			}
		}
		for _, write := range []func(*layout.Result) []byte{graphJSON, func(res *layout.Result) []byte { return Canon(res.Graph) }} {
			if got := render(t, tc.src, write); strings.Contains(got, "rects") || strings.Contains(got, "pos") {
				t.Errorf("unexpected layout attributes: %s", got)
			}
		}
	}
}
