# Tasks

## 1. Glyph outlines

- [x] 1.1 Extend `tools/fontmetrics` to write the outline tables of design D4 into `internal/glyphs`, deflated into one embedded file, with a `go:generate` directive there. Verify:
  - the tables hold the 12 faces, the code points of the five blocks that each face maps, their advances, their outlines with composite glyphs flattened, the kerning pairs of the `kern` table and the advance of the missing glyph;
  - a second run gives the same decoded tables;
  - the file is under 500 KB.
- [x] 1.2 Add `internal/glyphs`: the decoder, run once on first use, and the choice of a face from the SVG font attributes (design D4). Verify with tests:
  - every face decodes, and `A`, `é`, `Б` and `Ω` have outlines, `é` without composite references;
  - the pair `A`, `V` of Liberation Serif has a negative kerning;
  - `中` has no outline and takes the missing glyph's advance;
  - `Helvetica,sans-Serif` with `font-weight="bold"` gives Liberation Serif Bold, `Arial` gives Liberation Serif, `Courier,monospace` with `font-style="oblique"` gives Liberation Mono Italic.
- [x] 1.3 Ship the license of the outlines (design D7): the OFL 1.1 text from the fetched fonts next to the tables, `NOTICE` saying that outlines of a subset of the Liberation 2.1.5 fonts are included, the README's paragraph on fonts and the package doc of `internal/textmetrics` no longer saying that no font data is part of the module. Verify that `make provenance` passes and that the texts name the subset and the license.
- [x] 1.4 Extend the CI check of the generated font tables to `internal/glyphs`, comparing the decoded tables rather than the bytes of the deflated file. Verify by running the check locally on the generated tables, and once more after changing one byte of an outline, which it reports.

## 2. Rasterizer

- [x] 2.1 Port from gopuml's `internal/klimt/g2d` into `internal/raster` the paths of lines and cubic curves, their flattening, the sampled coverage with the nonzero rule, the exact coverage of glyphs and the 8-bit SrcOver compositing on an `image.NRGBA`, without the emulation of Java2D (design D3), each file with its gopuml provenance line. Verify with tests: a filled square has full coverage inside and none outside, a half-covered pixel on its edge is near half, and two overlapping subpaths of the same direction fill as one under the nonzero rule.
- [x] 2.2 Port the stroker with the defaults of SVG: butt caps, miter joins with a limit of 4, and dashes that run on across the segments of a subpath. Verify with tests: a horizontal stroke of width 3 covers 3 pixels across, `1,5` dashes leave 5 empty pixels for 1 drawn, and a join sharper than the limit is beveled.
- [x] 2.3 Draw text from glyph outlines: placed from the baseline, kerned, shifted for `text-anchor` `middle` and `end`, at the font size times 4/3 pixels per point. Verify with tests: the drawn width of `AV` is less than the sum of the advances of `A` and `V`, and a `middle` text is centered on its `x`.
- [x] 2.4 Add `fma_test.go` to `internal/raster` and `internal/glyphs`. Verify that they pass, and that they fail when a fused multiply-add is introduced on purpose.

## 3. PNG output

- [x] 3.1 Add the interpreter of the SVG that gogv writes (design D1): the elements, attributes, colors and the transform of the graph's group, read with `encoding/xml`. Verify with a test that renders every curated case as `svg` and finds no element or attribute that the interpreter does not know.
- [x] 3.2 Add `output.PNG(ctx, res)`: the size and the transparent canvas of design D2, the drawing through `internal/raster`, the check of the context between elements, and the encoding with `image/png`. Verify the scenarios "Size of the image", "Colors of a node", "Dotted edge", "Bold face", "Font without a face of its own" and "Character without a glyph".
- [x] 3.3 Add the raster quality test: the PNG against `resvg`'s image of the same SVG, at the same size, skipped with a message when `resvg` is not fetched. Verify the scenarios "Same drawing as the SVG" and "Cyrillic label" at an SSIM of at least 0.95, and record the SSIMs measured on the curated cases in the design.

## 4. API and command line

- [x] 4.1 Append `png` to the formats in `gogv.go`, after the 14 of v1, and render it with `output.PNG` (design D5). Update the format tests. Verify the scenarios "List of formats", "Changed list" and "Two graphs as PNG", and that a render canceled during the rasterization of a large graph returns the context's error.
- [x] 4.2 Accept `-Tpng` in the command line. Verify the scenario "PNG to a file", and that `dot -Tpng` writes to standard output the bytes that `gogv.Render` returns.
- [x] 4.3 Add `png` to the README (Status, formats, "Not supported yet" without `png`) and to the landing page's list of formats. Verify that the landing page test passes and that the README names `png` as supported and `jpg` and `pdf` as not supported yet.
- [x] 4.4 Run `make determinism`, which covers every format of `gogv.Formats()`. Verify the scenario "PNG on two platforms": the hashes of the native, amd64 and WebAssembly runs are equal, `png` included.

## 5. Conformance

- [x] 5.1 Compare `png` with the reference's `svg` in `internal/conformance` (design D6), and add a `png` row to the report. Verify the scenarios "PNG close to the reference's SVG" and "PNG too large".
- [x] 5.2 Run `make conformance` with the gopuml corpora. Verify:
  - no case fails;
  - every case that fails only in `png` is listed in `known-differences.yaml` with the reason of its layout difference, and the design lists them;
  - no other case changes its outcome.

## 6. Acceptance

- [x] 6.1 Check hygiene and cost. Verify that these pass:
  - `make lint test provenance`;
  - the fused multiply-add tests;
  - `go test -race ./...`;
  - `make perf`, with no benchmark of the other formats significantly slower than `main`.

  Record in the design the growth of the `dot` binary and of the WebAssembly module.
- [x] 6.2 Render the DOT of gopuml's `@startdot` cases and `docs/example.gv` as `png` with the `dot` command, and look at the images. Verify that they show the graphs of their SVGs, labels included.

## Workflow follow-up

- Archive the change after the merge, and sync its delta specs.
- Release a version of gogv with the format, with notes that name the fonts and the size cost.
- In gopuml, after the release: render the PNG of `@startdot` with gogv, and change its "PNG of dot diagrams" requirement.
