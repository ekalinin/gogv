# Tasks

## 1. Shape names and layout

- [x] 1.1 Register `note`, `folder` and `component` as supported shapes and list them in the README. Test the Go API, DOT defaults, `-Nshape` and explicit overrides. Require no warnings for these names and retain warnings for `Mrecord` and `peripheries=2`.
- [x] 1.2 Use box sizing and label placement. Compare all three with `box` for the default label, the empty and wide labels with zero minima, explicit dimensions and the table in the layout spec. Check the mixed graph bounds and all four rank directions.
- [x] 1.3 Use rectangular clipping. Check the BT and RL fans in the spec against the reference coordinates and box controls. Include a wide pen, an incoming edge and an ordinary arrowhead.
- [x] 1.4 Derive the outlines and open lines in layout. Check point order and offsets for each row of the size table in the design. Verify that `rounded` leaves the corners intact.

## 2. Drawing and output

- [x] 2.1 Draw the polygons and open lines in SVG and inline SVG. Test the viewport, coordinates, stroke, fill, label count and invisible nodes. Check that record separators and `box3d` lines are unchanged.
- [x] 2.2 Render the same geometry in all three xdot versions and check JSON drawing operations. Test polygon fill, pen and dash repetition, the single width setting and the point counts for the open lines.
- [x] 2.3 Check the names and overrides in `canon`, `dot_json` and `xdot_json`. Verify names and dimensions in `plain`, `plain-ext`, attributed DOT and layout JSON for the mixed graph.
- [x] 2.4 Check PNG pixels at the fold and both kinds of tabs with empty labels and contrasting colors. Exercise the three shapes in `TestPNGQuality` with the pinned resvg and fonts. Verify that the checks run without skips and meet the existing threshold.
- [x] 2.5 Run `make conformance-full` on the original 612 cases and compare with main. Add the mixed `output-formats` case from the design. Record only its reference files with `tools/refgen` and `gogv-reference` in a separate directory. Check that existing inputs and reference files are unchanged.

## 3. Integration checks

- [x] 3.1 Regenerate and commit the report with `make conformance-full`. Verify the new case passes in all 15 formats, the 612 existing outcomes are unchanged and the gopuml proxy stays at or above 290 of 296. Investigate regressions without relaxing thresholds.
- [x] 3.2 Run `make lint test provenance`, `go test -race ./...`, `make determinism`, `make perf BASE=main` and `openspec validate add-note-folder-component-shapes --no-interactive`. Check the diff and benchmark results before publication.

## Workflow follow-up

- Sync the three specifications and archive the change after merge.
- Continue roadmap item 8 with `cylinder` and then `Mrecord`.
