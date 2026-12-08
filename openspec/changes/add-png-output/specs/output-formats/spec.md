## ADDED Requirements

### Requirement: PNG output

`png` output SHALL be a PNG image, in true color with antialiasing, of the drawing that `svg` output describes, at 96 dpi: one point of the SVG is 4/3 of a pixel. The image SHALL be as wide and as high as the `svg` root element, in whole points, times 4/3, each rounded up to a whole number of pixels. The parts of the image that the drawing does not cover SHALL be transparent.

#### Scenario: Size of the image

- **WHEN** `digraph G { a }`, whose `svg` is 62 by 44 points, is rendered as `png`
- **THEN** the output is a PNG image of 83 by 59 pixels

#### Scenario: Colors of a node

- **WHEN** `digraph { a [shape=box, style=filled, fillcolor="#ff0000", label=""] }` is rendered as `png`
- **THEN** the pixel at the center of the node is opaque `#ff0000`, and the pixel at the top left corner of the image is opaque white, the background of the graph

### Requirement: PNG drawing

`png` output SHALL draw the elements of the `svg` drawing, in the same order and with the same geometry, colors, stroke widths, dashes, fonts and texts, filled and stroked as SVG fills and strokes them: the nonzero rule, butt caps, and miter joins with a limit of 4.

#### Scenario: Same drawing as the SVG

- **WHEN** a graph with clusters, filled nodes of every supported shape, a dotted edge, an edge with `penwidth=3`, edge labels and a table label is rendered as `png` and as `svg`
- **THEN** the PNG reaches an SSIM (grayscale) of at least 0.95 with the SVG rasterized by the pinned `resvg` at the PNG's size, with the Liberation 2.1.5 fonts as the only fonts

#### Scenario: Dotted edge

- **WHEN** `digraph { a -> b [style=dotted] }` is rendered as `png`
- **THEN** the pixels along the curve of the edge alternate between drawn and not drawn, and those of its arrowhead are drawn without gaps

### Requirement: Text in PNG

`png` output SHALL draw text with the glyph outlines of the Liberation 2.1.5 fonts, without hinting, kerned, in the face that the `svg` font attributes name: Liberation Sans for Liberation Sans and the lower-case generic sans-serif, Liberation Mono for Courier and Liberation Mono, Liberation Serif for the emitted Helvetica,sans-Serif and any other unmatched font, in bold, italic or both.

#### Scenario: Bold face

- **WHEN** `digraph { a [fontname="Helvetica-Bold"] }` is rendered as `png`
- **THEN** the label is drawn with the outlines of Liberation Serif Bold, matching the fallback of the pinned SVG rasterizer

#### Scenario: Font without a face of its own

- **WHEN** `digraph { a [fontname="Arial"] }` is rendered as `png`
- **THEN** the label is drawn with the outlines of Liberation Serif, as the SVG rasterized with the Liberation fonts only draws it

### Requirement: Characters in PNG

`png` output SHALL draw the characters of Basic Latin, Latin-1 Supplement, Latin Extended-A, Greek and Cyrillic. Any other character SHALL take the advance of the face's missing glyph and SHALL NOT be drawn.

#### Scenario: Cyrillic label

- **WHEN** `digraph { a [label="Привет"] }` is rendered as `png`
- **THEN** the label is drawn with the Cyrillic glyphs of Liberation Serif, and reaches the SSIM of the scenario "Same drawing as the SVG" with the SVG rasterized by `resvg`

#### Scenario: Character without a glyph

- **WHEN** `digraph { a [label="A中B"] }` is rendered as `png`
- **THEN** `A` and `B` are drawn, nothing is drawn between them, and `B` lies where it lies after a missing glyph of Liberation Serif

## MODIFIED Requirements

### Requirement: Several graphs

For an input with several graphs, the output SHALL be the output of each graph, in input order, written one after another.

#### Scenario: Two graphs as SVG

- **WHEN** `digraph A { a }` on one line and `digraph B { b }` on the next are rendered as `svg`
- **THEN** the output is the SVG document of `A` followed by the SVG document of `B`

#### Scenario: Two graphs as PNG

- **WHEN** `digraph A { a }` on one line and `digraph B { b }` on the next are rendered as `png`
- **THEN** the output is the PNG image of `A` followed by the PNG image of `B`

### Requirement: Deterministic output

For the same input and format, the output SHALL be byte-identical across runs, machines, operating systems and processor architectures. It SHALL NOT depend on installed fonts, the time, the locale or the environment.

#### Scenario: Two platforms

- **WHEN** the same DOT input is rendered as `svg` on linux/amd64 and on darwin/arm64
- **THEN** the two outputs are byte-identical

#### Scenario: PNG on two platforms

- **WHEN** the same DOT input with labels is rendered as `png` on linux/amd64, on darwin/arm64 and in WebAssembly
- **THEN** the three images are byte-identical
