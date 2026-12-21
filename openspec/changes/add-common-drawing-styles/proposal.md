# Proposal

## Why

At `f0e42ec`, a node with `style="filled,dashed"` loses its fill and a
cluster with `style=filled` stays empty. The two curated cases are marked
unsupported. The same limits affect diagrams from the CLI and Go API.

## What Changes

- Accept common line styles, bold strokes and invisible objects on
  nodes, clusters and edges. Support node and cluster pen widths and
  filled clusters, including inherited values.
- Preserve the layout of invisible objects and distinguish the width
  used for drawing from explicit widths used for edge attachment.
- Match the reference in SVG, PNG, xdot and JSON. Retain attributes,
  plain geometry and warnings for unsupported style lists.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `dot-language` extends supported attributes and updates warning examples.
- `dot-layout` specifies the space and edge endpoints of styled objects.
- `output-formats` covers line patterns, cluster fills and visibility.

## Impact

The CLI, Go API and playground share the implementation. Update the
README, tests and report. Keep the existing inputs, reference, comparison
rules and public API. Gradients, new shapes and general routing changes
are separate work.
