# Proposal

## Why

On `10e78f1`, gogv warns and draws ellipses for both `shape=plain` and
`shape=none`. In the pinned reference a table in a `plain` node can take
exactly the space of its cells, while `none` keeps the extra space of
`plaintext` without drawing a border.

## What Changes

- Accept the two shape names in DOT and CLI node defaults. Keep their
  names in output and the existing fallback for unknown shapes.
- Size `plain` to the measured text or table, even when the result is
  empty. Keep the usual size minima and label margins for `none`.
- Clip ordinary edges to the borderless rectangle and port edges to
  their cells. A fill paints the rectangle without a visible stroke.
- Check labels, geometry and drawing operations against Graphviz 16.1.0
  without Pango. Include a control using the existing `plaintext` shape.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `dot-language` lists the two additional supported values of `shape`.
- `dot-layout` defines sizing and edge attachment for borderless nodes.
- `output-formats` specifies the reported shape names and the drawing of
  labels and fills.

## Impact

This is the first part of roadmap item 8, `add-common-node-shapes`.
The CLI, library and playground share the implementation. Update tests
and the README. Keep the public API, dependencies, reference version
and comparison thresholds unchanged. The other six shapes and support
for new attributes such as node `margin` and `fixedsize` are separate
changes.
