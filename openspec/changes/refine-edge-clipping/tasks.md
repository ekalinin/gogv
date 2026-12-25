# Tasks

## 1. Node and port clipping

- [x] 1.1 Add failing layout tests for the straight unarrowed edge, three rank gaps, ellipses, boxes and wide node strokes. Match the measured controls in the dot-layout scenarios and check the failures on the baseline.
- [x] 1.2 Clip the routed curve at the stroked outline with the measured tolerance. Pass the new tests and check diagonal, flat, multi-segment, parallel, loop and shared-tail edges for lost segments or changed routes.
- [x] 1.3 Adjust the exit and entry of exposed cell ports and test the controls and cell offsets in TB, BT, LR and RL. Run the blocked and flat port cases and verify that node alignment stays unchanged.

## 2. Arrows and output

- [x] 2.1 Separate both attachments from the trimmed cubic and the arrow polygons. Test normal, empty, suppressed, tail and double arrows, short gaps, size, bold and explicit pen width against the reference. Verify both curves and the box of `documentation-styles`.
- [x] 2.2 Keep the attachments in drawing coordinates through orientation and translation. Test `pos` in dot, gv, xdot, json and json0, including the marker order and the shifts for graph and external labels. Compare the painted tips in xdot and JSON with the pinned output.
- [x] 2.3 Exercise the CLI and Go API on the same inputs. Check plain controls and SVG arrows against the reference, PNG against SVG, and unchanged graph-only output. Verify that labels stay attached after translation and reversal.

## 3. Integration

- [ ] 3.1 Repeat the geometry comparison in design.md against `48a7cf6`. Report the same 354 inputs, lost matches, exact and bounded errors and the median endpoint error. Check node centers on all 553 drawings and investigate regressions.
- [ ] 3.2 Run `make conformance-full` on all 610 cases. Review changes from 573 passes, 16 known differences and 21 unsupported cases, including the gopuml proxy and visual scores. Keep the thresholds fixed and include the report if it changes.
- [ ] 3.3 Run `make lint test provenance`, `make determinism`, `make perf` against main and `openspec validate refine-edge-clipping --no-interactive`. Verify the checks and inspect the final diff for unrelated changes.

## Workflow follow-up

- Sync dot-layout and output-formats and archive the change after merge.
