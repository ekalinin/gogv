# Tasks

## 1. Recognition and geometry

- [x] 1.1 Register `doublecircle` in the supported and canonical shape lists and document it in the README. Test the DOT default, the Go API and `-Nshape=doublecircle` with an explicit `circle` override. Require empty warnings for both shapes and retain warnings for `Mrecord` and `peripheries=2`.
- [x] 1.2 Reuse the full circle sizing calculation and expand the diameter by eight points for the second ring. Test the paired sizes in the design, including an empty label, a table, wide and multiline labels, explicit dimensions and zero minima. Check graph bounds on the mixed example.
- [x] 1.3 Clip ordinary edges at the outer circle. Check both endpoints of the LR example with pen widths 1 and 6. Compare the diagonal fan with the reference and its bold control. Exercise the reversed direction and a normal arrowhead as well.

## 2. Drawing and output

- [x] 2.1 Render both ellipses in SVG and inline SVG. Test their common center, radii, drawing order, stroke and single label. Check unfilled nodes, explicit and fallback fills, dashed and bold strokes and an invisible node.
- [x] 2.2 Emit the inner and outer ellipse operations in xdot. Check the three versions and JSON with drawing operations for the unfilled, filled and dashed sequences. Verify that the width is set only once and the outer pen and dash style are repeated.
- [x] 2.3 Check the original width and shape in `canon`, `dot_json` and `xdot_json` and the outer dimensions in `plain`, `plain-ext`, attributed DOT and layout JSON on the one-inch example. Compare the mixed graph with the pinned reference without any unsupported-shape warning.
- [x] 2.4 Test the center, gap and outlines in an empty-label PNG with contrasting colors. Add a double circle to `TestPNGQuality` and run it with the pinned resvg and fonts. Require it to execute without skips and meet the existing threshold.
- [x] 2.5 Run `make conformance-full` on the original 611 cases and save the report for comparison. Add the mixed `output-formats` case from the design and record all its reference formats with `tools/refgen` and `gogv-reference`. Verify that the existing corpus files are unchanged.

## 3. Integration checks

- [x] 3.1 Run `make conformance-full` with the new case and commit the report. Check that the new case passes in all 15 formats, the original outcomes agree with main and the gopuml proxy stays at or above 290 of 296. Investigate any regression without relaxing thresholds.
- [ ] 3.2 Run `make lint test provenance`, `go test -race ./...`, `make determinism`, `make perf BASE=main` and `openspec validate add-doublecircle-node-shape --no-interactive`. Review the diff and compare benchmark timings before publication.

## Workflow follow-up

- Sync the three specs and archive the change after merge.
- Continue roadmap item 8 with `note`, `folder` and `component`.
