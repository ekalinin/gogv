# gogv

A Go implementation of the Graphviz `dot` program: it lays out graphs written
in the DOT language and writes them as SVG, PNG and in the other output formats of
`dot`. It needs no cgo, no embedded WebAssembly and no installed Graphviz, and
it works as:

- a Go library (`gogv.Render`), safe for concurrent use
- a `dot` command line
- a WebAssembly module (`GOOS=js GOARCH=wasm`)

![The stages of gogv, laid out by gogv](docs/example.svg)

The picture is gogv's SVG output for [`docs/example.gv`](docs/example.gv).
The [landing page](https://ekalinin.github.io/gogv/) has a playground that
lays out DOT in the browser, with the WebAssembly build of the latest release.

gogv is not affiliated with or endorsed by the Graphviz project.

## Clean-room implementation

gogv is written from published papers, the Graphviz documentation and the
observed behavior of Graphviz 16.1.0, used as a black box. It contains no code
from Graphviz or from its ports and bindings. Every Go file names its sources
in `Provenance:` lines (`make provenance` checks them):

- Gansner, Koutsofios, North and Vo, "A Technique for Drawing Directed Graphs"
  (IEEE TSE, 1993): ranking, crossing minimization, positioning
- Dobkin, Gansner, Koutsofios and North, "Implementing a General-Purpose Edge
  Router" (Graph Drawing 1997): edge routing
- the Graphviz documentation (https://graphviz.org/documentation/)
- outputs of Graphviz 16.1.0 for chosen inputs

Text is measured with tables generated from the Liberation 2.1.5 fonts, which
are metrically compatible with Times New Roman, Arial and Courier New. PNG draws
the outlines of a subset of those fonts, distributed under the SIL Open Font
License 1.1 (see `internal/glyphs/OFL.txt`). Elementary functions come from a
port of fdlibm, so that the output is the same, byte for byte, on every platform.

## Status

gogv supports:

- the whole DOT grammar, read as the reference reads it
- the layout of graphs without compass points and HTML-like labels other
  than table labels:
  shapes `rect`, `box`, `rectangle`, `box3d`, `note`, `folder`, `component`,
  `plaintext`, `none`, `plain`, `point`, `ellipse`, `oval`, `circle`,
  `doublecircle`, `diamond`, `hexagon`, `octagon` and
  `record` with plain-text fields and nested groups,
  `style=rounded` on rectangles, records, diamonds and borderless fills;
  plain-text labels; `width`, `height`, `fontname`,
  `fontsize`, and `color`, `fillcolor` and `fontcolor` written as `#rrggbb`
  or a case-insensitive [X11 color name](https://graphviz.org/doc/info/colors.html#x11)
  such as `red`, `blue` or `gray52`;
  `tooltip` and `id` on nodes; `minlen`, `weight`,
  `constraint`, `arrowhead` and `arrowtail`
  (`normal`, `empty`, `none`), `dir`, `arrowsize`, `tooltip` and
  `labeltooltip` on edges; `nodesep`, `ranksep`, `rankdir=TB|BT|LR|RL`,
  `splines=spline|polyline`, a graph label placed by `labeljust`
- clusters, nested, with a plain-text label placed by `labeljust` (`c`, `l`,
  `r`), and `color`; `rank=same|min|max|source|sink` on
  subgraphs
- `solid`, `dashed`, `dotted`, `bold` and `invis` on nodes, edges and
  clusters, and `filled` with `fillcolor` on nodes and clusters.
  Styles can be combined, as in `style="filled,dashed"`. An explicit
  `penwidth` overrides `bold`. Invisible objects still take up space
- edge labels, on edges between ranks, flat edges and loops, in the edge's
  `fontname`, `fontsize` and `fontcolor`; external labels: `xlabel` on nodes
  and edges, `headlabel` and `taillabel`; `sametail`
- table labels (`TABLE` of rows of empty cells) on nodes, edges and
  clusters, with `BORDER`, `CELLBORDER`, `CELLSPACING`, `CELLPADDING`,
  `BGCOLOR`, `COLOR`, `FIXEDSIZE`, `WIDTH`, `HEIGHT` and `PORT` on the table,
  and `BORDER`, `CELLPADDING`, `BGCOLOR`, `COLOR`, `COLSPAN`, `FIXEDSIZE`,
  `WIDTH`, `HEIGHT` and `PORT` on its cells
- node ports: edge ends written `node:port`, or set by `tailport` and
  `headport`, attach to the cell of a table label with that `PORT`, in the
  positioning, the order and the routes
- the output formats: `svg`, `svg_inline`, `plain`, `plain-ext`, `canon`,
  `dot`, `gv`, `xdot`, `xdot1.2`, `xdot1.4`, `json`, `json0`, `dot_json`,
  `xdot_json` and `png` (at 96 dpi)

The borderless shapes `none` and `plaintext` keep the usual label margins
and size minima. A `plain` node takes the exact size of its text or table,
even with explicit `width` and `height`.

Not supported yet, among others:

- other color schemes, color lists, `bgcolor`
- `style=striped`, `style=rounded` on clusters, `peripheries`
- port declarations and HTML labels on records, other shapes such as
  `Mrecord`, and other arrow types such as `vee`
- `splines` other than `spline` and `polyline`, such as `ortho`
- compass points (`a:n -> b`), `compound` with `lhead` and `ltail`,
  `concentrate`
- HTML-like labels other than tables of empty cells: text in cells, and text
  markup such as `<B>` and `<FONT>`
- fonts other than the Times, Helvetica and Courier families (including
  Times New Roman, Arial and Courier New), which are measured as Times
- `URL`, `href`, `target`, `tooltip` on graphs and clusters, `id` on
  edges, graphs and clusters, and images
- the other layout engines (`-Kneato`, `-Kfdp`, ...) and the other output
  formats, such as `jpg`, `pdf` and `cmapx`

A Graphviz feature that is not supported yet gives a warning that says so and
names the default used instead; attributes that Graphviz does not document
are ignored, as Graphviz ignores them.

## Installation

Go 1.26 or later is needed. The command line:

```sh
go install github.com/ekalinin/gogv/cmd/dot@latest
```

The command is named `dot`, as Graphviz's is: when Graphviz is installed
too, the `dot` found first in `PATH` runs. `dot -V` tells them apart (see
[Command line](#command-line)).

The library:

```sh
go get github.com/ekalinin/gogv
```

## Building

```sh
go build -o dot ./cmd/dot
echo 'digraph { a -> b -> c; a -> c }' | ./dot -Tsvg > out.svg
./dot -V
```

## Library

`gogv.Render` lays out every graph of DOT text and writes it in one of
`gogv.Formats()`, with the bytes that `dot -T<format>` writes:

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/ekalinin/gogv"
)

func main() {
	out, warnings, err := gogv.Render(context.Background(), "digraph { a -> b }", "svg")
	if err != nil {
		log.Fatal(err)
	}
	for _, w := range warnings {
		fmt.Fprintln(os.Stderr, "warning:", w)
	}
	os.Stdout.Write(out)
}
```

The warnings are returned, not written: a `gogv.Warning` names the object,
the feature that is not supported yet and the default used instead. A syntax
error is a `*gogv.SyntaxError` with its line, and a format that `Render` does
not write is a `*gogv.FormatError`. `Render` is safe for concurrent use and
stops with the context's error when the context is canceled.

## Command line

`dot` reads the files named on its command line, or standard input, and
writes to standard output or to the file of `-o`. It accepts `-T<format>`,
`-o<file>`, `-V`, `-Kdot` and the three attribute flags below. Other flags
give exit status 1. `-V` writes
`dot - graphviz version 16.1.0 (gogv VERSION)`, so that programs that read the
Graphviz version from it find the version gogv follows.

Use `-Gname=value` for a graph attribute, `-Nname=value` for a node default
and `-Ename=value` for an edge default. This example draws two boxes from
left to right with a red edge between them.

```sh
echo 'digraph { a -> b }' | dot -Grankdir=LR -Nshape=box -Ecolor=red -Tsvg > boxes.svg
```

Keep the name attached to the flag. A name alone sets the value to `true`,
and `name=` sets an empty value. The last setting for each flag and name
wins across all graphs and files in the command. It overrides matching
root declarations. Subgraphs can set their own defaults, and individual
nodes and edges can override them.

## Conformance

The outputs are compared with those of Graphviz 16.1.0 built without Pango, in
a pinned container (`tools/reference/Dockerfile`), layer by layer: `canon`
byte for byte, `plain` by nodes, edges and size (within 5%), and `svg` by size
(within 5%) and the structural similarity of the rasterized documents (SSIM
of at least 0.90). PNG uses the same thresholds against the reference SVG at
96 dpi. `dot`, xdot and JSON output are parsed and must have the
reference's objects, attributes and drawing operations, with values equal but
for the numbers of the layout, and a size within 5%; `dot_json` and
`xdot_json` are compared byte for byte. The corpus is the curated cases of
`testdata/conformance/cases` and, when collected with `make harvest`, the DOT
that gopuml generates for its own conformance cases.

For a local run, fetch the rasterizer and fonts and run the tests.
The curated and CLI cases are in the repository. The tests also use any
gopuml corpora you have collected, including those from a local checkout.

```sh
tools/reference/fetch-tools.sh
go generate ./internal/textmetrics  # fetch the Liberation fonts
make conformance                   # compare and write conformance-report.md
```

CI runs `make conformance-full` on pull requests and pushes to `main`.
It requires both gopuml corpora from the pinned release, checks their
case counts and requires the canon, plain and SVG references for every
harvested case. CI caches the inputs and references and compares the
current build on every run. To reproduce that check after fetching the
rasterizer and fonts, run the following commands.

```sh
make reference-image      # build the reference image (Docker)
make harvest              # replace the cached gopuml inputs and references
make conformance-full
```

`make harvest` fetches gopuml at the version `GOPUML_VERSION` of the
`Makefile` through the Go module proxy, and the Vega cases of its corpus with
gopuml's own script, so it needs network access as well as Docker and the
reference image; no gopuml checkout is needed. `make harvest GOPUML=<dir>`
harvests from a local gopuml checkout instead. The report names the corpora
of the run and the gopuml that each harvested corpus comes from.

Use `make reference` to record the references of the curated cases and
`make determinism` to compare native, amd64 and WebAssembly outputs.

`conformance-report.md` has the current results. Cases that use a feature
that is not supported yet are reported as such; the remaining differences
are listed in `testdata/conformance/known-differences.yaml`.

For the gopuml corpora, the report also judges a proxy of gopuml's own
check, which compares gopuml's drawings with upstream PlantUML's: a `plain`
size within 2%, every node and edge label center within 2% of the graph
size, and an SVG at SSIM 0.90 or more. The proxy changes no outcome. A graph
that does not pass it can be reduced to a small input that still does not:

```sh
make reduce IN=.cache/gopuml-dot/vega-scxml/state2-1.gv OUT=reduced.gv
```

`tools/reduce` removes statements, attributes and subgraphs while gogv's
layout still differs from the reference's on a node or label that differs in
the original, and caches the reference's outputs in `.cache/reduce`;
`-on "node a"` keeps it on one object.

## Releasing

A release is a tag `vX.Y.Z` on a commit of `main` that CI passed, with its
notes in `docs/releases/vX.Y.Z.md`:

1. Write `docs/releases/vX.Y.Z.md`, name `vX.Y.Z` on the landing page
   (`site/index.html`: its `gogv-release` meta tag, its installation commands
   and the conformance results of the notes), and merge them into `main` in
   a pull request. The tests fail until the page names the newest notes.
2. Once CI has passed on the merge commit, run on an up-to-date `main`:

   ```sh
   make release VERSION=vX.Y.Z
   ```

   It checks the version, the notes, the branch, that tracked files have no
   uncommitted change (untracked files, such as an OpenSpec change not
   archived yet, do not count), that the tag does not exist yet and that CI
   passed, then tags the commit, pushes the tag and creates the GitHub
   release with the notes. It needs `gh`, logged in. The push of the tag
   deploys the landing page with the playground of the release.

A pushed tag is never moved: once the Go module proxy has fetched it, its
content is fixed. The release is then installed with
`go install github.com/ekalinin/gogv/cmd/dot@vX.Y.Z`.

## Contributing

Contributions follow the clean-room rules, the checks and the conventions of
[CONTRIBUTING.md](CONTRIBUTING.md).

## License

MIT. See `LICENSE` and `NOTICE`.
