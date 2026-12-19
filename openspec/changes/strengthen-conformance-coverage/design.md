# Design

## Context

The original CI design kept Docker out of the Ubuntu conformance job.
The [report for #66](https://github.com/ekalinin/gogv/actions/runs/50497169588)
therefore has 314 cases. The full run on the same tree has 610. Both
local `SOURCE` files say `gopuml v0.3.0`. The original corpus has 260 DOT
files and the cluster variant has 36, each with three reference formats.

`TestConformance` currently skips optional corpora on any load error or
zero cases. It ignores errors reading `SOURCE`. The harvester deliberately
keeps DOT from failing renders, so a successful harvest command alone
cannot establish completeness. `ReadReference` reads the formats named
in metadata, which can silently omit a comparison.

## Goals / Non-Goals

- Exercise the same four corpora on a clean runner and on a cache hit.
  Keep one report and the existing comparison and proxy rules.
- Preserve the local workflow, including `make harvest GOPUML=<dir>`.
- Leave the gopuml version, curated references, known differences and
  release process alone. Keep harvested material out of Git.

## Decisions

### 1. Select the full check explicitly

Add `make conformance-full` beside `make conformance`. Both run the same
tagged Go tests with result caching disabled. The full target passes
the Makefile's `GOPUML_VERSION` to the test binary as the required source.
Leave the default target independent of CI environment variables. This
also lets a developer reproduce the full check on an existing harvest
without replacing a local checkout's data.

Validate the harvested inputs before starting the full comparison.
Use the existing corpus definitions and case loader. Require a readable
`SOURCE` matching the pin and check each corpus's count separately.
Keep the expected counts together with the release pin and review them
on each bump. A single total of 610 would reject new curated cases and
could hide missing gopuml inputs. Include the expected and observed
values in diagnostics.

Check all three recorded formats for each harvested case, including
their metadata entries. Reuse the reference reader and name the case
and affected format on failure. Keep this check specific to harvested
inputs. Other tests deliberately exercise subsets of the formats.
The existing local scenario for an absent harvest still applies to
`make conformance`. Missing prerequisites prevent the full run from
starting.

### 2. Cache the two inputs and their references together

Use the existing Ubuntu conformance job and its read-only permissions.
Pin the cache action by full commit SHA as for the other actions.
Use one exact key covering the release pin, runner OS and architecture,
reference Dockerfile, harvest and cluster tools, reference writer and
the Makefile recipes. Include the Go module definition. Avoid fallback
keys for other versions. Cache only these directories, including both
`SOURCE` files.

- `.cache/gopuml-dot`
- `.cache/gopuml-cluster-dot`
- `.cache/reference/gopuml-dot`
- `.cache/reference/gopuml-cluster-dot`

On a miss, run `make reference-image` then `make harvest` on the runner
before the full check. The existing tools fetch the release through the
Go module proxy and its Vega inputs through the pinned release's script.
This populates missing cached references. Never run `make reference` or
rewrite the committed curated references in CI. On a hit, run the same
input checks. In both paths run the current implementation and compare
it afresh. A cache of reports or binaries would bypass this work.

### 3. Publish only this run's report

The existing upload step runs even on failure. A fresh checkout already
contains a full report. Move that file aside in the disposable workspace
immediately before comparison and guard the upload on successful
preparation and a newly written file. Keep failure-time uploads for a
completed comparison with failing cases. Check the report's corpus
counts, sources and proxy denominator on the same revision.

## Risks / Trade-offs

- Cold runs depend on Docker, network access and the reference build.
  Fail visibly on preparation errors. Reuse the small generated inputs
  between runs to avoid rebuilding on every PR.
- A corrupt cache entry can persist. Name the bad input and invalidate
  that key before retrying. Counts and source markers catch omissions
  and wrong versions, but cannot detect every same-size substitution.
- A pin change can alter both counts. Update them after a fresh harvest
  and review the report separately from this change.
