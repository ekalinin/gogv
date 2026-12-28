# Proposal

## Why

On `48a7cf6`, all 354 passing drawings with unambiguous edge pairs and
matching point counts differ from the pinned reference in at least one
`plain` control point. Even for `a -> b` the output gives consumers of
`pos` the painted triangle tip where Graphviz gives the attachment point.

## What Changes

- Clip the curve near each node's stroked outline, including box and
  ellipse endpoints. Account for the gap at a table cell's exposed side.
- Trim a curve for arrows separately from constructing the arrow polygons.
  Preserve the direction of each end, arrow size and explicit pen width.
- **BREAKING** Correct the meaning of the `s,` and `e,` coordinates in
  attributed DOT and its derived formats. They report where the edge
  meets its node or port before shortening the curve for arrows. Readers
  that need the painted triangle can use the drawing operations.
- Compare geometry before and after on the same inputs. Keep the
  conformance thresholds, reference files and gopuml version fixed.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `dot-layout` defines the clipped ends of splines and how much of a
  curve remains visible next to an arrow or a cell port.
- `output-formats` distinguishes the edge attachment markers in `pos`
  from the polygon vertices in xdot and JSON drawing operations.

## Impact

The shared layout supplies the CLI, Go API and playground. Coordinate
values can change in laid-out formats, including SVG and PNG. The Go
API signatures, output syntax, available shapes, ranking, node placement
and graph-only formats stay the same. No new dependencies or flags.
