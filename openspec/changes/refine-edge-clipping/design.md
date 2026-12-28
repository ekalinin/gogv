# Design

## Context

In `internal/layout/route.go`, a straight spline between neighboring
ranks starts as a cubic with repeated centers. The current boundary
search converges to the nominal outline. The router saves both clipped
ends for labels, then shortens the head and the tail. The arrow base
doubles as the last point of the visible curve and `setLayoutAttrs`
in `internal/output/dot.go` writes the painted tip to `pos`.

For `a -> b`, the following measurements are in points, with y growing
upward. They come from `dot -Tjson` in the pinned 16.1.0 image and the
same input on `48a7cf6`. Both place the centers at y = 90 and 18.

| y coordinate | Reference | Baseline |
|---|---:|---:|
| Start of the curve | 71.697 | 72 |
| End with no arrow | 36.104 | 36 |
| Head marker with a normal arrow | 36.104 | 37.514 |
| End of the visible curve | 47.536 | 47.514 |
| Polygon base | 47.62 | 47.51 |
| Polygon tip | 37.62 | 37.51 |

## Goals / Non-Goals

Reproduce the reference's clipping in the shared geometry, including
the difference between the attachment, curve and polygon. Keep the
existing choices of ranks, obstacles, routes and port sides. Leave new
shapes, compass points and the comparison contract for separate changes.

## Decisions

1. Use the measured spline geometry. For an ordinary straight segment
   between ranks, move each repeated endpoint one point from its center
   toward the other rank along the rank axis, staying within its rank
   band. A small point alone on its rank and one beside a taller node
   therefore have different controls. Clip the start, then the end of
   the remaining segment. Bisect from inside to outside the
   stroked outline, keeping the latest inside sample. Stop when both
   coordinates move by at most half a point between samples. Bound the
   iteration count for degenerate curves. This model reproduced the
   printed controls in 70 straight TB and LR examples at 35 rank gaps.
   A constant correction fails even for ellipses without arrows. With
   gaps of 36, 54 and 72 points the observed start offsets from the
   nominal outline were 0.303, 0.386 and 0.03 points.
2. Keep clipping predicates separate from label collision tests. Account
   for the node's stroke only once and use the actual record outline.
   Plaintext nodes have no stroke. A port with all four sides exposed
   or all four blocked uses its cell box for clipping.
   For an exposed cell facing a different rank, start one point outside
   the cell in the exit direction and use the existing port tangent
   length of four ninths of the span. This matched the nine outgoing
   samples at the three gaps with no arrow, one arrow and two arrows.
   The one-point offset also holds for incoming and outgoing edges at
   exposed cells in all four directions with no arrow. Keep the existing
   treatment of an interior cell on a flat edge.
3. Preserve the attachments through orientation and every translation,
   including the shifts for graph and external labels. Share these
   coordinates with `pos` writers. The renderer needs the painted tip and
   base, computed from the attachment, direction, size and stroke. Keep
   these distinct from the sampled curve. Trim in rank order, or left
   to right along a rank, using the arrow reach as the clipping radius.
   Restore the edge direction after both cuts. This order matched the
   four control points of `dir=both` in TB and RL. Reversing the order
   shifted them by about 0.10 points. Keep the last short segment
   and both arrows even when the two triangles overlap.
4. Use the existing determinism conventions for interpolation and
   distance. Verify the same layout through plain, attributed formats,
   SVG and PNG. Applying an adjustment in a single writer would leave
   the remaining formats inconsistent.

## Risks / Trade-offs

- The fitted model describes observed coordinates. Check it independently
  on diagonal, multi-segment, loop, shared-tail and reversed edges before
  generalizing a straight-edge result.
- Sub-point changes can move external labels and affect SSIM. Compare
  the same 610 cases before and after with the existing thresholds and
  pinned gopuml v0.3.0 inputs. Keep the known differences list intact
  unless a case genuinely changes outcome.
- Consumers using `pos` to reconstruct arrow vertices should use the
  drawing operations for painted coordinates. The layout-free formats
  and the public Go signatures stay unchanged.

## Measurement

Use the passing inputs of `48a7cf6` for both geometry runs. Of 573 passes,
exclude 12 CLI cases and eight expected errors. Of the 553 inputs with
drawings, 532 match every node center and 381 contain edges. Match by
graph number and ordered node names. Exclude parallel edges and unequal
point counts from the coordinate comparison, preserving the 354 eligible
inputs and reporting any lost matches. Compare all printed `plain` control
coordinates in inches, multiplying absolute differences by 72 for points.

At baseline none of the 354 inputs match exactly, 215 are within half
a point and 252 within one point on every axis. Across 749 matched edges,
the median maximum absolute coordinate error at the two curve ends is
0.36576 points. Report exact matches, counts at both bounds, endpoint
error and node drift separately from the conformance results.
