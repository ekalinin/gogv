# Proposal

## Why

In gopuml's `vega/scxml/state3` (issue #28), gogv draws six levels where dot draws four. The rank constraints currently describe the extreme ranks of all descendants, although the reference ranks each child cluster as one item in its parent.

## What Changes

- Apply source and sink constraints at the level that owns them, accounting for the endpoint inside a child block.
- Keep a label on a flat edge spanning clusters on the preceding rank when the reference reserves space there.
- Check both the original graph and its variant with empty cluster labels.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `dot-layout` clarifies how rank constraints interact with a nested cluster.

## Impact

The changes affect coordinates and edge routes in the layout shared by all renderers. The public API, DOT syntax, dependencies and comparison thresholds stay the same.
