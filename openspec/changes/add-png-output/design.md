# Design

## Context

See proposal.md for the motivation and the scope, and the delta specs for the behavior. The current state that shapes the approach:

- **Output:** `output.SVG` and `output.Xdot` each walk `layout.Result` on their own; there is no shared list of drawing operations. The SVG uses a small set of elements: `polygon`, `polyline`, `ellipse`, `path` (`M` and `C`), `text`, groups with a `transform` on the graph's group, `a` elements for tooltips, and the attributes `fill`, `stroke`, `stroke-width`, `stroke-dasharray`, `text-anchor`, `font-family`, `font-weight`, `font-style`, `font-stretch` and `font-size`. Colors are `#rrggbb`, `black`, `white`, `lightgrey` and `none`.
- **Fonts:** `internal/textmetrics` measures text with advance widths of the Liberation 2.1.5 fonts for ASCII, and every byte of a non-ASCII character as a space, as the reference without Pango does. `tools/fontmetrics` fetches the pinned fonts into `.cache/fonts` and writes the tables; CI regenerates them and fails on a difference. No glyph outline is part of the module.
- **Determinism:** `fma_test.go` files check that the packages that compute coordinates compile to no fused multiply-add on the architectures that would fuse. `make determinism` hashes every format of `gogv.Formats()` for every curated case on the native architecture, on amd64 and in WebAssembly.
- **Conformance:** `CompareSVG` rasterizes both SVGs with the pinned `resvg` at the reference's size in points, and `ImageSSIM` resamples the image it judges to the size of the reference's.
- **Observed on the pinned `resvg` with the Liberation fonts as the only fonts:**
  - it rasterizes an SVG of `62pt` by `44pt` as 83 by 59 pixels, and `134pt` by `116pt` as 179 by 155: its size in points times 4/3, rounded up;
  - it kerns: `AVAWAYTo` in Liberation Serif comes out with its pairs closer than their advances;
  - a family it does not know (`font-family="Foo"`) is drawn in Liberation Serif, and `Times,serif` and `Helvetica,sans-Serif` resolve through their generic families;
  - a character that no font has (`中`) is not drawn, and the text after it keeps an advance for it.
- **gopuml's raster driver** (`internal/klimt/g2d`, provenance "original", MIT): coverage masks (sampled for shapes and strokes, exact areas for glyphs), a stroker with dashes, joins and caps, 8-bit SrcOver compositing, and a loader of TrueType glyph outlines (`dejavu/outline.go`). It also emulates Java2D: pixel snapping of strokes, parallelogram shortcuts, Java's default caps and joins, shadows.
- **Largest drawing of the corpora:** `pprof/cpu-tags`, 943 by 2214 points, 1258 by 2952 pixels at 96 dpi, about 15 MB of pixels.

## Goals / Non-Goals

**Goals:**

- A PNG that `resvg` would draw for gogv's SVG with the Liberation fonts, close enough that the PNG passes the contract wherever the SVG does.
- Byte-identical PNGs on every platform, as every other format.
- No new dependency in `go.mod`.

**Non-Goals:**

- Pixel-identical output with `resvg`.
- The look of Graphviz's `png:cairo` or `png:gd`.
- Hinting, subpixel rendering, gamma correction.

## Decisions

### D1. The PNG is drawn from gogv's own SVG

`output.PNG` renders the graph's SVG with `output.SVG`, reads it back with an interpreter of the elements and attributes that gogv writes (Context), and rasterizes what it reads. The drawing is then the SVG's by construction: the same order, numbers rounded as in the SVG, the same colors and fonts.

Alternatives:

- a third writer over `layout.Result`, next to `svg.go` and `xdot.go`: it would repeat every choice of the SVG (default colors, table boxes, text lines, arrowheads) and drift from it;
- a list of drawing operations shared by `svg`, `xdot` and `png`: the cleanest model, but a refactor of two writers whose outputs must stay byte-identical, which is its own change.

The interpreter rejects, in tests, any element or attribute it does not know: a test renders every curated case as `svg` and checks that the interpreter knows all of it, so that a new SVG feature fails the test instead of disappearing from the PNG. `encoding/xml` reads the SVG.

### D2. Size and transform

One SVG unit (a point) is 4/3 of a pixel. The image is `ceil(width * 4/3)` by `ceil(height * 4/3)` pixels, `width` and `height` the whole points of the root `svg` element, as `resvg` sizes it (Context). The drawing starts at the top left corner, with the transform of the graph's group applied, and is not centered in the extra fraction of a pixel. The image starts transparent; the white polygon of the graph's background covers it but for that fraction.

### D3. The rasterizer, ported from gopuml

A new package, `internal/raster`, takes from `internal/klimt/g2d`:

- paths of lines and cubic Bezier curves, and their flattening;
- the sampled coverage of shapes and strokes, nonzero rule, and the exact coverage of glyphs;
- the stroker: dashes that run on across the segments of a subpath, butt caps, and miter joins with a limit of 4, the defaults of SVG, instead of Java's square caps and limit 10;
- the 8-bit SrcOver compositing on an `image.NRGBA`.

It leaves out the emulation of Java2D: no pixel snapping of strokes, no parallelogram shortcuts, no paints, shadows or clips. Ellipses become four cubic Bezier curves. Each ported file names its gopuml source in its provenance line, and the package gets an `fma_test.go`.

Alternatives: `golang.org/x/image/vector` compiles to 14 fused multiply-adds on arm64, so its images would differ between architectures, and it would be the first dependency of the module; a rasterizer written from scratch would redo the work of gopuml without its tests.

### D4. Glyph outlines as generated tables

`tools/fontmetrics` gets a second output: for each of the 12 faces, the code points of Basic Latin, Latin-1 Supplement, Latin Extended-A, Greek and Cyrillic that the face maps, with:

- the advance width;
- the outline: quadratic contours in font units, composite glyphs flattened into simple contours, hinting instructions dropped;
- the kerning pairs among these glyphs, from the font's `kern` table;
- the advance of the missing glyph.

The tables are deflated into one file that a new package, `internal/glyphs`, embeds with `go:embed` and decodes once, on the first PNG (`sync.OnceValue`). They stay apart from `internal/textmetrics`, which keeps measuring as the reference does: the drawn advances are the font's, as in `resvg`, not the measured ones.

A face is chosen from the SVG's font attributes as `resvg` chooses it among the Liberation fonts (Context): Liberation Sans for `Helvetica,sans-Serif` and `Liberation Sans`, Liberation Mono for `Courier,monospace` and `Liberation Mono`, Liberation Serif for any other family, `Arial` included; `font-weight="bold"` and `font-style` `italic` or `oblique` select the bold and italic faces; `font-stretch` is ignored, since there is no condensed face.

Text is set from its `x` and `y`, the baseline, shifted by the kerned width for `text-anchor` `middle` and `end`, at the font size times 4/3 pixels per point.

Alternatives: the whole TTF files (about 2.5 MB deflated), which cover scripts that gogv measures only as spaces; ASCII only, which would draw Cyrillic labels as gaps.

### D5. The format in the API

`png` is appended to the list of formats, after the 14 formats of v1, so that the order of the existing ones and the start of the "not recognized" message do not change. `gogv.Render` calls `output.PNG(ctx, res)`, which checks the context between the elements it draws, so that a canceled render stops during the rasterization too. The command line writes the bytes as it writes the other formats.

### D6. Conformance

For each case with a recorded `svg`, the runner renders `png` and rasterizes the reference's SVG with `resvg` at its own size, which is the reference's size at 96 dpi (D2), then applies the size check and `ImageSSIM`, which resamples the PNG to that size. Known differences stay per case. The report gets a `png` row.

The raster quality test of the delta spec, "Same drawing as the SVG", compares the PNG with `resvg`'s image of the same SVG, at the same size: the layout is the same on both sides, so only the rasterizers differ.

### D7. Licensing

The tables are data derived from fonts under the SIL Open Font License 1.1. The license text, copied from the fetched fonts, ships in `internal/glyphs` next to the tables, and `NOTICE` says that outlines of a subset of the Liberation 2.1.5 fonts are included. The tables are not a font: they hold no name, no font tables and no hinting, and cannot be installed as a font.

## Risks / Trade-offs

- [The pairs of the `kern` table may not be the kerning that `resvg` applies from `GPOS`] → the raster quality test measures it; if it falls short, the generator reads the pair adjustments of `GPOS` instead.
- [`resvg` may apply ligatures from `GSUB`] → the same test shows it on its cases; the generator can add the ligatures of the default features.
- [A case whose SVG passes at SSIM 0.90 at the reference's size may fall below 0.90 as a PNG at 96 dpi] → the first conformance run shows such cases; their layout differs from the reference's, and they become known differences with that reason.
- [Go's `compress/flate` may write other bytes in a later version, and fail the CI check of the generated tables] → the check compares the decoded tables, not the bytes of the file.
- [A subset of the fonts may count as a Modified Version under the OFL, which may not use the Reserved Font Names] → the tables carry no font name and are not a font (D7); the maintainer confirms this reading before the release.
- [Every program that imports gogv grows by about 450 KB, the WebAssembly module included] → accepted (proposal); a build tag can drop PNG later without changing the API.
- [Memory grows with the image: about 15 MB of pixels for the largest drawing of the corpora] → accepted; `dpi` and `size` stay out of scope.

## Migration Plan

Nothing to migrate: `png` is a new format, and the other formats keep their outputs byte for byte. The release notes name the format, the fonts and the size cost. After the release, gopuml can render the PNG of `@startdot` with gogv, which changes its "PNG of dot diagrams" requirement there.

## Open Questions

- Whether the SSIM of the raster quality test can be raised above 0.95 once measured on the curated cases.
