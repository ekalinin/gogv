# Design

## Context

`internal/layout` ranks and routes in a top-to-bottom coordinate system
with y increasing upward. The current LR flag controls several different
choices. It swaps dimensions, selects record orientation, mirrors the
order inside a component and turns coordinates into the final drawing.
Table ports travel in the opposite direction, from a cell in the final
node to a box the router can use.

The pinned image gave the following centers in points for `a -> b`
with no other attributes, read from `dot -Tjson`.

| rankdir | a | b |
|---|---|---|
| TB | (27, 90) | (27, 18) |
| BT | (27, 18) | (27, 90) |
| LR | (27, 18) | (117, 18) |
| RL | (117, 18) | (27, 18) |

## Goals / Non-Goals

Keep the existing ranking, crossing reduction and routing passes. Handle
orientation in layout so the same coordinates feed every output format.
The change leaves compass points, record ports, additional routing modes
and general improvements to clipping for separate changes.

## Decisions

1. Distinguish the rank axis from the direction along it in the layout
   parameters. Share sizing, rank ordering and record field order within
   each axis pair. Reversing the edges would change source and sink
   constraints, port ownership and the meaning of head and tail.
2. Extend the final point mapping in `layout.go` and the corresponding
   offset mappings in `route.go` and `port.go`. For a point relative to
   the layout minimum, let H be the height before the axis swap.

   | Direction | Final point | Final offset | Cell offset back to layout |
   |---|---|---|---|
   | TB | (x, y) | (x, y) | (dx, dy) |
   | BT | (x, H - y) | (x, -y) | (dx, -dy) |
   | LR | (H - y, x) | (-y, x) | (dy, -dx) |
   | RL | (y, x) | (y, x) | (dy, dx) |

   Transform spline points, arrow bases and tips, label centers, edge
   anchors and both cluster corners. Normalize the corners afterwards.
   Only horizontal flow swaps extents. A reflection in the SVG writer
   would also reflect text and leave plain and JSON geometry unchanged.
   Map the neighboring cells along with each port. When a neighbor
   blocks the direct exit toward the other rank, use an exposed side
   along the rank if available. The reference chooses the nearer side,
   breaking ties to the right in vertical flow and down in horizontal flow.
3. Keep cluster margins and title space in the existing layout axes.
   Place cluster titles on the corresponding final side and apply the
   cluster's justification in that orientation. Keep the root label
   in `placeGraphLabel` after the drawing has its final bounds. In the
   reference, `labeljust=l` on a graph with a labeled cluster in RL
   places the graph label on the left and the cluster label on the right.
4. Use direction to choose the initial node corner and the order of
   candidate offsets in `placeExternalLabels`. Keep the overlap checks
   and the expansion of the final bounds. An unconditional upper-left
   preference already puts an isolated LR node's `xlabel` on the wrong
   side. Place the end labels before the edge's `xlabel` so that they
   keep their positions when the three labels compete for space.
   For a flat edge, the reference uses half the label's height plus
   three points for the first offset even in horizontal flow.
5. Use the existing scenario tests and the same four inputs per example.
   Keep the full conformance corpus fixed so changes to already covered
   layouts remain visible. Its current inputs alone do not test reversal.

## Risks / Trade-offs

- A centered port can hide a sign error. Use the unequal cell sizes
  from the port tests, check both incoming and outgoing attachments,
  and include a cell offset along the direction of travel.
- Symmetric labels can hide incorrect reflection. Check both left and
  right justification on nested clusters, an external label and a
  distinct open tail and filled head.
- Correcting the LR external label preference can move existing labels.
  Compare with the pinned output and review any differences on the old
  inputs. Retain the existing tolerances and warning behavior.
