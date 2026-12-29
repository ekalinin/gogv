# Proposal

## Why

On `3fb0cb2`, `dot -Gnodesep=1 -Tcanon` exits with status 1 even though
the layout already supports `nodesep`. A caller should be able to change
the direction, node shape or edge color of generated DOT without editing
each input file.

## What Changes

- Accept joined `-Gname=value`, `-Nname=value` and `-Ename=value` options
  for graph attributes, node defaults and edge defaults. Follow the
  pinned command for repeated options, bare names and empty values.
- Give each option precedence over the corresponding root default.
  Preserve explicit node and edge attributes and local subgraph defaults.
- Apply the options to every graph of every input to the command. Keep
  diagnostics and output consistent across all formats.
- Update the command line documentation, tests and conformance report.
  Keep `-A`, `-O`, other engines and multiple output jobs out of scope.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `cli` accepts the three attribute options and defines how they interact
  with DOT statements and the remaining unsupported flags.

## Impact

The CLI needs a way to pass defaults to graph construction through the
shared rendering path. The public Go API, the playground, the DOT grammar
and the supported attribute set stay unchanged. No new dependencies,
reference version changes or comparison thresholds are needed.
