# Proposal

## Why

A graph that marks an accepting state with `shape=doublecircle` loses
its outer ring in gogv. On `665c419` the CLI warns and draws an ellipse,
which also changes spacing and the points where edges meet the state.

## What Changes

- Recognize `doublecircle` in node attributes and defaults, including
  `-Nshape`. Preserve the shape name in output.
- Size the inner circle like `circle` and place a second circle four
  points farther out. Use the outer diameter for layout and clipping.
- Draw the inner circle first and fill only that circle when requested.
  Use the node's stroke on both outlines and draw the label once.
- Keep the existing warning for the separate `peripheries` attribute.
  Other shapes remain separate changes.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `dot-language` adds the supported shape value.
- `dot-layout` defines the two diameters and the boundary for edges.
- `output-formats` defines the drawing order, styles and reported size.

## Impact

This continues roadmap item 8 after `plain` and `none`. Update the
supported values, layout, SVG and xdot writers, README and tests.
Check JSON and PNG through their existing render paths. Record one
mixed conformance case with the pinned reference image. Keep the
public API, dependencies, comparison thresholds and other reference
files unchanged.
