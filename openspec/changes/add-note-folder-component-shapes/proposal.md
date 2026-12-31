# Proposal

## Why

gogv warns and draws an ellipse for `note`, `folder` and `component`.
The reference sizes all three like boxes and gives each a distinct outline.
A shape can disappear even when node dimensions and edge coordinates agree.

## What Changes

- Accept all three names on individual nodes and through DOT and CLI defaults.
- Use box dimensions and edge attachment for the three shapes. Keep the
  folded corner, folder tab and component tabs in the drawing.
- Render the outlines and interior strokes in SVG, xdot, JSON with drawing
  operations and PNG. Preserve shape names in text output.
- Add one mixed graph to the conformance corpus and check each drawing at
  normal and reduced sizes. Leave `cylinder` and `Mrecord` for separate changes.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `dot-language` accepts the three shape values without a warning.
- `dot-layout` defines sizing, bounds and edge clipping for the three nodes.
- `output-formats` defines their contours and interior strokes.

## Impact

This affects attribute checks, node geometry, SVG and xdot output, their
consumers, the README and conformance data. The Go API, CLI options and
dependencies stay the same.
