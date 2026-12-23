# Tasks

## 1. Direction and geometry

- [x] 1.1 Add BT and RL to the supported rank directions and distinguish horizontal flow from reverse flow in layout. Update the README and test the four directions, the default and an unknown value in the attribute checker, CLI and Go API, including warnings and canon.
- [x] 1.2 Apply the direction to node centers, rank order, curves, arrowheads and bounds. Check a single edge, a fork with source and sink, a flat edge spanning a node and distinct arrowheads at both ends in all four directions against the pinned image.
- [x] 1.3 Use the rank axis for record sizing and the inverse direction for table ports. Check nested record rectangles, field order and separators, then test incoming and outgoing edges at unequal cells, including a port offset along the direction of travel. Compare plain-ext endpoints and the cell boxes in SVG.

## 2. Labels and clusters

- [x] 2.1 Place cluster boxes and titles in the final orientation. Verify nested containment, the lower title in BT and both justifications in RL with a separate root title. Compare label positions and bounding boxes in JSON with the reference.
- [x] 2.2 Check ordinary, flat and loop labels under reversal. Verify their side of the curve, text orientation and drawing bounds in layout tests and SVG for all four directions.
- [x] 2.3 Orient external label anchors and candidate positions. Test isolated node and edge xlabels, head and tail labels and overlap avoidance. Compare the LR correction with the reference and verify that the default TB cases still pass.

## 3. Integration

- [ ] 3.1 Render matching inputs through the CLI and Go API. Compare plain, SVG and JSON coordinates with the pinned image, then check PNG against SVG and verify that mixed directions in one input stay independent.
- [ ] 3.2 Run `make conformance-full` on the same 610 cases and review the report against main, including the gopuml proxy. Check for regressions against the baseline of 573 passes, 16 known differences and 21 unsupported cases.
- [ ] 3.3 Run `make lint test provenance`, `make perf` and `openspec validate add-reverse-rank-directions --no-interactive`. Verify that the checks pass and that no new specification warnings or unrelated files enter the diff.

## Workflow follow-up

- Sync dot-language and dot-layout and archive the change after merge.
