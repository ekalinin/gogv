# Design

## Context

See proposal.md for the motivation and the scope, and the delta specs for the behavior. The current state that shapes the approach:

- **Output:** `output.SVG` and `output.Xdot` each walk `layout.Result` on their own; there is no shared list of drawing operations. The SVG uses a small set of elements: `polygon`, `polyline`, `ellipse`, `path` (`M` and `C`), `text`, groups with a `transform` on the graph's group, `a` elements for tooltips, and the attributes `fill`, `stroke`, `stroke-width`, `stroke-dasharray`, `text-anchor`, `font-family`, `font-weight`, `font-style`, `font-stretch` and `font-size`. Colors are `#rrggbb`, `black`, `white`, `lightgrey` and `none`.
- **Fonts:** `internal/textmetrics` measures text with advance widths of the Liberation 2.1.5 fonts for ASCII, and every byte of a non-ASCII character as a space, as the reference without Pango does. `tools/fontmetrics` fetches the pinned fonts into `.cache/fonts` and writes the tables; CI regenerates them and fails on a difference. No glyph outline is part of the module.
- **Determinism:** `fma_test.go` files check that the packages that compute coordinates compile to no fused multiply-add on the architectures that would fuse. `make determinism` hashes every format of `gogv.Formats()` for every curated case on the native architecture, on amd64 and in WebAssembly.
- **Conformance:** `CompareSVG` rasterizes both SVGs with the pinned `resvg` at the reference's size in points, and `ImageSSIM` resamples the image it judges to the size of the reference's.
- **Observed on the pinned `resvg` with the Liberation fonts as the only fonts:**
  - it rasterizes an SVG of `62pt` by `44pt` as 83 by 59 pixels, and `134pt` by `116pt` as 179 by 155: both examples round to the same integer under nearest and ceiling. At 88pt the default is 117px. The PNG contract requires 118px, with the extra fractional pixel transparent;
  - it kerns: `AVAWAYTo` in Liberation Serif comes out with its pairs closer than their advances;
  - a family it does not know (`font-family="Foo"`) is drawn in Liberation Serif, and `Times,serif` resolves to Serif. The mixed-case generic in `Helvetica,sans-Serif` falls back to Serif as well;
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

One SVG unit (a point) is 4/3 of a pixel. The image is `ceil(width * 4/3)` by `ceil(height * 4/3)` pixels, `width` and `height` the whole points of the root `svg` element, as required by the PNG contract. The drawing starts at the top left corner, with the transform of the graph's group applied, and is not centered in the extra fraction of a pixel. The image starts transparent; the white polygon of the graph's background covers it but for that fraction.

### D3. The rasterizer, ported from gopuml

A new package, `internal/raster`, takes from `internal/klimt/g2d`:

- paths of lines and cubic Bezier curves, and their flattening;
- the sampled coverage of shapes and strokes, nonzero rule, and the exact coverage of glyphs;
- the stroker: dashes that run on across the segments of a subpath, butt caps, and miter joins with a limit of 4, the defaults of SVG, instead of Java's square caps and limit 10;
- the 8-bit SrcOver compositing on an `image.NRGBA`.

It leaves out the emulation of Java2D: no pixel snapping of strokes, no parallelogram shortcuts, no paints, shadows or clips. Ellipses use eight cubic Bezier arcs. With the pinned rasterizer, an ellipse and the equivalent eight-arc path gave identical pixels. At aspect ratios of 50:1 and higher the nearly horizontal octants of a wide, stroked ellipse follow their chords above a one-pixel stroke width. Fills keep their curvature. Each ported file names its gopuml source in its provenance line, and the package gets an `fma_test.go`.

Alternatives: `golang.org/x/image/vector` compiles to 14 fused multiply-adds on arm64, so its images would differ between architectures, and it would be the first dependency of the module; a rasterizer written from scratch would redo the work of gopuml without its tests.

### D4. Glyph outlines as generated tables

`tools/fontmetrics` gets a second output: for each of the 12 faces, the code points of Basic Latin, Latin-1 Supplement, Latin Extended-A, Greek and Cyrillic that the face maps, with:

- the advance width;
- the outline: quadratic contours in font units, composite glyphs flattened into simple contours, hinting instructions dropped;
- the kerning pairs among these glyphs, from the font's `kern` table;
- the advance of the missing glyph.

The tables are deflated into one file that a new package, `internal/glyphs`, embeds with `go:embed` and decodes once, on the first PNG (`sync.OnceValue`). They stay apart from `internal/textmetrics`, which keeps measuring as the reference does: the drawn advances are the font's, as in `resvg`, not the measured ones.

A face is chosen from the SVG's font attributes as `resvg` chooses it among the Liberation fonts (Context): Liberation Sans for `Liberation Sans` and the lower-case generic `sans-serif`, Liberation Mono for `Courier,monospace` and `Liberation Mono`, Liberation Serif for any other family, including `Arial` and the emitted `Helvetica,sans-Serif`; `font-weight="bold"` and `font-style` `italic` or `oblique` select the bold and italic faces; `font-stretch` is ignored, since there is no condensed face.

Text is set from its `x` and `y`, the baseline, shifted by the kerned width for `text-anchor` `middle` and `end`, at the font size times 4/3 pixels per point.

Alternatives: the whole TTF files (about 2.5 MB deflated), which cover scripts that gogv measures only as spaces; ASCII only, which would draw Cyrillic labels as gaps.

### D5. The format in the API

`png` is appended to the list of formats, after the 14 formats of v1, so that the order of the existing ones and the start of the "not recognized" message do not change. `gogv.Render` calls `output.PNG(ctx, res)`, which checks the context between the elements it draws, so that a canceled render stops during the rasterization too. The command line writes the bytes as it writes the other formats.

### D6. Conformance

For each case with a recorded `svg`, the runner renders `png` and rasterizes the reference's SVG with `resvg` at its own size, which is the reference's size at 96 dpi (D2), on a whole-pixel outer SVG viewport to keep the 96 dpi scale, then applies the size check and `ImageSSIM`, which resamples the PNG to that size. Known differences stay per case. The report gets a `png` row.

The raster quality test of the delta spec, "Same drawing as the SVG", compares the PNG with `resvg`'s image of the same SVG, at the same size: the layout is the same on both sides, so only the rasterizers differ.

### D7. Licensing

The tables are data derived from fonts under the SIL Open Font License 1.1. The license text, copied from the fetched fonts, ships in `internal/glyphs` next to the tables, and `NOTICE` says that outlines of a subset of the Liberation 2.1.5 fonts are included. The tables are not a font: they hold no name, no font tables and no hinting, and cannot be installed as a font.

## Risks / Trade-offs

- [The pairs of the `kern` table may not be the kerning that `resvg` applies from `GPOS`] → the raster quality test measures it; if it falls short, the generator reads the pair adjustments of `GPOS` instead.
- [`resvg` may apply ligatures from `GSUB`] → the same test shows it on its cases; the generator can add the ligatures of the default features.
- [A case whose SVG passes at SSIM 0.90 at the reference's size may fall below 0.90 as a PNG at 96 dpi] → the first conformance run shows such cases; their layout differs from the reference's, and they become known differences with that reason.
- [Go's `compress/flate` may write other bytes in a later version, and fail the CI check of the generated tables] → the check compares the decoded tables, not the bytes of the file.
- [A subset of the fonts may count as a Modified Version under the OFL, which may not use the Reserved Font Names] → the tables carry no font name and are not a font (D7); the maintainer confirms this reading before the release.
- [Binary size] → the 423 KB outline payload and the renderer both contribute to the linked size. Measured costs for the CLI and WebAssembly module are recorded below.
- [Memory grows with the image: about 15 MB of pixels for the largest drawing of the corpora] → accepted; `dpi` and `size` stay out of scope.

## Migration Plan

Nothing to migrate: `png` is a new format, and the other formats keep their outputs byte for byte. The release notes name the format, the fonts and the size cost. After the release, gopuml can render the PNG of `@startdot` with gogv, which changes its "PNG of dot diagrams" requirement there.

## Open Questions

- Whether the SSIM of the raster quality test can be raised above 0.95 once measured on the curated cases.


## Verification

The pinned resvg 0.48.1 and Liberation 2.1.5 rasterized the original SVG on a whole-pixel outer viewport at 96 dpi. The 0.95 quality threshold applies to the drawing and Cyrillic scenarios. The other probes exercise specific rasterization decisions.

| Drawing | Grayscale SSIM |
|---|---:|
| All supported shapes, cluster, table, edge labels, dashes and wide stroke | 0.998196 |
| Привет in Liberation Serif | 0.995904 |
| AVOW with Helvetica-Bold | 0.996428 |
| AVOW with Arial | 0.996386 |
| 300 x characters in a wide ellipse | 0.994130 |

For Helvetica-Bold, changing just the family in the SVG from `Helvetica,sans-Serif` to `Liberation Serif` produced identical reference PNG bytes. Changing it to `Helvetica,sans-serif` produced the bytes of explicit `Liberation Sans`.

Three long-label cases initially scored about 0.75 against their own SVGs. Replacing an SVG ellipse with four cubic arcs reproduced the outline discrepancy in resvg alone. Eight arcs reproduced the original ellipse, including the straight sections of its stroke. After matching this geometry, the full reference comparison had 517 PNG passes, 39 previously known differences, 37 cases with unsupported features and zero failures. All 607 overall case outcomes matched the baseline, including the 14 CLI cases.

With Go 1.27.4, `-trimpath -buildvcs=false` and the same build commands on main (`c645813`) and the PNG implementation:

| Build | Before (bytes) | After (bytes) | Increase (bytes) |
|---|---:|---:|---:|
| dot (darwin/arm64) | 3,915,810 | 5,017,154 | 1,101,344 |
| Playground (js/wasm) | 4,617,248 | 6,020,152 | 1,402,904 |

On the same Apple M3 Pro, ten alternating rounds of `make perf` against main found no significant change in SVG render time for the 60-, 100- and 150-class graphs. The geometric mean changed by +0.33%. All 4,158 hashes for the preceding 14 formats matched main.

The compressed outlines account for 423,320 bytes. The module also links the SVG reader, rasterizer and PNG encoder. The packaged NOTICE includes the OFL text for the distributed WebAssembly build.

### Curated corpus at identical layout

293 rendered graphs from 290 of the 297 curated inputs had drawings. The remaining inputs produced no graph. Each score compares the PNG with the SVG of the same graph.

| Corpus | Graphs | Minimum | Median | Maximum |
|---|---:|---:|---:|---:|
| dot-language | 102 | 0.993961 | 0.997276 | 0.998824 |
| dot-layout | 159 | 0.993424 | 0.997733 | 0.999697 |
| output-formats | 25 | 0.996112 | 0.997384 | 0.998560 |
| pprof | 7 | 0.998597 | 0.999011 | 0.999229 |

<details>
<summary>Scores by input and graph, in source order</summary>

#### dot-language

| Input | SSIM |
|---|---|
| canon-canon-01 | 0.997571 |
| canon-canon-02 | 0.995829 |
| canon-canon-03 | 0.996948 |
| canon-canon-04 | 0.996809 |
| canon-canon-05 | 0.997117 |
| canon-canon-06 | 0.998681 |
| canon-canon-07 | 0.998678 |
| canon-canon-08 | 0.997812 |
| canon-canon-09 | 0.997055 |
| canon-canon-10 | 0.997766 |
| canon-canon-11 | 0.996359 |
| canon-canon2-12 | 0.997423 |
| canon-canon2-13 | 0.995536 |
| canon-canon2-14 | 0.997234 |
| canon-canon2-15 | 0.997234 |
| canon-canon2-16 | 0.996983 |
| canon-canon2-17 | 0.997812 |
| canon-canon2-18 | 0.997837 |
| canon-canon2-19 | 0.997958 |
| canon-canon2-20 | 0.997587 |
| canon-canon2-21 | 0.997221 |
| canon-canon2-22 | 0.997382 |
| canon-canon2-23 | 0.997503 |
| canon-canon2-24 | 0.996335 |
| canon-canon2-25 | 0.997680 |
| canon-canon2-26 | 0.998351 |
| canon-canon2-27 | 0.993961 |
| canon-canon3-A | 0.997958 |
| canon-canon3-B1 | 0.997021 |
| canon-canon3-B2 | 0.998390 |
| canon-canon3-C | 0.998286 |
| canon-canon3-D | 0.996411 |
| canon-canon3-E | 0.996885 |
| canon-canon3-F | 0.997789 |
| canon-canon3-G | 0.997571 |
| canon-canon4-H | 0.997216 |
| canon-canon4-I | 0.998144 |
| canon-canon4-J | 0.995163 |
| canon-canon4-K | 0.996359 |
| canon-canon4-L | 0.996807 |
| canon-canon4-M | 0.997571 |
| canon-canon5-N1 | 0.994471 |
| canon-canon5-N10 | 0.997571 |
| canon-canon5-N11 | 0.997085 |
| canon-canon5-N12 | 0.997571 |
| canon-canon5-N2 | 0.994130 |
| canon-canon5-N3 | 0.997591 |
| canon-canon5-N4 | 0.997926 |
| canon-canon5-N5 | 0.996983 |
| canon-canon5-N6 | 0.997571 |
| canon-canon5-N7 | 0.995163 |
| canon-canon5-N8 | 0.997021 |
| canon-canon5-N9 | 0.998615 |
| canon-long-strings | 0.994214 |
| canon-p-P1 | 0.997571 |
| canon-p-P10 | 0.997571 |
| canon-p-P11 | 0.997728 |
| canon-p-P12 | 0.997571 |
| canon-p-P14 | 0.998286 |
| canon-p-P2 | 0.997958 |
| canon-p-P3 | 0.997021 |
| canon-p-P4 | 0.997571 |
| canon-p-P5 | 0.997571 |
| canon-p-P7 | 0.997021 |
| canon-p-P8 | 0.996821 |
| canon-p-P8s | 0.997571 |
| canon-p-P9 | 0.997234 |
| cluster-attributes | 0.997003 |
| cluster-empty | 0.997021 |
| cluster-graph-label | 0.996751 |
| cluster-html-label | 0.995940 |
| cluster-in-plain-subgraph | 0.995578 |
| cluster-name-case | 0.995847 |
| cluster-nested-node | 0.994977 |
| cluster-rank-set-across | 0.997355 |
| cluster-shared-first-nested | 0.994942 |
| cluster-shared-nested | 0.995578 |
| cluster-shared-node | 0.995578 |
| cluster-style-filled | 0.995940 |
| compass-point | 0.997571 |
| edge-label-attributes | 0.997666 |
| edge-label-escapes | 0.998307 |
| error-second-graph | 0.997021 |
| grammar-all | 0.998778 |
| grammar-several-graphs | 0.997571, 0.997745, 0.997055 |
| head-label-angle | 0.997539 |
| node-lists | 0.998824 |
| port-attributes | 0.997824 |
| port-compass-name | 0.997935 |
| port-loop | 0.998277 |
| port-unknown | 0.996847 |
| port-unknown-order | 0.997972 |
| pprof-attributes | 0.995486 |
| style-list | 0.997159 |
| style-list-unsupported | 0.997021 |
| table-bad-values | 0.997319 |
| table-cell-port | 0.996258 |
| table-grid-gopuml | 0.997831 |
| table-label-forms | 0.995914 |
| table-row-span | 0.997021 |

#### dot-layout

| Input | SSIM |
|---|---|
| arrow-back | 0.997538 |
| arrow-both-empty | 0.997858 |
| binary-tree | 0.999025 |
| box3d | 0.997147 |
| chain | 0.997728 |
| class-like | 0.996863 |
| cluster-block-ranking | 0.997928 |
| cluster-color | 0.996955 |
| cluster-deep | 0.994425 |
| cluster-edge-around | 0.997642 |
| cluster-edges-between | 0.997081 |
| cluster-label | 0.995881 |
| cluster-label-font | 0.995705 |
| cluster-label-left | 0.996149 |
| cluster-label-lr | 0.996355 |
| cluster-label-right | 0.996060 |
| cluster-label-wide | 0.995786 |
| cluster-lr | 0.997733 |
| cluster-margin | 0.995940 |
| cluster-nested | 0.994977 |
| cluster-nested-labels | 0.997223 |
| cluster-siblings | 0.995578 |
| cluster-source-sink | 0.998352 |
| cluster-two-chains | 0.997985 |
| colors | 0.997676 |
| components | 0.998670 |
| constraint-false | 0.997222 |
| crossing | 0.997812 |
| cycle | 0.996824 |
| diamond-dag | 0.998678 |
| edge-avoids-node | 0.998286 |
| edge-label | 0.997611 |
| edge-label-between-clusters | 0.996086 |
| edge-label-chain | 0.997897 |
| edge-label-cluster | 0.997383 |
| edge-label-cycle | 0.997108 |
| edge-label-fan | 0.998761 |
| edge-label-flat | 0.996961 |
| edge-label-flat-rank | 0.998268 |
| edge-label-font | 0.997771 |
| edge-label-long | 0.997955 |
| edge-label-loop | 0.997080 |
| edge-label-loop-lr | 0.997844 |
| edge-label-lr | 0.998378 |
| edge-label-minlen | 0.998376 |
| edge-label-multiline | 0.998116 |
| edge-label-others | 0.997915 |
| edge-label-parallel | 0.997194 |
| fan-in | 0.998694 |
| fan-out | 0.998782 |
| flat-edges | 0.998232 |
| fontname-arial | 0.994905 |
| fontname-courier | 0.996203 |
| fontname-helvetica-bold | 0.995005 |
| fontname-monospace | 0.994783 |
| fontname-sans | 0.994783 |
| fontname-serif | 0.994783 |
| fontname-unknown | 0.994783 |
| fontname-verdana | 0.994783 |
| fontsize | 0.997032 |
| graph-label | 0.997341 |
| graph-label-left | 0.998537 |
| graph-label-right | 0.998547 |
| head-tail-labels | 0.997425 |
| head-tail-labels-fan | 0.998256 |
| input-order | 0.997319 |
| invisible-edge | 0.997727 |
| k33 | 0.997616 |
| long-edges | 0.998471 |
| lr-tree | 0.998671 |
| minlen-0 | 0.997222 |
| minlen-2 | 0.997928 |
| mixed-sizes | 0.998871 |
| multiline | 0.995833 |
| nodesep | 0.998027 |
| penwidth-arrows | 0.997589 |
| penwidths | 0.997853 |
| point | 0.998181 |
| polyline | 0.998950 |
| port-chain | 0.998857 |
| port-cluster | 0.997008 |
| port-flat | 0.998099 |
| port-flat-arc | 0.997799 |
| port-head | 0.998932 |
| port-lr | 0.998783 |
| port-lr-one | 0.998897 |
| port-node | 0.999291 |
| port-order | 0.998738 |
| port-parallel | 0.999120 |
| port-table | 0.998110 |
| port-three | 0.998822 |
| rank-max | 0.998649 |
| rank-min | 0.998286 |
| rank-on-cluster | 0.996735 |
| rank-on-root | 0.997222 |
| rank-same | 0.998395 |
| rank-sink | 0.997882 |
| rank-sink-in-cluster | 0.997889 |
| rank-source | 0.998754 |
| rank-source-in-cluster | 0.997996 |
| rankdir-lr | 0.997295 |
| ranksep | 0.998091 |
| rect-no-label | 0.997440 |
| reduced-ChenMovieAlias_Test-1 | 0.998570 |
| reduced-ChenMovieAlias_Test-1-worst | 0.998376 |
| reduced-ChenMovie_Test-1 | 0.998333 |
| reduced-ChenMovie_Test-1-worst | 0.997896 |
| reduced-choice-fork-join-1 | 0.998060 |
| reduced-choice-fork-join-1-worst | 0.997861 |
| reduced-entities-relationship-and-attributes-1 | 0.998556 |
| reduced-entities-relationship-and-attributes-1-worst | 0.998569 |
| reduced-history-style-1 | 0.998043 |
| reduced-history-style-1-worst | 0.998043 |
| reduced-interactive-SVG0006_Svek-1 | 0.997325 |
| reduced-interactive-SVG0006_Svek-1-worst | 0.995977 |
| reduced-simple-A0004-1 | 0.996884 |
| reduced-simple-A0004-1-worst | 0.998149 |
| reduced-simple-ComponentExtraArrows_0001-1 | 0.996673 |
| reduced-simple-ComponentExtraArrows_0001-1-worst | 0.997143 |
| reduced-state2-1 | 0.997356 |
| reduced-state2-1-worst | 0.997682 |
| reduced-state3-1 | 0.996983 |
| reduced-state3-1-worst | 0.997632 |
| rounded | 0.998659 |
| sametail | 0.998576 |
| sametail-two-groups | 0.998714 |
| self-loop | 0.996586 |
| shapes | 0.997753 |
| shapes-labels | 0.999026 |
| shortest-ranking | 0.998286 |
| straight-chain | 0.997812 |
| table-borders | 0.995531 |
| table-cell-fill | 0.994337 |
| table-cell-overrides | 0.996627 |
| table-cluster | 0.994290 |
| table-colors | 0.996604 |
| table-default-grid | 0.996463 |
| table-edge | 0.997177 |
| table-edge-head-tail | 0.997429 |
| table-edge-not-fixed | 0.997349 |
| table-edge-small | 0.997861 |
| table-fractions | 0.997174 |
| table-grid-edges | 0.998730 |
| table-larger | 0.996542 |
| table-no-borders | 0.999697 |
| table-node | 0.997111 |
| table-node-default | 0.993583 |
| table-node-ellipse | 0.995203 |
| table-span | 0.994458 |
| table-span-uneven | 0.993424 |
| two-edges | 0.996821 |
| weight-across | 0.998738 |
| weight-rank | 0.998722 |
| weight-straight | 0.998318 |
| weight-zero | 0.998860 |
| wide-label | 0.997851 |
| xlabel-edge | 0.997581 |
| xlabel-node | 0.997239 |
| xlabel-nodes | 0.998503 |

#### output-formats

| Input | SSIM |
|---|---|
| clusters-labels | 0.997277 |
| colors-styles | 0.998560 |
| defaults | 0.997167 |
| dotted-wide-edges | 0.997599 |
| edge-order | 0.997972 |
| filled-nodes | 0.997754 |
| graph-label-left | 0.997477 |
| json-anonymous | 0.997384 |
| json-escapes | 0.996112 |
| json-subgraphs | 0.997835 |
| justified-lines | 0.996680 |
| layout-attributes | 0.997113 |
| loop-flat | 0.998404 |
| plain-styles | 0.997191 |
| ports | 0.998473 |
| rankdir-lr | 0.997900 |
| several-graphs | 0.997571, 0.997169 |
| shapes | 0.998444 |
| svg-inline | 0.997021 |
| table-labels | 0.996192 |
| tooltips-ids | 0.996680 |
| xdot-edge | 0.997611 |
| xdot-node | 0.997021 |
| xdot-table | 0.997209 |

#### pprof

| Input | SSIM |
|---|---|
| cpu | 0.999229 |
| cpu-diff | 0.999108 |
| cpu-focus | 0.999149 |
| cpu-nodecount | 0.998852 |
| cpu-tags | 0.999011 |
| heap | 0.998778 |
| heap-nodecount | 0.998597 |

</details>
