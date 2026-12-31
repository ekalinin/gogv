## MODIFIED Requirements

### Requirement: Node size and shape

Unless the shape has a specific sizing rule below, a node SHALL be at least `width` wide and `height` high (in inches, defaults 0.75 and 0.5), and SHALL grow to fit its label with margins. The shapes SHALL be drawn as documented by Graphviz:

- `rect`, `box`, `rectangle`: a rectangle
- `box3d`: a rectangle with a depth of 4 points drawn inside it, at its upper right, sized as a rectangle
- `note`, `folder` and `component` use the size, label placement and layout bounds of `box`. The fold and tabs SHALL keep their orientation for every `rankdir` and SHALL leave these bounds unchanged
- `ellipse`, `oval`: an ellipse
- `circle` uses a single diameter large enough for the label with margins. Its minimum is the smaller default dimension when neither dimension is set, the given dimension when only one is set, and the larger of the two when both are set
- `doublecircle` uses the same inner circle as `circle` with identical attributes. The outer radius SHALL be four points larger. The outer diameter determines node size and spacing. Ordinary edges SHALL clip at the outer circle with the usual allowance for the stroke
- `diamond`, `hexagon`, `octagon`: the regular polygons of the documentation
- `record`: a rectangle subdivided into fields
- `point`: a small filled circle, sized only by `width` and `height`, without its label
- `plaintext` and `none` draw the label without an outline and use the size minima and margins of a rectangle
- `plain` has no outline and SHALL take the measured width and height of its label without node margins or minima, even with explicit `width` or `height`

With `style=rounded`, a `rect`, `box`, `rectangle` or `record` node SHALL have rounded corners whose radius is a third of its smaller side, at most 12 points. A rounded `diamond` SHALL retain its width and height, with its corners rounded along the sloping sides.

#### Scenario: Label wider than the node

- **WHEN** a node has `label="a fairly long label"` and the default `width`
- **THEN** the node is wider than 0.75 inches and its label fits inside its outline

#### Scenario: Node without a label

- **WHEN** a node has `shape=rect, label="", width=2, height=1`
- **THEN** the node is a rectangle 144 points wide and 72 points high

#### Scenario: Rounded rectangle

- **WHEN** a node has `shape=rect, style=rounded, label="", width=1, height=0.5`
- **THEN** its outline is a 72 by 36 points rectangle whose corners are rounded with a radius of 12 points

#### Scenario: Point

- **WHEN** a node has `shape=point, label="x"`
- **THEN** the node is drawn as a filled circle and the text `x` is not drawn

#### Scenario: Box with depth

- **WHEN** a node has `shape=box3d, label="", width=2, height=1`
- **THEN** the node is 144 points wide and 72 points high, and its front face is 140 by 68 points, at its lower left

#### Scenario: Rounded diamond

- **WHEN** a node has `shape=diamond, label="", width=1, height=0.5, style=rounded`
- **THEN** its layout box remains 72 by 36 points and its outline rounds all four corners with cubic curves

#### Scenario: Explicit size on borderless text

- **WHEN** three nodes with `label="A", width=2, height=1` have shapes `plain`, `none` and `plaintext` in the default font
- **THEN** the `plain` node measures 0.14042 by 0.23333 inches to the precision of plain output, and the other two measure 2 by 1 inches

#### Scenario: Two lines without node margins

- **WHEN** the label is `"A\nB"` in the default font
- **THEN** the `plain` node is 33.6 points high and the `none` and `plaintext` nodes with default sizes are 41.6 points high

#### Scenario: Empty plain label

- **WHEN** the input is `digraph { a [shape=plain label=""] }`
- **THEN** the node remains in the graph at the origin with zero width and height and the layout bounding box is `0,0,0,0`

#### Scenario: Plain node sized by a table

- **WHEN** a `plain` node with `width=2 height=1` contains an HTML table with one fixed 18 by 11 point cell, zero borders, zero spacing and zero padding
- **THEN** the node is 18 by 11 points, and the same table in a `none` node with those dimensions occupies a node of 144 by 72 points

#### Scenario: Double circle around an empty label

- **WHEN** `digraph { node [label=""]; a [shape=doublecircle]; b [shape=circle] }` is laid out
- **THEN** the diameters of `a` and `b` are 44 and 36 points respectively

#### Scenario: Explicit dimensions set the inner minimum

- **WHEN** a `doublecircle` node with an empty label has only `height=0.25`
- **THEN** the outer diameter is 26 points
- **AND** with both `width=1` and `height=0.75` the outer diameter is 80 points

#### Scenario: Label determines the inner circle

- **WHEN** nodes of shapes `circle` and `doublecircle` use the default font, default dimensions and `label="A\nB"`
- **THEN** their diameters in plain output are 0.8171 and 0.92821 inches respectively

#### Scenario: Edges attach to the outer circle

- **WHEN** `digraph { rankdir=LR; node [shape=doublecircle label=""]; a -> b [arrowhead=none] }` is rendered as `plain`
- **THEN** the first and last x coordinates of the edge are about 0.61547 and 1.1071 inches
- **AND** setting `penwidth=6` on both nodes moves them to about 0.65037 and 1.0701 inches with the same node centers and sizes

#### Scenario: A note, a folder and a component in a chain

- **WHEN** the input is `digraph { a [shape=note label=A]; b [shape=folder label=A]; c [shape=component label=A]; a -> b -> c }`
- **THEN** each node measures 54 by 36 points and the graph measures 54 by 180 points before padding

#### Scenario: A table determines the size

- **WHEN** the label of a `note`, `folder` or `component` is `<<TABLE BORDER="0" CELLBORDER="0" CELLSPACING="0" CELLPADDING="0"><TR><TD FIXEDSIZE="TRUE" WIDTH="72" HEIGHT="30"></TD></TR></TABLE>>`
- **THEN** the node measures 88 by 38 points, with the label centered as in a box

### Requirement: Edge routing

With `splines=spline` (the default), edges SHALL be smooth curves made of cubic Bezier segments. With `splines=polyline`, edges SHALL be made of straight segments. Before shortening for arrows, edges SHALL attach at the stroked outlines of their nodes or at their ports, within the clipping tolerance of the reference. For `note`, `folder` and `component`, the stroked outline for clipping SHALL be the underlying rectangle, regardless of the fold or tabs. Edges SHALL be routed around nodes other than their own, and edges between the same two nodes SHALL be drawn as distinct curves. An edge from a node to itself SHALL be drawn as a loop beside the node. An edge between two nodes of the same rank SHALL be drawn between them; when they are not neighbors, it SHALL pass the intervening nodes on the side facing the first rank, with the clearance of the reference curve, and the drawing's box SHALL include it. As section 5.1.1 of Gansner et al. describes, the shorter edges SHALL be routed first, and an edge routed SHALL keep those routed after it clear of its curve rather than of its virtual nodes.

#### Scenario: Edge avoids a node

- **WHEN** the graph is `digraph { a -> b -> c; a -> c }`
- **THEN** the edge `a -> c` does not pass through `b`

#### Scenario: Two edges between the same nodes

- **WHEN** the graph is `digraph { a -> b; a -> b }`
- **THEN** the two edges are drawn as two different curves

#### Scenario: Self loop

- **WHEN** the graph is `digraph { a -> a }`
- **THEN** the edge is a loop that starts and ends on the outline of `a`

#### Scenario: Polyline

- **WHEN** the graph has `splines=polyline`
- **THEN** every edge is made of straight segments

#### Scenario: Label clear of an edge routed before

- **WHEN** the graph is `digraph { l -> m; x -> r; x -> l [label="LLLLLL"] }`
- **THEN** the center of the label lies 28 points right of the center of `l`, within 2 points, as the reference puts it

#### Scenario: Flat edge over a node

- **WHEN** the graph is `digraph { a -> c [minlen=0]; b -> c [minlen=0] }`
- **THEN** the curve of `a -> c` goes over `b`, and the drawing is 60 points high, within 2%, where its nodes are 36 points high

#### Scenario: Flat edge past an intervening node

- **WHEN** the input has `{rank=same; a; b; c} a -> b; b -> c; a -> c`
- **THEN** the curve from `a` to `c` clears `b` above it in TB, below it in BT, to its left in LR and to its right in RL

#### Scenario: Straight edge without an arrow

- **WHEN** the input is `digraph { a -> b [arrowhead=none] }` with default ellipses or with `node [shape=box]`
- **THEN** all four points of the cubic have x = 27 and their y coordinates are 71.697, 60.846, 46.917 and 36.104 points, within 0.01 points

#### Scenario: Changing the rank gap

- **WHEN** the same edge between ellipses has `ranksep=0.75` on the graph
- **THEN** the curve runs from y = 89.614 to y = 36.35, and with `ranksep=1` it runs from y = 107.97 to y = 36.341, within 0.01 points

#### Scenario: Thick node strokes

- **WHEN** the input is `digraph { node [penwidth=5]; a -> b [dir=none] }`
- **THEN** the curve runs from y = 69.501 to y = 38.394, within 0.01 points

#### Scenario: Box, diamond and record

- **WHEN** the input is the `documentation-styles` conformance case
- **THEN** the first curve runs from y = 183.1 to y = 158.94 and the second from y = 111.1 to y = 86.714, within 0.01 points
- **AND** the drawing retains its box of 97.967 by 219.4 points, within 0.01 points

#### Scenario: Edges through the folded corner and the folder tab

- **WHEN** `digraph { rankdir=BT; a [shape=note label=A]; a -> {b c d e} [arrowhead=none] }` is rendered with `a` shaped first as a `note` and then as a `folder`
- **THEN** the four curves start at the same points as with `shape=box`, including the two edges on the right
- **AND** the same comparison holds with `penwidth=6` on `a`

#### Scenario: Edges through the component tabs

- **WHEN** the input is `digraph {rankdir=RL; nodesep=0.625; a [shape=component label=A]; a -> {b c} [arrowhead=none] }`
- **THEN** both curves start at the left edge of the stroked rectangle as with `shape=box`, even where the tabs extend beyond it
