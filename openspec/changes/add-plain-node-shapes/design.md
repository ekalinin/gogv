# Design

## Context

The first change in roadmap item 8 covers the two borderless shapes.
On `10e78f1`, `dot -Tplain` emits two unsupported-shape warnings and
reports a height of 2.5 inches for the graph below.

```dot
digraph {
  a [shape=plain label="A"]
  b [shape=none label="A"]
  c [shape=plaintext label="A"]
  a -> b -> c
}
```

The pinned `gogv-reference` image reports 2.2333 inches and keeps all
three shape names. The following probes used Graphviz 16.1.0 without
Pango, the default font and `-Tplain`. Dimensions are in inches.

| Input | plain | none and plaintext |
|---|---|---|
| `label="A"` | 0.14042 by 0.23333 | 0.75 by 0.5 |
| Same label, `width=2 height=1` | 0.14042 by 0.23333 | 2 by 1 |
| Same label, `width=0 height=0` | 0.14042 by 0.23333 | 0.36264 by 0.34444 |
| `label="A\nB"` | 0.14042 by 0.46667 | 0.75 by 0.57778 |
| Empty label | 0 by 0 | 0.75 by 0.5 |
| One 18 by 11 point cell, no borders, padding or spacing | 0.25 by 0.15278 | 0.75 by 0.5 |

## Goals / Non-Goals

Honor the existing text, empty-cell table and port contracts with both
shapes. Match the fill of the existing `plaintext` shape, including the
rounded fill that the current writer draws with square corners. Keep the
existing unsupported-feature diagnostics for other attributes, such as
node `margin` and `fixedsize`. General HTML, new routing modes and new
drawing primitives are outside this change.

## Decisions

1. Keep distinct names in the supported shape list and in the layout
   result. The plain writer reports the layout shape. Mapping `none` to
   `plaintext` there would lose the original name. Use one borderless
   shape test in layout and the drawing paths. Leave graph attributes
   intact for the graph-only formats.
2. In node sizing, use the measured label width and height directly for
   `plain`, including tables and zero dimensions. Setting both minima
   to zero would still add label margins. Let `none` follow the existing
   rectangular sizing of `plaintext`. Measure before changing rank
   orientation and keep per-cell offsets when transforming back.
3. Use a rectangle without stroke expansion for ordinary edge clipping.
   For `rankdir=LR`, `a [label="A"]` and `a -> b [arrowhead=none]`,
   the observed start x was 0.13874 inches for `plain` and 0.74899 for
   `none` and `plaintext`. The starts stayed fixed for pen widths 1
   and 6 and a filled node. Preserve the cell clipping path for named
   ports. In TB, a right cell of width 60 beside a left cell of width
   40 puts the right port 20 points right of the node center. Test the
   unported edge too, so always choosing the node center cannot pass.
4. Keep the node background separate from the label. An unfilled node
   has no outline operation. A filled rectangle uses a transparent pen.
   For `style="rounded,filled"` the pinned SVG has a stroke-free path
   for all three shapes. Reuse the rectangular rounded outline for that
   fill and keep clipping rectangular. A three-way fan from a `none`
   node kept identical edge coordinates with rounding on and off.
   Use the existing xdot and JSON conversion for the filled curve,
   with 25 points, lower-case `b` in xdot and upper-case `B` in JSON.
   PNG already rasterizes the SVG vocabulary.

## Risks / Trade-offs

- An empty `plain` label can give a zero-area graph. The isolated node
  has `bb="0,0,0,0"` and an 8 by 8 point SVG viewport. Check incoming
  and outgoing edges for finite geometry. The pinned command produces
  very short curves for those degenerate edges. Keep them as direct
  comparison probes and check actual attachment on nonempty labels.
- The three current DOT corpora contain no explicit `shape=plain` or
  `shape=none` assignment in a text search across 596 files. Record
  one mixed `output-formats` case with the pinned image and run the
  existing 610 cases separately to detect regressions. Keep previously
  recorded references unchanged.
- An unrelated shape warning such as `Mrecord` still serves as a
  negative control. Change those examples with actual record support.

## Follow-up shapes

The same image gave these results for the other six shapes. Each row
can be implemented and compared independently after this change.

| Order | Shapes | Evidence to carry forward |
|---|---|---|
| 2 | `doublecircle` | With label A, the outer diameter was 0.6114 inches versus 0.50029 for a circle. SVG filled the inner circle and left the outer ring unfilled. |
| 3 | `note`, `folder`, `component` | All measured 54 by 36 points for A. SVG showed a 6 point fold, a tab 4 points above the box and two tabs projecting 4 points left, respectively. Check drawing bounds separately from reported dimensions. |
| 4 | `cylinder` | The same box had a curved body and a separate unfilled arc across the top. Check the curved ends and attachment at multiple aspect ratios. |
| 5 | `Mrecord` | With two fields the SVG matched a rounded record after translation. Check nested fields, warnings and the CLI, library and playground examples that currently expect a fallback. |
