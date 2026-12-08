# Proposal

## Why

Issue #33: gopuml renders `@startdot` blocks with `gogv.Render`, and PlantUML passes these blocks to `dot -T<format>`. For PNG it needs `dot -Tpng`. gogv returns a `FormatError` for `png`, so gopuml draws upstream's "GraphViz has crashed" image instead. A `png` format in gogv would let gopuml draw `@startdot` PNGs without an installed Graphviz.

Neither reference can show what such a PNG looks like:

- the reference image of gogv builds Graphviz 16.1.0 without Pango, Cairo or GD, so it has no PNG renderer;
- the reference image of gopuml takes Graphviz 14.0.1 from upstream's image, where GD is not usable either: its `dot -Tpng` gives "GraphViz has crashed" in some runs and `Format: "png" not recognized` in others.

A Graphviz with Cairo would not help: its text layout is Pango's, which measures text differently from the reference without Pango, so its PNG would show another layout. The PNG of gogv is therefore the drawing that gogv writes as `svg`, rasterized, and it is judged as `svg` is: against the reference's SVG, rasterized by the pinned `resvg` with the Liberation fonts.

## What Changes

- A new output format, `png`: the drawing of the `svg` output rasterized at 96 dpi, the default `dpi` of the Graphviz documentation, in true color with antialiasing, as `-Tpng` (`png:cairo`) writes it. The image is as large as the SVG at 96 dpi, rounded up to whole pixels.
- Text is drawn with the glyph outlines of the Liberation 2.1.5 fonts, the fonts that the conformance run gives `resvg`: Basic Latin, Latin-1, Latin Extended-A, Greek and Cyrillic, for the 12 faces of the Times, Helvetica and Courier families. A generator writes the outlines as compressed tables from the pinned fonts, as `tools/fontmetrics` writes the advance widths. The module then holds glyph outlines, but no font file.
- The rasterizer is a port of part of gopuml's raster driver (`internal/klimt/g2d`): coverage, strokes with dashes and joins, and the glyph outlines of TrueType fonts, without its emulation of Java2D. Like the rest of gogv, it uses no fused multiply-add, so the PNG is byte-identical on every platform.
- `png` becomes the 15th format of `gogv.Formats()`, `gogv.Render` and `dot -Tpng`.
- The conformance run compares `png` with the reference's `svg`, the only reference there is, as the layered similarity contract compares `svg`.

Out of scope:

- the `dpi` and `resolution` attributes: they keep their "not supported yet" warning, and the PNG is always at 96 dpi. The documentation says that `dpi` also changes the SVG, so supporting it is its own change;
- the other bitmap formats (`jpg`, `gif`, `bmp`, ...) and the renderer suffixes (`-Tpng:cairo`, `-Tpng:gd`);
- PNG in the WebAssembly playground;
- the change in gopuml that uses the format, whose spec now asks for the "GraphViz has crashed" image.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `output-formats`: new requirements for the PNG image, its drawing, its text and its characters; PNG scenarios for several graphs and for determinism.
- `library-api`: the list of formats holds 15 formats, `png` included.
- `cli`: `-Tpng` selects the new format.
- `upstream-compatibility`: a new requirement compares `png` with the reference's `svg`.

## Impact

- Code:
  - a raster package under `internal`, ported from gopuml, with its fused multiply-add test;
  - the glyph outline tables and their generator under `tools`;
  - the `png` writer in `internal/output`, and the format in `gogv.go`;
  - the `png` comparison in `internal/conformance`.
- Size: the outlines add about 450 KB, compressed, to every program that imports gogv, the WebAssembly module included.
- Licensing: the outlines are derived from the Liberation fonts, under the SIL Open Font License 1.1: `NOTICE` and the README stop saying that no font data is part of the module, and the license text ships with the tables.
- Documentation: the README (formats, fonts, "Not supported yet"), the landing page's list of formats.
- Tests: the scenarios of the delta specs; a raster quality test against `resvg` on gogv's own SVG; `make determinism`, which covers every format of `gogv.Formats()`, covers `png`.
- Conformance: a `png` row in the report. The references do not change.
- gopuml: once released, gopuml can render the PNG of `@startdot` with gogv; its spec "PNG of dot diagrams" changes there.
