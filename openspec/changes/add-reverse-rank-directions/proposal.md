# Proposal

## Why

At `c3f7124`, gogv warns about `rankdir=BT` and `rankdir=RL` and uses
top-to-bottom geometry for both. None of the 596 DOT files in the full
comparison exercises either value, so a green run misses both fallbacks.

## What Changes

- Accept all four rank directions. Keep the source and target of each
  edge and the order within a rank when reversing the flow.
- Orient record fields, table ports, arrows, cluster boxes and labels
  as in the pinned Graphviz 16.1.0 reference. Keep text upright.
- Account for label placement in the drawing direction. In particular,
  the reference puts a cluster title at the bottom in BT and swaps
  left and right cluster justification in RL. Graph titles stay below
  the drawing.
- Correct the first choice for external labels in LR as part of the
  same direction rule. For a single node with an `xlabel`, the reference
  puts it at the lower left in LR. Current gogv puts it at the upper left.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `dot-language` accepts BT and RL and keeps the warning and TB fallback
  for unknown values.
- `dot-layout` specifies rank order, orientation of fields and ports,
  edge routing and label placement in all four directions.

## Impact

The CLI, Go API and playground share the layout. Update the README and
add tests that compare the same graphs in all four directions. Keep the
current corpus and comparison thresholds for the regression check.
The public API, formats, dependencies and general edge clipping algorithm
stay unchanged.
