## MODIFIED Requirements

### Requirement: SVG document

`svg` output SHALL be an SVG document with the structure that the reference writes:

- a root `svg` element whose `width` and `height` are whole numbers of points (`width="62pt"`) and whose `viewBox` covers the drawing
- one group for the graph, with the graph name in its `title` and a transform that puts the origin at the bottom left of the drawing plus the pad, so that `y` coordinates are negative
- one group per drawn cluster, of class `cluster`, with the cluster name in its `title`, written before the node groups, a cluster before the clusters nested in it
- one group per drawn node, of class `node`, with the node name in its `title`, whose `id` is the node's `id` attribute, or else `node` followed by the node's place among all nodes, including invisible ones
- one group per drawn edge, of class `edge`, with the edge name (`tail->head`) in its `title`, each end followed by its port as it is written (`tail:port->head`), whose `id` is `edge` followed by the edge's place among the edges in the order they are read, as the reference numbers them
- the node and edge groups in the reference's order: the nodes in node order, each followed by its out-edges in the order of their heads, an edge preceded by its head when the head is not written yet; an invisible edge leaves only its comment, and keeps its place in the numbering
- for a node with a `tooltip`, its outline and its label, but not its `xlabel`, within a group whose `id` is `a_` followed by the node group's `id`, around an `a` element whose `xlink:title` is the tooltip; for an edge with a `tooltip`, its curve and arrowheads likewise, and for an edge with a `labeltooltip`, its `label` within a group whose `id` is `a_` followed by the edge group's `id` and `-label`
- coordinates written with at most two decimals
- text escaped for XML as the reference escapes it

#### Scenario: Groups that gopuml reads

- **WHEN** `digraph { a -> b }` is rendered as `svg`
- **THEN** the document has a node group titled `a`, a node group titled `b` and an edge group titled `a->b` (escaped as the reference escapes it), and its `svg` element has `width` and `height` in whole points

#### Scenario: Cluster groups

- **WHEN** `digraph { subgraph cluster_a { subgraph cluster_b { a } } }` is rendered as `svg`
- **THEN** the document has a cluster group titled `cluster_a`, then a cluster group titled `cluster_b`, both before the node group titled `a`

#### Scenario: Edge title with a port

- **WHEN** `digraph { a [shape=rect]; a:P -> b }` is rendered as `svg`
- **THEN** the edge group is titled `a:P->b`, escaped as the reference escapes it

#### Scenario: Tooltips and ids that pprof uses

- **WHEN** a node `N1_0` has `id="N1_0", tooltip="10ms"` and an edge `N1 -> N1_0` has `tooltip="10ms", labeltooltip="10ms", label=" 10ms"`, rendered as `svg`
- **THEN** the node group has `id="N1_0"` and holds a group `a_N1_0` whose `a` element has `xlink:title="10ms"` around the outline and the label; the edge group holds a group `a_edgeN` around its curve and arrowhead and a group `a_edgeN-label` around its label, both with `xlink:title="10ms"`

#### Scenario: Edge groups in edge order

- **WHEN** `digraph { a -> c; b -> a; a -> b }` is rendered as `svg`
- **THEN** the edge groups of `a->c`, `b->a` and `a->b` have the ids `edge1`, `edge2` and `edge3`, and the groups come in the order `a`, `c`, `a->c`, `b`, `a->b`, `b->a`

#### Scenario: Invisible node and cluster

- **WHEN** a cluster and its first node have `style=invis`
- **THEN** the cluster group keeps its title but no drawing, the first node leaves its comment, and the next visible node keeps its original number

### Requirement: SVG drawing

Node outlines SHALL be `polygon` elements for polygonal shapes, `ellipse` elements for `ellipse`, `circle` and `point`, and `path` elements of cubic Bezier segments for rounded rectangles, records with rounded outlines and rounded diamonds. A record SHALL draw each field's text separately, with `polyline` elements for its separators. A node with `style=filled` SHALL fill its outline with its `fillcolor`, or else its `color`, or else `lightgrey`, and a filled `plaintext` node SHALL be a filled `polygon` without a stroke; a `box3d` node SHALL be a `polygon` and three `polyline` elements for its depth. Cluster boxes SHALL be `polygon` elements with no fill unless `filled` is set. A filled cluster SHALL use its `fillcolor`, else its explicit `color`, else `lightgrey`. Edges SHALL be `path` elements whose `d` attribute is a move followed by cubic Bezier segments (`M x,y C ...`), and arrowheads SHALL be `polygon` elements; an edge with `style=dotted` SHALL have `stroke-dasharray="1,5"` on its curve and not on its arrowheads, and an edge with a `penwidth` other than 1 SHALL have it as the `stroke-width` of its curve and of its arrowheads. Labels SHALL be `text` elements, one per line, with the font family, the font size and the color of the label. The labels of an edge (`label`, `xlabel`, `headlabel`, `taillabel`) SHALL be in the edge's group, after its arrowheads, and the `xlabel` of a node in the node's group, after its label. A table label SHALL be drawn as the reference draws it: a `polygon` over the table filled with its `BGCOLOR` and without a stroke, when it has one, and a `polygon` for the border of the table, when its border is not 0; then, for each cell in order, a filled `polygon` for its `BGCOLOR` and a `polygon` for its border, likewise. Borders SHALL be in the `COLOR` of the cell or the table, or else in the color of the outline of the object that holds the label; a border wider than 1 point SHALL have a `stroke-width` and be drawn half its width inside its box. A color given as `#RRGGBB` SHALL be written in lower case in the `stroke` and `fill` attributes, and the default color SHALL be black.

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

## ADDED Requirements

### Requirement: Stroke styles in drawings

A bold stroke SHALL be two points wide unless a nonnegative `penwidth` is set. The last explicit solid, dashed or dotted style SHALL determine the line pattern. SVG and PNG SHALL use five points on and two off for dashes and one on and five off for dots. Arrowheads SHALL keep the edge width and a solid outline. Point nodes SHALL use a solid stroke with the explicit width or one point.

#### Scenario: Ordered strokes

- **WHEN** a node has `style="dashed,solid,bold"` and `penwidth=0.5`
- **THEN** SVG shows a solid half-point outline and the xdot and JSON operations set the width before the dashed and solid styles in that order

#### Scenario: Dashed curve with a bold arrow

- **WHEN** an edge has `style="bold,dashed"`
- **THEN** the curve has dashes of five points and gaps of two points and both it and the solid arrow outline are two points wide

#### Scenario: Invisible drawings

- **WHEN** a labeled node or a labeled cluster has `style=invis`
- **THEN** the object and label paint no pixels and have no drawing operations in xdot or JSON, while the node remains in plain output
