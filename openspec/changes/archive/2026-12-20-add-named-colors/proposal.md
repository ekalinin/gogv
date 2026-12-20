# Proposal

## Why

On `4f934b6`, a red node or blue edge warns and draws in black. In 16
curated cases the only unsupported values are `red` and `blue`, so the
suite skips their drawing comparisons.

## What Changes

- Accept case-insensitive names from the [default X11 palette](https://graphviz.org/doc/info/colors.html#x11)
  in supported DOT color attributes. Keep six-digit RGB and the warning
  and fallback for unknown values.
- Preserve the input spelling in graph attributes and plain output.
  Use the reference's SVG paints and xdot colors. Draw PNG from SVG,
  including the names whose SVG and X11 values differ.
- Compare the same 610 cases and classify newly exposed differences.
  Leave HTML table colors, other color schemes, gradients and new
  attributes such as `bgcolor` for separate changes.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `dot-language` accepts the default palette in supported color attributes.
- `output-formats` specifies how named colors appear in each output family.

## Impact

The CLI, Go API and playground use the same attribute checks and renderers.
Update the README, tests and conformance report. No public API changes,
new dependencies or runtime downloads.
