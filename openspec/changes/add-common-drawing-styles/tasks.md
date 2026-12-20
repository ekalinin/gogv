# Tasks

## 1. Styles and geometry

- [x] 1.1 Accept the new style lists, fills and widths and update the README. Test supported combinations, inherited attributes and fallback for a list with an unsupported value.
- [x] 1.2 Resolve strokes and cluster fills in layout. Verify explicit widths override bold, invisible objects keep their geometry and node and edge widths affect clipping separately from bold.

## 2. Output

- [ ] 2.1 Apply visibility, width, pattern and fill in SVG and PNG. Test inherited styles, hidden labels and visible contents, the default cluster fill, dashed outlines and solid arrowheads. Compare representative PNG drawings with SVG.
- [ ] 2.2 Match xdot and JSON style operations, including order, filled clusters and invisible objects. Test the same inputs in plain and canon and check the CLI and Go API against the reference.

## 3. Verification

- [ ] 3.1 Run the full 610-case comparison on the same inputs. Check both previously unsupported cases, review changes and commit the report without unrelated changes.
- [ ] 3.2 Run `make lint test provenance`, `make perf` and OpenSpec validation. Check for new warnings and verify the final diff.

## Workflow follow-up

- Sync the three specs and archive the change after merge.
