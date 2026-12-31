# Design

## Context

The mixed case for `output-formats` is

```dot
digraph { a [shape=note label=A]; b [shape=folder label=A]; c [shape=component label=A]; a -> b -> c }
```

With the code merged in #82, `-Tplain` warns three times and reports
three ellipses. The pinned `gogv-reference` image (Graphviz 16.1.0
without Pango) reports the requested names. Both give a 0.75 by 2.5 inch
graph, identical node positions and identical edge coordinates. Checking
only dimensions or a vertical edge would miss the error.

## Goals / Non-Goals

Use the existing box calculation and keep the requested name through
layout and output. Share drawing coordinates between formats. Leave
`box3d`, record fields, unsupported shapes and `peripheries` unchanged.
No new renderer or public types are needed.

## Decisions

### Use a rectangle for layout and clipping

Register each name in `internal/attrs` and the shape map in
`internal/layout/node.go`. Include them in `isRectangular`, leave them
out of `canRound` and use rectangular containment in `insideOutline`.
Mapping them to `box` at input would lose their identities. Clipping to
the drawn polygon would cut into the note and extend the box for tabs.
The general polygon containment test also assumes a convex outline.

In paired `plain` probes each shape matched `box`. With label `A` the
size was 54 by 36 points. With zero width and height the empty label
gave 0.01 by 0.02 inches and `wide label` gave 1.0267 by 0.34444 inches.
The single 72 by 30 point table cell in the layout spec gave an 88 by 38
point box. For each isolated default node the reference reported
`bb="0,0,54,36"`, with a 62 by 44 point SVG viewport.

The edge scenarios in `dot-layout` use `arrowhead=none` so the first
point of each curve is visible in `plain`. For the BT fan the rightmost
curve starts at (2.2496, 0.50671) inches by the folded corner and the next
at (1.9986, 0.50421) under the folder tab. With `penwidth=6` these become
(2.2889, 0.53213) and (2.0169, 0.53989). For the RL fan with `nodesep=0.625`
the two curves start at (1.2444, 0.97641) and (1.2444, 0.63887), within
the vertical spans of the component tabs. Each matches its box control.

### Derive drawing points once

Use `PolygonVertices` for the outline and supply the open polylines
alongside `Box3DLines` in `internal/layout/route.go`. Express the points
relative to the center, y up, after the layout orientation is known.
The marks stay on the same sides in TB, BT, LR and RL. Use `half` and
round products to `float64` before adding offsets, as in the neighboring
polygon calculations.

For clarity the measurements below use the lower left of the box as
(0, 0), with width W and height H in points. The following rule fits the
SVG probes. Let `s = min(W, H, 36) / 36`, `f = 6s` and `t = 4s`.

| W by H | Fold f | Tab height t | Folder base |
|---|---|---|---|
| 54 by 36 | 6 | 4 | 27 |
| 144 by 72 | 6 | 4 | 27 |
| 18 by 72 | 3 | 2 | 13.5 |
| 72 by 18 | 3 | 2 | 13.5 |
| 36 by 9 | 1.5 | 1 | 6.75 |
| 7.2 by 7.2 | 1.2 | 0.8 | 5.4 |

- For `note` start at (W-f, H), visit the upper left, lower left and
  lower right, then (W, H-f). Draw one line from the first point to
  (W-f, H-f) and one from the last point to that same corner.
- For `folder` start at (W, H), then (W-3s, H+t), (W-24s, H+t) and
  (W-27s, H). Finish at the upper left, lower left and lower right.
  The tab is part of the polygon.
- For `component` start at the upper right and continue to the upper
  left. For each y in H-t and 2t, in that order, visit (0, y), (-t, y),
  (-t, y-t), (0, y-t). Finish at the lower left and lower right.
  For each tab draw the open line (0, y), (t, y), (t, y-t), (0, y-t).

### Preserve stroke boundaries

Keep the existing polygon fill and label paths. Let the SVG and xdot
node line writers accept a sequence of points, keeping the existing
two-point callers equivalent. Splitting a four-point line into three
segments would restart the dash pattern and change the operation count.
Use the existing SVG rasterization and JSON drawing conversion.

In `xdot`, `xdot1.2` and `xdot1.4` the 72 by 18 point probe with
`style="rounded,filled"` gave `P 5 L 2 L 2`, `P 7` and `P 12 L 4 L 4`,
omitting color operations here. JSON gave the same groups. With dashed
strokes the width is set once per node and each polyline repeats the
dash style and pen. The interior lines are open and unfilled.

## Risks / Trade-offs

- A tab can reach the viewport boundary. Keep the reference padding and
  test both the viewBox and visible pixels at the top and left.
- A single mixed graph misses reduced sizes and diagonal clipping.
  Pair it with the size and fan controls above and test the exact point
  order before rounding to output precision.
- Changes to shared stroke writers can alter existing output. Compare
  all 612 original cases before adding the mixed graph, with particular
  attention to record separators and `box3d`.
