## MODIFIED Requirements

### Requirement: SVG drawing

Node outlines SHALL be `polygon` elements for polygonal shapes, `ellipse` elements for `ellipse`, `circle` and `point`, and `path` elements of cubic Bezier segments for rounded rectangles, records with rounded outlines and rounded diamonds. A record SHALL draw each field's text separately, with `polyline` elements for its separators. A node with `style=filled` SHALL fill its outline with its `fillcolor`, or else its `color`, or else `lightgrey`, and a filled `plaintext` node SHALL be a filled `polygon` without a stroke; a `box3d` node SHALL be a `polygon` and three `polyline` elements for its depth. Cluster boxes SHALL be `polygon` elements with no fill. Edges SHALL be `path` elements whose `d` attribute is a move followed by cubic Bezier segments (`M x,y C ...`), and arrowheads SHALL be `polygon` elements; an edge with `style=dotted` SHALL have `stroke-dasharray="1,5"` on its curve and not on its arrowheads, and an edge with a `penwidth` other than 1 SHALL have it as the `stroke-width` of its curve and of its arrowheads. Labels SHALL be `text` elements, one per line, with the font family, the font size and the color of the label. The labels of an edge (`label`, `xlabel`, `headlabel`, `taillabel`) SHALL be in the edge's group, after its arrowheads, and the `xlabel` of a node in the node's group, after its label. A table label SHALL be drawn as the reference draws it: a `polygon` over the table filled with its `BGCOLOR` and without a stroke, when it has one, and a `polygon` for the border of the table, when its border is not 0; then, for each cell in order, a filled `polygon` for its `BGCOLOR` and a `polygon` for its border, likewise. Borders SHALL be in the `COLOR` of the cell or the table, or else in the color of the outline of the object that holds the label; a border wider than 1 point SHALL have a `stroke-width` and be drawn half its width inside its box. A color given as `#RRGGBB` SHALL be written in lower case in the `stroke` and `fill` attributes, and the default color SHALL be black.

#### Scenario: Node color

- **WHEN** a node has `color="#FF0000"`
- **THEN** its outline element has `stroke="#ff0000"`

#### Scenario: Edge path

- **WHEN** `digraph { a -> b }` is rendered as `svg`
- **THEN** the edge group has a `path` whose `d` starts with `M` and continues with `C`, and a `polygon` for the arrowhead

#### Scenario: Cluster box

- **WHEN** a cluster with `color="#FF0000"` and `label="A"` is rendered as `svg`
- **THEN** its group has a `polygon` with `fill="none"` and `stroke="#ff0000"`, and a `text` element `A`

#### Scenario: Edge label

- **WHEN** `digraph { a -> b [label="x"] }` is rendered as `svg`
- **THEN** the edge group has a `text` element `x` after the arrowhead `polygon`

#### Scenario: Table label that gopuml reads

- **WHEN** `digraph { a -> b [label=<<TABLE BGCOLOR="#000009" FIXEDSIZE="TRUE" WIDTH="57" HEIGHT="17"><TR><TD></TD></TR></TABLE>>] }` is rendered as `svg`
- **THEN** the edge group has a `polygon` with `fill="#000009"` and `stroke="none"` whose points are the corners of a 57 by 17 points box, then a `polygon` for the border of the table and one for the border of its cell

#### Scenario: Cells and their colors

- **WHEN** a table with `BGCOLOR="#000009" COLOR="#00000F"` has a cell with `BGCOLOR="#000001" COLOR="#00000E"` and a cell with `BGCOLOR="#000002"`
- **THEN** the `svg` has, in this order, the table's fill and its border in `#00000f`, the first cell's fill and its border in `#00000e`, and the second cell's fill and its border in `#00000f`

#### Scenario: Grid without borders

- **WHEN** a table with `BORDER="0" CELLBORDER="0"` has one cell with `BGCOLOR="#000006"` among empty cells
- **THEN** the only `polygon` of the table is that cell's fill, without a stroke

#### Scenario: Filled nodes

- **WHEN** nodes have `style=filled`, `style=filled, color="#FF0000"`, `fillcolor="#00FF00"` without `style=filled`, and `shape=box, style=filled, fillcolor="#0000FF"`, rendered as `svg`
- **THEN** their outlines have `fill="lightgrey"`, `fill="#ff0000"`, `fill="none"` and `fill="#0000ff"`

#### Scenario: Box with depth in svg

- **WHEN** a node has `shape=box3d` and is rendered as `svg`
- **THEN** its group has a `polygon` of 6 corners and three `polyline` elements

#### Scenario: Dotted and wide edges

- **WHEN** an edge has `style=dotted` and another one `penwidth=3`, rendered as `svg`
- **THEN** the first one's `path` has `stroke-dasharray="1,5"` and its arrowhead has none, and the second one's `path` and arrowhead have `stroke-width="3"`

#### Scenario: Documentation styles in gopuml

- **WHEN** the graph is `digraph foo { node [style=rounded] node1 [shape=box] node2 [fillcolor=yellow, style="rounded,filled", shape=diamond] node3 [shape=record, label="{ a | b | c }"] node1 -> node2 -> node3 }`
- **THEN** the box and the record have rounded outlines, the diamond is a curved path with `fill="yellow"`, and the record contains three separate texts and two horizontal dividers
- **AND** both edges meet their nodes as in the reference, and the drawing contains no literal field delimiters

### Requirement: Plain output

`plain` output SHALL follow the format documented by Graphviz: a `graph` line with the scale and the size, one `node` line per node with its center, size, label, style, shape and colors, one `edge` line per edge with its control points, its label and the label's center when it has a `label`, its style and its color, and a final `stop` line. Sizes and coordinates SHALL be in inches, with `y` growing upward. A record SHALL retain its source label, including the field delimiters and escapes. HTML labels SHALL be written as the reference writes them. A node's style SHALL be written as the reference writes it (`filled`), and its fill color SHALL be its `fillcolor` as written, or else its `color`, or else `lightgrey`; an edge's style SHALL be written likewise (`dotted`).

#### Scenario: Plain lines

- **WHEN** `digraph { a -> b }` is rendered as `plain`
- **THEN** the output is a `graph` line, two `node` lines, one `edge` line from `a` to `b` and a `stop` line

#### Scenario: Edge label in plain

- **WHEN** `digraph { a -> b [label="x"] }` is rendered as `plain`
- **THEN** the `edge` line has, after the control points, `x` and the center of the label, then the style and the color

#### Scenario: Styles in plain

- **WHEN** `digraph { a [style=filled, fillcolor="#00FF00"]; a -> b [style=dotted] }` is rendered as `plain`
- **THEN** the line of `a` ends with `filled ellipse black #00FF00`, and the edge line ends with `dotted black`

#### Scenario: Record syntax retained

- **WHEN** a node with `shape=record, label="{ a | b | c }"` is rendered as `plain`
- **THEN** its node line contains the label `"{ a | b | c }"` and shape `record`

### Requirement: Attributed DOT output

`dot` output SHALL be the `canon` output of the graph to which the layout adds its attributes, as the reference adds them:

- the graph and each drawn cluster: `bb`, the box of the drawing or of the cluster as `"llx,lly,urx,ury"`; with a label, `lp`, the label's center, and `lwidth` and `lheight`, its size in inches
- each node: `pos`, its center as `"x,y"`, `width` and `height`, its size in inches, and `xlp`, the center of its `xlabel`
- each record node also has `rects`, a space-separated list of `llx,lly,urx,ury` rectangles in points, one per leaf in label order
- each edge, invisible ones included: `pos`, the control points of its curve, after `e,x,y`, the tip of the arrowhead at its head, and `s,x,y`, the tip of the one at its tail, when it has them; `lp`, `xlp`, `head_lp` and `tail_lp`, the centers of its `label`, `xlabel`, `headlabel` and `taillabel`

Coordinates SHALL be in points, with `y` growing upward from the bottom left corner of the drawing, and numbers SHALL be written as the reference writes them, with at most five significant digits (`88.651`). An object that gets a layout attribute SHALL be written as `canon` writes an object with attributes; unlike in `canon`, an anonymous subgraph of the graph or of a cluster SHALL be written even when it has nothing of its own, and a subgraph SHALL have the graph attributes of the layout only when they are its own, as the reference writes them. `gv` output SHALL be the same as `dot` output.

#### Scenario: Layout attributes

- **WHEN** `digraph G { a -> b [label="x"]; a [shape=rect, color="#FF0000"] }` is rendered as `dot`
- **THEN** the output is the reference's `canon` output with `bb` on the graph, `height`, `pos` and `width` on `a` and on `b`, which gets a statement of its own, and `lp` and `pos` on the edge, whose `pos` starts with `e,`

#### Scenario: Clusters and external labels

- **WHEN** a graph with `label="Title"` has a cluster with `label="C"` and an edge with `headlabel="H"` is rendered as `dot`
- **THEN** the graph has `bb`, `lheight`, `lp` and `lwidth`, the cluster has `bb`, `lheight`, `lp` and `lwidth`, and the edge has `head_lp`

#### Scenario: Same output as gv

- **WHEN** a graph is rendered as `dot` and as `gv`
- **THEN** the two outputs are byte-identical

#### Scenario: Three field rectangles

- **WHEN** `digraph { a [shape=record, label="{ a | b | c }"] }` is rendered as `dot`
- **THEN** the field rectangles run from top to bottom as `0,50.1,54,74.9 0,25.3,54,50.1 0,0.5,54,25.3`

### Requirement: xdot output

`xdot`, `xdot1.2` and `xdot1.4` output SHALL be the `dot` output with the graph attribute `xdotversion` set to `1.7`, `1.2` and `1.4`, and with the drawing of each object as the drawing operations of the xdot format of the Graphviz documentation, in the attributes that the reference uses:

- `_draw_`: the background of the graph, the box of a cluster, the outline of a node and the curve of an edge
- `_ldraw_`: the label of the graph or of a cluster; the label and the `xlabel` of a node; the `label` and the `xlabel` of an edge
- `_hdraw_` and `_tdraw_`: the arrowheads at the head and at the tail of an edge; `_hldraw_` and `_tldraw_`: its `headlabel` and `taillabel`

The operations SHALL be those that draw what `svg` draws, in the same order: pen and fill colors (`c`, `C`), styles (`S`), polygons (`p`, `P`), ellipses (`e`, `E`), Bezier curves (`B`, `b`), fonts (`F`) and texts (`T`), with colors in lower case, numbers with at most two decimals and the backslashes of texts doubled, as the reference writes them; a border wider than 1 point SHALL set its pen width (`S 15 -setlinewidth(2)`) when it changes, and an object that sets `style=solid` SHALL start its outline with `S 5 -solid`. A filled outline SHALL set its fill color (`C`) and use the filled operation (`P`, `E`, `b`), with `lightgrey` written `#d3d3d3` and `yellow` written `#ffff00`; the depth of a `box3d` node SHALL be three polylines (`L`); an edge with `style=dotted` SHALL start its curve with `S 6 -dotted`, and an edge with a `penwidth` other than 1 SHALL start its curve and its arrowheads with `S 15 -setlinewidth(N)`. An invisible object SHALL have no drawing operations. For the formats of v1, the three versions SHALL differ only in `xdotversion`.

#### Scenario: Node in xdot

- **WHEN** `digraph { a }` is rendered as `xdot`
- **THEN** the output is byte-identical to the reference's: the graph has `_draw_="c 9 -#fffffe00 C 7 -#ffffff P 4 0 0 0 36 54 36 54 0 "`, `bb` and `xdotversion=1.7`, and `a` has `_draw_="c 7 -#000000 e 27 18 27 18 "` and `_ldraw_="F 14 11 -Times-Roman c 7 -#000000 T 27 13.8 0 6.21 1 -a "`

#### Scenario: Edge in xdot

- **WHEN** `digraph { a -> b [label="x"] }` is rendered as `xdot`
- **THEN** the edge has a `_draw_` with one `B` curve, a `_hdraw_` with a filled `P` triangle, and an `_ldraw_` with the text `x`

#### Scenario: Table label in xdot

- **WHEN** a node has `shape=plaintext, label=<<TABLE><TR><TD PORT="p" BGCOLOR="#000001"></TD><TD WIDTH="20"></TD></TR></TABLE>>` and is rendered as `xdot`
- **THEN** its `_ldraw_` has, in the order of the `svg` drawing, a `p` polygon for the border of the table, a `P` polygon filled with `#000001` and a `p` polygon for the first cell, and a `p` polygon for the second cell

#### Scenario: Versions

- **WHEN** a graph is rendered as `xdot1.2`
- **THEN** the output is its `xdot` output with `xdotversion=1.2`

#### Scenario: Filled node in xdot

- **WHEN** `digraph { a [style=filled] }` is rendered as `xdot`
- **THEN** `a` has `_draw_="c 7 -#000000 C 7 -#d3d3d3 E 27 18 27 18 "`

#### Scenario: Dotted and wide edges in xdot

- **WHEN** an edge has `style=dotted` and another one `penwidth=3`, rendered as `xdot`
- **THEN** the first one's `_draw_` starts with `S 6 -dotted` and its `_hdraw_` with `S 5 -solid`, and the second one's `_draw_` and `_hdraw_` start with `S 15 -setlinewidth(3)`

#### Scenario: Record and diamond drawing operations

- **WHEN** the documentation styles graph is rendered as `xdot`
- **THEN** the diamond uses fill color `#ffff00` and a filled Bezier path, and the record has two `L` separators in `_draw_` and three `T` operations in `_ldraw_`

### Requirement: PNG drawing

`png` output SHALL draw the elements of the `svg` drawing, in the same order and with the same geometry, colors, stroke widths, dashes, fonts and texts, filled and stroked as SVG fills and strokes them: the nonzero rule, butt caps, and miter joins with a limit of 4.

#### Scenario: Same drawing as the SVG

- **WHEN** a graph with clusters, filled nodes of every supported shape, a dotted edge, an edge with `penwidth=3`, edge labels and a table label is rendered as `png` and as `svg`
- **THEN** the PNG reaches an SSIM (grayscale) of at least 0.95 with the SVG rasterized by the pinned `resvg` at the PNG's size, with the Liberation 2.1.5 fonts as the only fonts

#### Scenario: Dotted edge

- **WHEN** `digraph { a -> b [style=dotted] }` is rendered as `png`
- **THEN** the pixels along the curve of the edge alternate between drawn and not drawn, and those of its arrowhead are drawn without gaps

#### Scenario: Yellow interior

- **WHEN** a node with `shape=diamond, style="rounded,filled", fillcolor=yellow, label=""` is rendered as `png`
- **THEN** its center pixel is opaque RGB (255, 255, 0) and the figure follows the rounded SVG path
