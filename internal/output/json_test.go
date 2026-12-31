// SPDX-License-Identifier: MIT
// Provenance: observed dot 16.1.0

package output

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"testing"

	"github.com/ekalinin/gogv/internal/dotlang"
	"github.com/ekalinin/gogv/internal/layout"
)

// renderResolved lays out each graph of src with its clusters resolved, as
// Render does, and writes it.
func renderResolved(t *testing.T, src string, write func(*layout.Result) []byte) string {
	t.Helper()
	f, _, err := dotlang.Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	for _, d := range f.Graphs {
		g := dotlang.Build(d)
		g.ResolveClusters()
		res, err := layout.Layout(context.Background(), g)
		if err != nil {
			t.Fatal(err)
		}
		out.Write(write(res))
	}
	return out.String()
}

func graphJSON(res *layout.Result) []byte { return GraphJSON(res.Graph) }
func json0(res *layout.Result) []byte     { return JSON(res, false) }
func jsonDraw(res *layout.Result) []byte  { return JSON(res, true) }

func decode(t *testing.T, s string) map[string]any {
	t.Helper()
	var v map[string]any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		t.Fatalf("%v:\n%s", err, s)
	}
	return v
}

func TestJSONScenarios(t *testing.T) {
	// Graph as it is read: the reference's output, byte for byte.
	want := `{
  "name": "G",
  "directed": true,
  "strict": false,
  "_subgraph_cnt": 0,
  "objects": [
    {
      "_gvid": 0,
      "name": "a",
      "color": "#FF0000",
      "label": "\\N",
      "shape": "rect"
    },
    {
      "_gvid": 1,
      "name": "b",
      "label": "\\N"
    }
  ],
  "edges": [
    {
      "_gvid": 0,
      "tail": 0,
      "head": 1,
      "label": "x"
    }
  ]
}
`
	if got := renderResolved(t, `digraph G { a -> b [label="x"]; a [shape=rect, color="#FF0000"] }`, graphJSON); got != want {
		t.Errorf("graph as it is read:\n%s\nwant\n%s", got, want)
	}

	// Subgraphs in json0.
	v := decode(t, renderResolved(t, `digraph G { subgraph cluster_x { label="C"; a; subgraph cluster_y { b } } { rank=same; c; d } a -> b }`, json0))
	objects := v["objects"].([]any)
	if v["_subgraph_cnt"] != 3.0 || len(objects) != 7 {
		t.Fatalf("subgraphs in json0: %v", v)
	}
	for i, name := range []string{"cluster_x", "cluster_y", "%1", "a", "b", "c", "d"} {
		o := objects[i].(map[string]any)
		if o["name"] != name || o["_gvid"] != float64(i) {
			t.Errorf("object %d: %v", i, o)
		}
		if i >= 3 && o["pos"] == nil {
			t.Errorf("node %s has no pos", name)
		}
	}
	x := objects[0].(map[string]any)
	if s, _ := json.Marshal([]any{x["subgraphs"], x["nodes"], x["edges"]}); string(s) != "[[1],[3,4],[0]]" {
		t.Errorf("cluster_x lists %s", s)
	}
	if e := v["edges"].([]any)[0].(map[string]any); e["pos"] == nil {
		t.Errorf("edge has no pos: %v", e)
	}

	// Drawing operations in json.
	v = decode(t, renderResolved(t, `digraph { a }`, jsonDraw))
	a := v["objects"].([]any)[0].(map[string]any)
	draw, ldraw := a["_draw_"].([]any), a["_ldraw_"].([]any)
	if len(draw) != 2 || draw[0].(map[string]any)["color"] != "#000000" || draw[1].(map[string]any)["op"] != "e" || draw[1].(map[string]any)["rect"] == nil {
		t.Errorf("_draw_: %v", draw)
	}
	if len(ldraw) != 3 || ldraw[0].(map[string]any)["size"] != 14.0 || ldraw[0].(map[string]any)["face"] != "Times-Roman" || ldraw[2].(map[string]any)["text"] != "a" {
		t.Errorf("_ldraw_: %v", ldraw)
	}
	if v["xdotversion"] != "1.7" {
		t.Errorf("xdotversion %v", v["xdotversion"])
	}

	// Anonymous subgraphs, numbered with the edges.
	for _, tt := range []struct {
		src   string
		names []string
	}{
		{`digraph { {rank=same; a} {rank=same; b} subgraph x {c} {d} }`, []string{"%1", "%3", "%5", "x", "%7"}},
		{`digraph { a -> b -> c; d; { rank=max; d } }`, []string{"%1", "%7"}},
	} {
		v := decode(t, renderResolved(t, tt.src, graphJSON))
		got := []string{v["name"].(string)}
		for _, o := range v["objects"].([]any) {
			if n := o.(map[string]any)["name"].(string); n == "x" || strings.HasPrefix(n, "%") {
				got = append(got, n)
			}
		}
		if strings.Join(got, " ") != strings.Join(tt.names, " ") {
			t.Errorf("%s: names %v, want %v", tt.src, got, tt.names)
		}
	}

	// Escapes.
	out := renderResolved(t, `digraph { a [label=<<TABLE><TR><TD></TD></TR></TABLE>>]; b [label="say \"hi\""] }`, graphJSON)
	for _, want := range []string{`"label": "<TABLE><TR><TD><\/TD><\/TR><\/TABLE>"`, `"label": "say \"hi\""`} {
		if !strings.Contains(out, want) {
			t.Errorf("escapes: no %s in\n%s", want, out)
		}
	}

	// Several graphs: one document after another.
	out = renderResolved(t, "digraph A { a }\ndigraph B { b }", graphJSON)
	dec := json.NewDecoder(strings.NewReader(out))
	var names []string
	for dec.More() {
		var v map[string]any
		if err := dec.Decode(&v); err != nil {
			t.Fatal(err)
		}
		names = append(names, v["name"].(string))
	}
	if strings.Join(names, " ") != "A B" {
		t.Errorf("several graphs: %v", names)
	}
}

func TestNoteFolderComponentJSON(t *testing.T) {
	const src = `digraph { a [shape=note label=A]; b [shape=folder label=A]; c [shape=component label=A]; a -> b -> c }`
	nodes := decode(t, render(t, src, jsonDraw))["objects"].([]any)
	for i, want := range []string{"c p5 c L2 c L2", "c p7", "c p12 c L4 c L4"} {
		var ops []string
		for _, raw := range nodes[i].(map[string]any)["_draw_"].([]any) {
			draw := raw.(map[string]any)
			op := draw["op"].(string)
			if points, ok := draw["points"].([]any); ok {
				op += strconv.Itoa(len(points))
			}
			ops = append(ops, op)
		}
		if got := strings.Join(ops, " "); got != want {
			t.Errorf("node %d: got %s, want %s", i, got, want)
		}
	}
}

func TestDoubleCircleJSON(t *testing.T) {
	const pen = `{"color":"#ff0000","grad":"none","op":"c"}`
	const fill = `{"color":"#ffff00","grad":"none","op":"C"}`
	const inner = `{"op":"e","rect":[22,22,18,18]}`
	const filled = `{"op":"E","rect":[22,22,18,18]}`
	const outer = `{"op":"e","rect":[22,22,22,22]}`
	const width = `{"op":"S","style":"setlinewidth(3)"}`
	const dash = `{"op":"S","style":"dashed"}`
	for _, tc := range []struct {
		attrs string
		ops   []string
	}{
		{"", []string{pen, inner, pen, outer}},
		{"style=filled", []string{pen, fill, filled, pen, outer}},
		{`style="dashed,filled" penwidth=3`, []string{width, dash, pen, fill, filled, dash, pen, outer}},
	} {
		src := `digraph { a [shape=doublecircle label="" color=red fillcolor=yellow ` + tc.attrs + `] }`
		node := decode(t, render(t, src, jsonDraw))["objects"].([]any)[0].(map[string]any)
		got, _ := json.Marshal(node["_draw_"])
		if want := "[" + strings.Join(tc.ops, ",") + "]"; string(got) != want {
			t.Errorf("%s: got %s, want %s", tc.attrs, got, want)
		}
	}
}

func TestBorderlessJSON(t *testing.T) {
	for _, shape := range []string{"plain", "none", "plaintext"} {
		for _, tc := range []struct {
			style, op string
			points    int
		}{
			{"penwidth=6", "", 0},
			{"style=filled penwidth=6", "P", 4},
			{`style="rounded,filled"`, "B", 25},
		} {
			src := `digraph { a [shape=` + shape + ` label=A fillcolor=yellow ` + tc.style + `] }`
			o := decode(t, render(t, src, jsonDraw))["objects"].([]any)[0].(map[string]any)
			if o["shape"] != shape || o["_ldraw_"] == nil {
				t.Errorf("missing %s label or shape: %v", shape, o)
			}
			if tc.op == "" {
				if o["_draw_"] != nil {
					t.Errorf("unexpected %s outline: %v", shape, o)
				}
				continue
			}
			d, _ := o["_draw_"].([]any)
			if len(d) < 3 {
				t.Fatalf("missing %s fill: %v", shape, o)
			}
			pen, fill, path := d[len(d)-3].(map[string]any), d[len(d)-2].(map[string]any), d[len(d)-1].(map[string]any)
			if pen["op"] != "c" || pen["color"] != "#fffffe00" || fill["op"] != "C" || fill["color"] != "#ffff00" ||
				path["op"] != tc.op || len(path["points"].([]any)) != tc.points {
				t.Errorf("%s %s: %v", shape, tc.style, d)
			}
		}
	}
}

func TestJSONDrawingStyles(t *testing.T) {
	v := decode(t, renderResolved(t, styledObjects, jsonDraw))
	objects := v["objects"].([]any)
	cl := objects[0].(map[string]any)["_draw_"].([]any)
	if len(cl) != 5 || cl[3].(map[string]any)["color"] != "#ffff00" || cl[4].(map[string]any)["op"] != "P" {
		t.Errorf("filled cluster: %v", cl)
	}
	node := objects[1].(map[string]any)["_draw_"].([]any)
	for i, want := range []string{"setlinewidth(0.5)", "dashed", "solid"} {
		if i >= len(node) || node[i].(map[string]any)["style"] != want {
			t.Errorf("style %d, want %q in %v", i, want, node)
		}
	}
	v = decode(t, renderResolved(t, invisibleObjects, jsonDraw))
	for _, obj := range v["objects"].([]any) {
		o := obj.(map[string]any)
		visible := o["name"] == "b"
		if (o["_draw_"] != nil) != visible || (o["_ldraw_"] != nil) != visible {
			t.Errorf("unexpected drawings for %v", o)
		}
	}
}
