# Design

## Context

The graph already resolves inherited attributes. The node, edge and
cluster writers currently interpret different subsets of them. SVG
feeds the PNG renderer and xdot operations feed JSON.

## Goals / Non-Goals

Resolve the common styles once per object, preserve attribute text and
reuse the existing geometry and rasterizer. Keep the current routing
algorithm and unsupported-value diagnostics.

## Decisions

- Use the existing list validation and layout results. Share the pen
  settings across nodes, edges and clusters. Keep line styles in order
  for xdot and select the last one for SVG. A set of flags would lose
  the difference between `dashed,solid` and `solid,dashed`.
- Separate the explicit pen width used by geometry from the drawing
  width. In the pinned image `a -> b [style=bold]` has the default
  control points, while `penwidth=2` shortens the curve. Both draw
  the arrow polygon at the same position. With five-point
  node pens, the centers and sizes stay fixed and the clipping boundary
  moves outward by about two points. Adjust clipping locally.
- Skip invisible drawings in the writers. Removing objects from the
  layout would also remove the space reserved for their labels. Keep
  node numbering, incident edges and cluster contents.
- Use the existing SVG dash rasterization for all outlines. Keep
  arrowhead strokes solid. Filled clusters follow the same color
  fallback order as nodes.

## Risks / Trade-offs

- Style lists with unsupported tokens must fall back as a whole.
  Retain warning tests with unsupported examples.
- Clipping is approximate. Compare paired inputs for the direction
  and magnitude of the endpoint change and rerun the whole corpus.
- Existing long requirements need complete MODIFIED blocks. Compare
  length warnings with the main specs and preserve existing scenarios.
