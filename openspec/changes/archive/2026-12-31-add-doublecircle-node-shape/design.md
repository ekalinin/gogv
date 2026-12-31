# Design

## Context

See proposal.md for the user-visible problem. On `665c419`, the following
graph produces an unsupported-shape warning and measures 0.75 by 1.5003
inches in `plain`. The pinned `gogv-reference` image (Graphviz 16.1.0
without Pango) reports 0.6114 by 1.6117 inches without a warning.

```dot
digraph {
  a [shape=circle label=A]
  b [shape=doublecircle label=A style=filled color=red fillcolor=yellow]
  a -> b
}
```

The following paired probes used `-Tplain` and the default font. Diameters
are in inches. The current gogv `circle` matched the reference in all
nine controls to the precision printed.

| Label | Dimensions supplied | circle | doublecircle |
|---|---|---|---|
| Empty | Neither | 0.5 | 0.61111 |
| Empty | `width=1` | 1 | 1.1111 |
| Empty | `height=0.25` | 0.25 | 0.36111 |
| Empty | `width=0 height=0` | 0.02 | 0.13111 |
| A | Neither | 0.50029 | 0.6114 |
| A | `width=1 height=0.75` | 1 | 1.1111 |
| wide label | Neither | 1.4164 | 1.5275 |
| `A\nB` | Neither | 0.8171 | 0.92821 |
| One fixed 48 by 12 point cell | Neither | 1.069 | 1.1802 |

The table used zero borders, spacing and padding. The observed empty
circle corrects an ambiguity in the general minimum width rule in
`dot-layout`. The existing circle calculation already gives 36 points.

## Goals / Non-Goals

Keep one shape identity and one measured size throughout layout. Preserve
the existing single circle and the separate warning for `peripheries`.
Multiple outlines on arbitrary shapes, new attributes and a new raster
primitive are outside this change.

## Decisions

1. Register the value in `internal/attrs` and the canonical shapes in
   `internal/layout`. Reuse both stages of regular circle sizing, including
   the final expansion for the label. Add eight points to each dimension
   only after sizing. Increasing just the minimum would lose the outer
   ring allowance on wide labels. Keep the four-point gap between the
   radii in one place shared by measurement and drawing.
2. Store the outer width and height. This lets rank spacing, bounds and
   ordinary edge clipping use the same dimensions. Include the shape in
   the elliptic clipping path. A rectangular fallback can pass an axial
   edge test. A diagonal fan distinguishes it. With
   `digraph { a [shape=doublecircle label=""]; a -> {b c d} [arrowhead=none] }`
   the left edge starts at (1.1678, 1.0787) inches. Bold alone leaves the
   three curves unchanged. With `penwidth=6` the left start is (1.1431,
   1.0533). Use the existing stroke allowance exactly once.
3. In SVG and xdot, draw the inner ellipse using the existing fill and
   stroke rules, then the unfilled outer ellipse, before the normal
   label pass. For `label=A` the reference radii are 18.01 and 22.01
   points at SVG precision. A single thick stroke would lose the
   transparent space between them. Apply line styles and the pen again
   for the outer ellipse in xdot, as for additional lines on a box.
   The observed dashed pair has one width operation, two dash operations
   and two pens. JSON already decodes both ellipse operations. PNG
   already rasterizes the SVG elements.

## Risks / Trade-offs

- Rounding in formatted output can obscure the radius difference.
  Compare full-precision diameters with the `circle` control before
  checking the displayed values. Include both explicit dimensions and
  the default sizing path.
- An extra filled ellipse can cover the inner disk. Check the operation
  order and sample the center, strokes and gap in a PNG with no text.
  Compare the full image with the pinned rasterizer as well.
- A case-insensitive search for `doublecircle` in the 597 DOT inputs of
  the curated and pinned gopuml corpora found no occurrence. Run the
  611 existing cases, then add the mixed example above to cover this
  path in every format. Preserve the existing references and thresholds.
