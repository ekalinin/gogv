# Tasks

## 1. Full conformance check

- [x] 1.1 Add an explicit `make conformance-full` using the existing tagged tests. Keep the expected counts with the gopuml pin. Test both corpora with missing, empty, unreadable and short inputs, missing or wrong sources and a valid pair. Check each diagnostic names the affected corpus.
- [x] 1.2 Require all three harvested reference formats in the full check. Test a missing output file and a missing metadata entry with temporary fixtures. Verify the case and format appear in the error and the existing partial-format tests still pass.
- [x] 1.3 Document full and optional runs in the README and contributor checks. From isolated directories verify that removing each corpus in turn fails the full target, that the ordinary target runs without both and that it still accepts a local harvest.

## 2. CI and reports

- [ ] 2.1 Update the Ubuntu conformance job for PRs and pushes to `main`. Pin the cache action, cover the generation inputs in the key, and run the existing image build and harvest on a miss. Validate the workflow and check both paths reach the full target.
- [ ] 2.2 Guard report upload against a stale checkout copy. Test an early preparation failure and a comparison failure. Only the latter should publish a fresh report listing the failed case.

## 3. Integration

- [ ] 3.1 Run `make lint test provenance` and compare full results with the baseline for the same revision. On the current corpus verify 300 curated, 260 gopuml, 36 cluster and 14 CLI cases, both version markers and a proxy denominator of 296. Verify the optional run has 314 cases with no harvest.
- [ ] 3.2 Verify a cold CI run and a repeat with an exact cache hit on the PR. Inspect each uploaded report for all four corpora, both sources and current results. Confirm no harvested inputs, reference files or unrelated report changes enter the diff.

## Workflow follow-up

- Archive after merge and sync the approved requirements into `upstream-compatibility`.
