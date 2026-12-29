// SPDX-License-Identifier: MIT
// Provenance: original

package gogv

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

func TestRenderSVG(t *testing.T) {
	out, warnings, err := Render(context.Background(), "digraph { a -> b }", "svg")
	if err != nil || len(warnings) != 0 || !bytes.Contains(out, []byte("<title>a&#45;&gt;b</title>")) {
		t.Fatalf("out %s, warnings %v, err %v", out, warnings, err)
	}
}

func TestRenderNamedColors(t *testing.T) {
	const src = `digraph { node [color=ReD, style=filled, fillcolor=yellow]; a -> b [color=blue]; b [color=gray52, fontcolor="/X11/purple"] }`
	out, warnings, err := Render(t.Context(), src, "svg")
	if err != nil || len(warnings) != 0 {
		t.Fatalf("warnings %v, err %v", warnings, err)
	}
	for _, want := range []string{`fill="yellow" stroke="ReD"`, `fill="yellow" stroke="#858585"`, `fill="#a020f0">b</text>`, `fill="blue" stroke="blue"`} {
		if !bytes.Contains(out, []byte(want)) {
			t.Errorf("missing %s in %s", want, out)
		}
	}
	for format, want := range map[string]string{"canon": "color=nosuchcolor", "plain": "ellipse black lightgrey"} {
		out, warnings, err := Render(t.Context(), "digraph { a [color=nosuchcolor] }", format)
		if err != nil || len(warnings) != 1 || warnings[0].Default != "black" || !bytes.Contains(out, []byte(want)) {
			t.Errorf("%s: out %s, warnings %v, err %v", format, out, warnings, err)
		}
	}
}

func TestRenderSyntaxError(t *testing.T) {
	_, _, err := Render(context.Background(), "digraph { a -> }", "svg")
	var se *SyntaxError
	if !errors.As(err, &se) || se.Line != 1 || se.Near != "}" || err.Error() != "syntax error in line 1 near '}'" {
		t.Fatalf("err %#v", err)
	}
}

func TestRenderPartialOutput(t *testing.T) {
	const first = "digraph { rankdir=XX; a [shape=Mrecord] }"
	want, _, err := Render(t.Context(), first, "canon")
	if err != nil {
		t.Fatal(err)
	}
	out, warnings, err := Render(t.Context(), first+"\ndigraph { b -> }", "canon")
	if se, ok := errors.AsType[*SyntaxError](err); !ok || se.Near != "}" || !bytes.Equal(out, want) {
		t.Fatalf("output %q, error %v", out, err)
	}
	if len(warnings) != 2 || warnings[0].Feature != "rankdir=XX" || warnings[1].Feature != "shape=Mrecord" {
		t.Errorf("warnings %v", warnings)
	}
}

func TestRenderFormats(t *testing.T) {
	src := `digraph G { subgraph cluster_x { a } a -> b [label="x"] }`
	for _, f := range Formats() {
		out, warnings, err := Render(context.Background(), src, f)
		if err != nil || len(warnings) != 0 || len(out) == 0 {
			t.Errorf("%s: %d bytes, warnings %v, error %v", f, len(out), warnings, err)
		}
	}
	if len(Formats()) != 15 {
		t.Errorf("%d formats, want 15", len(Formats()))
	}
	dot, _, _ := Render(context.Background(), src, "dot")
	gv, _, _ := Render(context.Background(), src, "gv")
	if !bytes.Equal(dot, gv) {
		t.Error("gv differs from dot")
	}
	var fe *FormatError
	if _, _, err := Render(context.Background(), "digraph {}", "foo"); !errors.As(err, &fe) ||
		err.Error() != `Format: "foo" not recognized. Use one of: canon plain plain-ext svg svg_inline dot gv xdot xdot1.2 xdot1.4 json json0 dot_json xdot_json png` {
		t.Errorf("foo: %v", err)
	}
}

func TestFormatsScenarios(t *testing.T) {
	ctx := context.Background()
	first := Formats()
	if len(first) != 15 || first[14] != "png" {
		t.Fatalf("%d formats, want 15", len(first))
	}
	for _, f := range first {
		if _, _, err := Render(ctx, "digraph { a }", f); err != nil {
			t.Errorf("%s: %v", f, err)
		}
	}

	// A caller changes the list it got: Render and later lists do not see it.
	changed := Formats()
	changed[slices.Index(changed, "svg")] = "pdf"
	_ = append(changed, "jpg")
	var fe *FormatError
	_, _, err := Render(ctx, "digraph { a }", "jpg")
	if !errors.As(err, &fe) {
		t.Fatalf("jpg: %v, want a *FormatError", err)
	}
	_, list, _ := strings.Cut(err.Error(), "Use one of: ")
	if listed := strings.Fields(list); !slices.Contains(listed, "svg") || slices.Contains(listed, "pdf") || !slices.Contains(listed, "png") || slices.Contains(listed, "jpg") {
		t.Errorf("jpg: %q", err)
	}
	if out, _, err := Render(ctx, "digraph { a }", "svg"); err != nil || !bytes.Contains(out, []byte("<svg")) {
		t.Errorf("svg: %d bytes, %v", len(out), err)
	}
	if next := Formats(); !slices.Equal(next, first) {
		t.Errorf("next list %v, want %v", next, first)
	}
}

// TestReadmeExample keeps the picture of the README, docs/example.svg, the
// output of docs/example.gv.
func TestReadmeExample(t *testing.T) {
	src, err := os.ReadFile("docs/example.gv")
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("docs/example.svg")
	if err != nil {
		t.Fatal(err)
	}
	got, warnings, err := Render(context.Background(), string(src), "svg")
	if err != nil || len(warnings) != 0 {
		t.Fatalf("docs/example.gv: warnings %v, error %v", warnings, err)
	}
	if !bytes.Equal(got, want) {
		t.Error("docs/example.svg is out of date: go run ./cmd/dot -Tsvg docs/example.gv > docs/example.svg")
	}
}

func TestDocumentationStyles(t *testing.T) {
	src, err := os.ReadFile("testdata/conformance/cases/output-formats/documentation-styles.gv")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range Formats() {
		out, warnings, err := Render(t.Context(), string(src), f)
		if err != nil || len(warnings) != 0 || len(out) == 0 {
			t.Errorf("%s: %d bytes, warnings %v, error %v", f, len(out), warnings, err)
		}
	}
}

func TestRenderWarnings(t *testing.T) {
	out, warnings, err := Render(context.Background(), "digraph { a [shape=Mrecord] }", "svg")
	if err != nil || len(out) == 0 {
		t.Fatal(err)
	}
	if len(warnings) != 1 || warnings[0].Object != "node a" || warnings[0].Feature != "shape=Mrecord" ||
		warnings[0].Default != "ellipse" || !warnings[0].NotSupportedYet() {
		t.Fatalf("warnings %+v", warnings)
	}
}

func TestParallelRenders(t *testing.T) {
	src := "digraph { a -> b -> c; a -> c; b -> d; d -> a; c -> e; e -> f; a -> f }"
	want, _, err := Render(context.Background(), src, "svg")
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	var bad int
	for range 100 {
		wg.Go(func() {
			got, _, err := Render(context.Background(), src, "svg")
			if err != nil || !bytes.Equal(got, want) {
				mu.Lock()
				bad++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	if bad > 0 {
		t.Fatalf("%d of 100 parallel renders differ", bad)
	}
}

func TestCanceledRender(t *testing.T) {
	var b strings.Builder
	b.WriteString("digraph {\n")
	for i := range 300 {
		fmt.Fprintf(&b, "n%d -> n%d; n%d -> n%d;\n", i, i+1, (i*7)%300, (i*13)%300)
	}
	b.WriteString("}\n")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	out, _, err := Render(ctx, b.String(), "svg")
	if !errors.Is(err, context.Canceled) || len(out) != 0 {
		t.Fatalf("out %d bytes, err %v", len(out), err)
	}
}

// TestSelfContained checks that the packages of the library import nothing
// that starts processes, opens files, reads the environment or uses the
// network.
func TestSelfContained(t *testing.T) {
	cmd := exec.Command("go", "list", "-deps", "-json", ".")
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	forbidden := []string{"os", "os/exec", "net", "net/http", "syscall", "io/fs", "path/filepath"}
	dec := json.NewDecoder(bytes.NewReader(out))
	for {
		var p struct {
			ImportPath string
			Imports    []string
			Standard   bool
		}
		if err := dec.Decode(&p); err != nil {
			break
		}
		if p.Standard {
			continue
		}
		for _, imp := range p.Imports {
			if slices.Contains(forbidden, imp) {
				t.Errorf("%s imports %s", p.ImportPath, imp)
			}
		}
	}
}

// TestWebAssembly renders a graph in the GOOS=js GOARCH=wasm build under
// Node.js and compares it with the native output.
func TestWebAssembly(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs a WebAssembly module")
	}
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node not found")
	}
	goroot, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		t.Fatal(err)
	}
	runner := filepath.Join(strings.TrimSpace(string(goroot)), "lib", "wasm", "go_js_wasm_exec")
	wasm := filepath.Join(t.TempDir(), "check.wasm")
	build := exec.Command("go", "build", "-o", wasm, "./internal/wasmcheck")
	build.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	src := "digraph { a -> b -> c; a -> c; c -> a }"
	run := exec.Command(runner, wasm, src)
	// The WebAssembly runtime passes the environment to the module, which
	// limits its size: keep it small.
	run.Env = []string{"PATH=" + os.Getenv("PATH")}
	got, err := run.Output()
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	want, _, err := Render(context.Background(), src, "svg")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("WebAssembly output differs:\n%s\nnative:\n%s", got, want)
	}
}

func TestSeveralPNGs(t *testing.T) {
	a, b := "digraph A {a}", "digraph B {b}"
	render := func(src string) []byte {
		data, _, err := Render(t.Context(), src, "png")
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	if !bytes.Equal(render(a+"\n"+b), append(render(a), render(b)...)) {
		t.Fatal("PNG stream differs from the two images in input order")
	}
}

// cancelAfterChecks cancels a real context at a deterministic checkpoint.
type cancelAfterChecks struct {
	context.Context
	cancel        context.CancelFunc
	checks, limit int
}

func (c *cancelAfterChecks) Err() error {
	c.checks++
	if c.checks == c.limit {
		c.cancel()
	}
	return c.Context.Err()
}

func TestCancelDuringPNG(t *testing.T) {
	var graph strings.Builder
	graph.WriteString("digraph {")
	for i := range 120 {
		fmt.Fprintf(&graph, "n%d -> n%d; ", i, i+1)
	}
	graph.WriteString("}")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	c := &cancelAfterChecks{Context: ctx, cancel: cancel}
	if _, _, err := Render(c, graph.String(), "svg"); err != nil {
		t.Fatal(err)
	}
	// SVG and PNG share all layout checkpoints. The next 100 checks occur
	// while reading the SVG elements to paint the PNG.
	c.limit, c.checks = c.checks+100, 0
	data, _, err := Render(c, graph.String(), "png")
	if !errors.Is(err, context.Canceled) || len(data) != 0 {
		t.Fatalf("got %d bytes, error %v", len(data), err)
	}
}

func TestRenderDrawingStyles(t *testing.T) {
	const src = `digraph {
		subgraph cluster_x { style=filled; fillcolor=yellow; a [style=invis] }
		b [style="filled,dashed", penwidth=3]; a -> b [style="bold,dashed"]
	}`
	for format, wants := range map[string][]string{
		"svg":   {`<polygon fill="yellow" stroke="black"`, `stroke-width="3" stroke-dasharray="5,2"`, `stroke-width="2" stroke-dasharray="5,2"`},
		"plain": {"a invis ellipse black lightgrey", "b filled,dashed ellipse black lightgrey", "bold,dashed black"},
		"canon": {"style=invis", `style="filled,dashed"`, `style="bold,dashed"`, "penwidth=3", "fillcolor=yellow"},
	} {
		out, warnings, err := Render(t.Context(), src, format)
		if err != nil || len(warnings) != 0 {
			t.Fatalf("%s: warnings %v, err %v", format, warnings, err)
		}
		for _, want := range wants {
			if !bytes.Contains(out, []byte(want)) {
				t.Errorf("%s lacks %q:\n%s", format, want, out)
			}
		}
	}
}
