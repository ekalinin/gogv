# Design

## Context

See [the proposal](proposal.md) for the gopuml case. With gogv v0.5.0
the input produces three warnings. The pinned `gogv-reference` image
(Graphviz 16.1.0 without Pango) produces the following measurements.

| Input | Observation |
|---|---|
| Original graph | The drawing is 97.967 by 219.4 points. The SVG is 106 by 227 points. |
| `node2` | The yellow diamond occupies 1.3607 by 0.5 inches. Its filled path has 25 points in xdot. |
| `node3` | The rounded record measures 54 by 75.4 points. Its outline spans y = 0.5 to 74.9, with separators at 50.1 and 25.3. |
| `{ a \| b \| c }` by itself, `rankdir=LR` | Three side-by-side fields in a 67.428 by 37 point box. |
| `shape=record` without a label | SVG draws the name. Plain output retains the default label expression. |

## Goals and non-goals

Use the existing DOT parser, font metrics and renderers. Share field
geometry across the formats. Limit support to text records without port
declarations, the DOT color name `yellow`, and the shapes in #50.
Keep HTML table colors, port routing, other named colors, `Mrecord` and
other rounded polygons outside this change.

## Decisions

### Resolve features before layout

Check `yellow` in the shared DOT color check in `internal/attrs`. Preserve
its spelling for plain and SVG. Use the existing color conversions for
xdot and PNG to obtain RGB (255, 255, 0). Rewriting the input to hex at
parse time would also change canonical output. Preserve unsupported-color
warnings, including the existing `red` control.

Use the same record parser for attribute checks and node layout. Check
the effective shape and label after defaults have been applied. If a
record contains port declarations, HTML or invalid grouping, keep the
previous ellipse fallback and explain the unsupported feature. This
prevents an accepted shape from silently dropping content or misrouting
an edge. Keep warnings for rounded hexagons and octagons.

### Parse fields before expanding text

Follow the separation used for table labels in `internal/label`. Parse
unescaped separators and nested groups in the source label first.
Splitting a string on every bar loses escaped bars, empty fields and
group boundaries. Apply the existing text expansion and line measurement
to the leaves, so a delimiter in a substituted node name stays text.
Preserve the source label for plain output.

Size groups from their children, summing along the group axis and taking
the maximum across it. Reuse the existing text margins and node size
minima. Distribute surplus space when assigning field bounds. Use the
observed half-point inset at each horizontal outer border. Account for
the graph direction once when choosing the outer orientation. Store
leaf text, bounds and divider segments relative to the node, so graph
translations move them together. Keep ordinary labels on their current
path. The empty-cell HTML table representation cannot express these
text groups.

### Share geometry across renderers

Use the existing diamond vertices and construct cubic segments along the
sides as in `RoundedOutline`. In the 72 by 36 point control, the first
point is (25.27, 30.63) in bottom-up coordinates, 12 points down the
slope from the top vertex. Limit the inset for short sides. Preserve
diamond sizing and check clipping against the connected example before
changing edge routing. Round only the outside of a record.

SVG and xdot consume the same points, separators and field labels.
Use the existing polyline and Bezier operations, including filled `b`
in xdot. Write leaf boxes in label order in `setLayoutAttrs` so DOT and
laid-out JSON agree. The JSON drawing comes from xdot, and PNG already
paints SVG paths and polylines. A separate raster layout would duplicate
geometry. Keep layout attributes out of the graph-only formats.

## Risks and trade-offs

- A missing or misplaced divider can escape a whole-image similarity
  check. Assert the field rectangles, separator endpoints, labels and
  order of drawing operations as well as running conformance.
- An existing warning test can keep passing by accident if another
  attribute fails. Use a single `Mrecord` node in each negative example
  and assert zero warnings on the original graph.
- The reference has fractional field positions. Compare the isolated
  record's `rects` directly. Treat layout coordinates according to the
  existing conformance contract and retain checks for missing attributes,
  counts and ordering.
- Keep the gopuml verification in a disposable checkout. Its exception
  stays in the downstream repository until it adopts a release with the
  fix.
