## ADDED Requirements

### Requirement: Double circle output

A `doublecircle` node SHALL report its outer diameter as both dimensions in layout output and retain its shape name. Its drawing SHALL put the inner circle first, then the outer circle, then the label. Both circles SHALL use the same stroke. Only the inner circle SHALL receive a fill when the node is filled.

#### Scenario: Outer size and original attributes

- **WHEN** `digraph { a [shape=doublecircle label="" width=1] }` is rendered
- **THEN** `plain` and `plain-ext` report `doublecircle` and dimensions of 1.1111 by 1.1111 inches, and attributed DOT and layout JSON report the same dimensions
- **AND** graph-only formats keep the input width of 1

#### Scenario: Empty rings

- **WHEN** a visible `doublecircle` node has no fill
- **THEN** the three xdot versions and drawing JSON use the operation sequence `c e c e` for the default stroke

#### Scenario: Dashed rings

- **WHEN** a `doublecircle` node has `style="dashed,filled" penwidth=3 color=red fillcolor=yellow`
- **THEN** xdot and drawing JSON give the outline operations in the order `S S c C E S c e`
- **AND** the first style sets the width to 3, the next two style operations set dashes, both pens are red and only the inner disk is yellow

#### Scenario: Gap between the rings in PNG

- **WHEN** a `doublecircle` node with an empty label, `style=filled color=red fillcolor=yellow` and the default pen width is rendered as PNG on white
- **THEN** its center is yellow, both outlines are red and the middle of the gap remains white

## MODIFIED Requirements

### Requirement: SVG drawing

Node outlines SHALL be `polygon` elements for polygonal shapes, `ellipse` elements for `ellipse`, `circle` and `point`, two concentric `ellipse` elements for `doublecircle`, and `path` elements of cubic Bezier segments for rounded rectangles, records with rounded outlines and rounded diamonds. A record SHALL draw each field's text separately, with `polyline` elements for its separators. A node with `style=filled` SHALL fill its outline with its `fillcolor`, or else its `color`, or else `lightgrey`, and a filled `plaintext`, `none` or `plain` node SHALL have a stroke-free background, a `polygon` for square corners or a cubic `path` for rounded corners. A `box3d` node SHALL be a `polygon` and three `polyline` elements for its depth. Cluster boxes SHALL be `polygon` elements with no fill unless `filled` is set. A filled cluster SHALL use its `fillcolor`, else its explicit `color`, else `lightgrey`. Edges SHALL be `path` elements whose `d` attribute is a move followed by cubic Bezier segments (`M x,y C ...`), and arrowheads SHALL be `polygon` elements; an edge with `style=dotted` SHALL have `stroke-dasharray="1,5"` on its curve and not on its arrowheads, and an edge with a `penwidth` other than 1 SHALL have it as the `stroke-width` of its curve and of its arrowheads. Labels SHALL be `text` elements, one per line, with the font family, the font size and the color of the label. The labels of an edge (`label`, `xlabel`, `headlabel`, `taillabel`) SHALL be in the edge's group, after its arrowheads, and the `xlabel` of a node in the node's group, after its label. A table label SHALL be drawn as the reference draws it: a `polygon` over the table filled with its `BGCOLOR` and without a stroke, when it has one, and a `polygon` for the border of the table, when its border is not 0; then, for each cell in order, a filled `polygon` for its `BGCOLOR` and a `polygon` for its border, likewise. Borders SHALL be in the `COLOR` of the cell or the table, or else in the color of the outline of the object that holds the label; a border wider than 1 point SHALL have a `stroke-width` and be drawn half its width inside its box. A color given as `#RRGGBB` SHALL be written in lower case in the `stroke` and `fill` attributes, and the default color SHALL be black.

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

#### Scenario: Filled clusters

- **WHEN** three filled clusters have no colors, only `color=red`, and both `color=blue` and `fillcolor=yellow`
- **THEN** their fills are lightgrey, red and yellow respectively and their strokes are black, red and blue

#### Scenario: Borderless labels and backgrounds

- **WHEN** three `plain` nodes labeled `A` have the default style, `filled` and `"rounded,filled"` respectively
- **THEN** their SVG groups draw the text alone, a stroke-free polygon followed by text, and a stroke-free cubic path followed by text
- **AND** `none` and `plaintext` use the same elements at their own sizes

#### Scenario: Empty plain node in SVG

- **WHEN** `digraph { a [shape=plain label=""] }` is rendered as SVG
- **THEN** the viewport is 8 by 8 points and the node group contains its title with no label or outline drawing

#### Scenario: Two rings and one label

- **WHEN** `digraph { a [shape=doublecircle label=A style=filled color=red fillcolor=yellow] }` is rendered as `svg` or `svg_inline`
- **THEN** the node has two concentric circles drawn as red-stroked ellipses with radii 18.01 and 22.01 points to SVG precision, followed by one text element for `A`
- **AND** the first ellipse has `fill="yellow"` and the second has `fill="none"`
