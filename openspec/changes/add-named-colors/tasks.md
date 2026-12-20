# Tasks

## 1. Named colors

- [ ] 1.1 Add the default palette and verify name lookup, prefixes, aliases and rejection of invalid values. Test inherited and overridden DOT attributes and the existing warning and fallback for unknown colors. Update the README.
- [ ] 1.2 Keep original attributes and plain colors, resolve paints for SVG, PNG, xdot and JSON. Test mixed case, numbered shades, transparency and the five names with different SVG values. Compare named red, blue and yellow with their RGB equivalents.
- [ ] 1.3 Render all 679 documented names with the CLI and compare SVG and xdot paints with the pinned reference. Exercise the Go API and confirm the playground build uses the same support.

## 2. Integration

- [ ] 2.1 Run `make conformance-full` on the original corpus, inspect all 16 reclassified cases, check for regressions and update the report. Document any verified existing differences separately.
- [ ] 2.2 Run `make lint test provenance`, `make perf` and strict OpenSpec validation. Check the diff for unrelated changes and generated inputs.

## Workflow follow-up

- After merge, sync the two specs and archive the change.
