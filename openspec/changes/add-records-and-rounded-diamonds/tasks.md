# Tasks

## 1. Named yellow and rounded diamonds

- [x] 1.1 Accept `yellow` in DOT color attributes and map it in xdot and PNG. Test the plain and SVG color name, xdot and JSON drawing color, opaque yellow center pixel and an unsupported color. Update the README color lists.
- [x] 1.2 Implement the rounded diamond outline for SVG and xdot. Compare a 72 by 36 point control and a smaller diamond with the pinned reference, including the filled and unfilled paths. Test that sharp diamonds, rounded boxes and warnings on hexagons and octagons are preserved. Document the supported shapes.

## 2. Record parsing and layout

- [x] 2.1 Parse record text in `internal/label`. Test flat fields, nested groups, empty fields, escaped delimiters, default names, line breaks and ordinary text labels. Check malformed groups and port declarations without treating them as supported records.
- [x] 2.2 Resolve record shapes and labels together. Test warning-free simple records and the documented fallbacks. Update the examples and tests for warnings in the CLI, Go API and playground to use `Mrecord`. Check that each still reports the feature, object and fallback.
- [x] 2.3 Measure and place fields in `internal/layout` with the existing font metrics. Assert the vertical stack, a nested middle column, left-to-right orientation, size minima and routing to the outer box. Cover the record and its limitations in both README lists.

## 3. Record output and reference cases

- [ ] 3.1 Draw outer borders, field text and separators from the same layout in SVG and xdot. Test the inherited rounded frame, isolated field labels, separator extents, fill and drawing operations. Verify the same geometry in PNG and JSON.
- [ ] 3.2 Preserve record syntax in plain output and emit `rects` in laid-out DOT and JSON. Test field order, bounds and the default label. Verify that canonical and graph-only JSON outputs have no added layout attributes.
- [ ] 3.3 Add the exact DOT from `dot-diagram/documentation-styles` to `testdata/conformance/cases/output-formats` with small controls. Record expected outputs only with `gogv-reference`. Check all supported formats and require zero warnings for the original input. Review the reference diff for unrelated changes.

## 4. Integration

- [ ] 4.1 Run `make build lint test provenance`, `make determinism` and `make perf BASE=main`. Verify native, amd64 and WebAssembly output equality and check the performance comparison.
- [ ] 4.2 Run `make conformance` with both harvested corpora. Review and commit the full report, requiring the new cases to pass without additional exceptions or looser comparisons.
- [ ] 4.3 In a temporary gopuml checkout, point the Go module at this change, remove only the `dot-diagram/documentation-styles` exception and run `make conformance REQUIRE=all` with the upstream references. Verify that case passes and no new failures appear. Keep downstream edits out of the gogv commit.
