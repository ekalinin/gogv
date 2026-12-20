# Design

## Context

`attrs.IsSupported` currently recognizes six-digit RGB and `yellow`.
The plain writer uses the layout's color strings. The SVG and xdot
writers format them separately, JSON reuses drawing operations, and
the PNG renderer reads SVG.

## Goals / Non-Goals

Keep attribute spelling and inheritance intact. Use one deterministic
palette with no runtime lookup outside the binary. Leave the HTML label
parser and the color scheme attribute alone.

## Decisions

### Use the documented palette and check it against the pinned image

Use the names in the [X11 table](https://graphviz.org/doc/info/colors.html#x11).
To reproduce the check, draw a graph with one empty filled box per name
in table order, using the name for both outline and fill. Compare the
SVG polygons and xdot pen and fill operations from `gogv-reference`.
All 679 names were accepted. Three entries have zero alpha in xdot.

Keep the values in a private table in `internal/attrs` with their
provenance. Generating colors from a platform palette would give
different values and lose aliases. Check the supported prefixes
before lookup and preserve the original attribute for round trips.

### Resolve colors at the output boundary

Keep drawing operations in X11 colors. A bare name shared with the SVG
palette keeps its spelling in SVG. For `gray`, `grey`, `green`, `maroon`
and `purple`, SVG assigns a different RGB value. Use the SVG value in PNG
to preserve the PNG contract. Use RGB hex for opaque X11-only names and
explicit X11 references. A transparent paint must leave the background
visible, including text. Converting names globally would lose both
the original attributes and the distinction between the two palettes.

## Risks / Trade-offs

- The absence of a warning exposes comparisons that were previously
  skipped. Inspect all 16 cases against the same references. Record a
  known difference only for an independently verified existing issue.
- The current palette follows the pinned reference. Recheck the two
  drawings when updating the reference or the documented tables.
