# Proposal

## Why

Graphviz documents [`nslimit1`](https://graphviz.org/docs/attrs/nslimit1/)
as a graph attribute. The catalog generator rejects its digit, so gogv
silently ignores the limit while warning about `nslimit`.

## What Changes

- Allow digits after the first character of an attribute name in
  `tools/attrdoc` and regenerate `internal/attrs/documented.go`.
- Check that both limits warn, custom attributes stay silent and
  `-Tcanon` preserves their values.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The existing `dot-language` requirement for unsupported Graphviz
features already covers this warning.

## Impact

The CLI and Go callers receive the missing warning for `nslimit1` on a
graph. Layout still uses its existing iteration limits.
