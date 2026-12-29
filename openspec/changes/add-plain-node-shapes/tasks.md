# Tasks

## 1. Recognition, measurement and routing

- [x] 1.1 Register `plain` and `none` in the supported shapes and preserve their names in layout. Update the README shape list and explain sizing. Test defaults and explicit overrides through DOT, `-Nshape` and the Go API. Check that `Mrecord` still warns.
- [x] 1.2 Measure `plain` directly from the label and size `none` like `plaintext`. Extend the layout size and table tests with the reference values in the design, including explicit dimensions, two lines, empty labels and an 18 by 11 point cell.
- [x] 1.3 Clip ordinary edges at the unstroked rectangle. Compare the LR start points with and without a fill and with pen widths 1 and 6. Check the rounded fan against its square control and verify finite output for edges entering and leaving zero-size nodes.
- [x] 1.4 Check named table ports in TB, BT, LR and RL. Verify `plain-ext` retains the port and compare the two-cell example with the unported edge to confirm the 20 point offset in TB.

## 2. Drawing and serialization

- [x] 2.1 Share borderless background drawing in SVG and inline SVG. Test text alone, filled polygons, rounded fills, independent cell borders and the empty node viewport. Extend `TestPNGQuality` and run it with the pinned rasterizer and fonts, checking that it executes without skips.
- [x] 2.2 Verify the three names and sizes in plain and attributed DOT formats, and the input attributes in graph-only output. Test the xdot versions and JSON for absent outlines, transparent pens, filled polygons and the 25-point rounded fill in the correct operation order.
- [x] 2.3 Run `make conformance-full` on the existing 610 cases and save the comparison before adding a case. Add one mixed `output-formats` example based on the three-node graph in the design. Record its reference outputs with the pinned image and the project's reference tool. Verify that only the new case and its references were added to the corpus.

## 3. Integration checks

- [x] 3.1 Run `make conformance-full` with the new example and commit the report. Require the new case to pass without warnings, compare the original 610 outcomes with main and check the gopuml proxy against 290 of 296. Investigate regressions without relaxing thresholds.
- [ ] 3.2 Run `make lint test provenance`, `go test -race ./...`, `make determinism`, `make perf BASE=main` and `openspec validate add-plain-node-shapes --no-interactive`. Check the final diff and benchmark results before opening a PR.

## Workflow follow-up

- Sync the three main specs and archive this change after merge.
- Continue roadmap item 8 with the separate shape groups in the design.
