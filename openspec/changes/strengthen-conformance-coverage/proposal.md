# Proposal

## Why

The [CI report for #66](https://github.com/ekalinin/gogv/actions/runs/50497169588)
covers 300 curated inputs and 14 CLI cases, while the
[full report](https://github.com/ekalinin/gogv/blob/7cdfbb9/conformance-report.md)
also covers 260 gopuml inputs and 36 cluster variants. A regression in any
of those 296 inputs can pass the current PR check.

## What Changes

- Run the full conformance suite on pull requests and pushes to `main`.
  Reuse the pinned harvest or collect it on a clean runner.
- Require both corpora from gopuml `v0.3.0` and their recorded references
  in the full check. Fail with a diagnostic if either corpus is missing,
  incomplete or from a different source.
- Upload only a report produced by the current run. Keep the counts,
  source and proxy results visible in the existing report.
- Keep `make conformance` usable without a harvest and with an explicitly
  selected local checkout. Keep the current similarity thresholds and
  treatment of known differences.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `upstream-compatibility` gains a full conformance check for CI and an
  explicit distinction between its prerequisites and optional local data.

## Impact

The change affects the Ubuntu conformance job, Makefile, conformance tests
and instructions for contributors. A cold run needs Docker and network
access for the existing reference image and harvest. The harvested files
stay out of Git. The gopuml pin, renderer, public Go API and CLI stay the same.
