# Proposal

## Why

In [issue #50](https://github.com/ekalinin/gogv/issues/50), gopuml's
`dot-diagram/documentation-styles` example draws a grey, sharp diamond
and an ellipse containing `{ a | b | c }`. The reference draws a yellow
diamond with rounded corners and a rounded record with three stacked fields.

## What Changes

- Accept `yellow` wherever a DOT color attribute accepts a six-digit hex color.
- Draw rounded diamonds with or without a fill. Preserve the layout of
  ordinary diamonds.
- Lay out plain-text `record` labels as fields, including alternating groups,
  escapes and the change of direction under `rankdir=LR`. Honor inherited
  `style=rounded` on the record outline.
- Keep warnings for unsupported forms, including `Mrecord` and record ports.
  Use `Mrecord` in the existing warning examples.
- Check the original DOT and smaller controls against the pinned reference.
  Verify the original example in gopuml with its exception removed locally.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `dot-language` accepts the three newly supported features and defines the
  record label syntax and the remaining fallbacks.
- `dot-layout` sizes record fields and rounds diamond corners.
- `output-formats` draws these shapes and reports their colors, labels and
  field rectangles in the applicable formats.
- `cli`, `library-api` and `landing-page` update the warning scenarios now
  that a simple record renders without a warning.

## Impact

The change affects attribute checks, text labels, node layout, rendering
and the conformance fixtures. Programs that used the warnings for these
inputs will see the new drawing and fewer warnings. The Go API, command
line flags, dependencies and comparison thresholds stay the same.
