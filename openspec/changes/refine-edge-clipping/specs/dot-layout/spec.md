## MODIFIED Requirements

### Requirement: Edge routing

With `splines=spline` (the default), edges SHALL be smooth curves made of cubic Bezier segments. With `splines=polyline`, edges SHALL be made of straight segments. Before shortening for arrows, edges SHALL attach at the stroked outlines of their nodes or at their ports, within the clipping tolerance of the reference. Edges SHALL be routed around nodes other than their own, and edges between the same two nodes SHALL be drawn as distinct curves. An edge from a node to itself SHALL be drawn as a loop beside the node. An edge between two nodes of the same rank SHALL be drawn between them; when they are not neighbors, it SHALL pass the intervening nodes on the side facing the first rank, with the clearance of the reference curve, and the drawing's box SHALL include it. As section 5.1.1 of Gansner et al. describes, the shorter edges SHALL be routed first, and an edge routed SHALL keep those routed after it clear of its curve rather than of its virtual nodes.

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

### Requirement: Arrowheads

`dir` SHALL decide which ends get an arrowhead: `forward` (the default in a directed graph) the head, `back` the tail, `both` both and `none` neither. `arrowhead` and `arrowtail` SHALL select the shape at each end: `normal` (the default) a filled triangle, `empty` an outlined triangle, `none` no arrowhead. `arrowsize` (default 1) SHALL scale the arrowheads. The visible curve SHALL stop near the base of each arrow as in the reference. The arrow SHALL keep its size and position relative to the attachment even when the gap is too short to fit both arrows. With a `penwidth` wider than 1 point, the arrowhead SHALL stop short of its node so that its stroked tip touches the node, and an arrowhead of a `penwidth` wider than 4 points SHALL be wider by the ratio of the `penwidth` to 4, as the reference draws them.

#### Scenario: Arrow at the tail

- **WHEN** an edge `a -> b` has `dir=back`
- **THEN** the arrowhead is at `a` and there is none at `b`

#### Scenario: Empty arrowhead

- **WHEN** an edge has `arrowhead=empty`
- **THEN** its arrowhead is an outlined triangle

#### Scenario: Wider pen

- **WHEN** an edge `a -> b` has `penwidth=3`
- **THEN** the tip of its arrowhead is 3 points further from `b` than with `penwidth=1`, and the arrowhead keeps its size

#### Scenario: Normal arrow and visible curve

- **WHEN** the input is `digraph { a -> b }`
- **THEN** the visible curve ends at y = 47.536, the triangle base is at y = 47.62 and its tip is at y = 37.62, within 0.01 points

#### Scenario: Arrows at both ends

- **WHEN** the input is `digraph { a -> b [dir=both] }`
- **THEN** the four y coordinates of the visible cubic are 60.24, 56.012, 51.659 and 47.438, within 0.01 points
- **AND** with `rankdir=RL` the four x coordinates are 78.179, 74.045, 69.837 and 65.705, within 0.01 points

#### Scenario: Two large arrows on a short edge

- **WHEN** the input is `digraph { a -> b [dir=both, arrowsize=4] }`
- **THEN** both triangles are drawn and a short cubic remains from y = 36.358 to y = 36.231, within 0.01 points

### Requirement: Node ports

When a cell has both exposed and blocked sides, an edge between ranks SHALL attach one point outside the chosen exposed side, in line with the center of the cell. At an interior cell or a cell with all four sides exposed, the curve SHALL be clipped to the cell box. A flat edge SHALL leave or reach the box of the port's cell, aimed at the cell's center. A flat edge between neighbors SHALL go straight from one port to the other. The length of an edge in the x positioning SHALL include the offsets of its ports from the centers of their nodes along the rank, as section 4 of Gansner et al. describes, so that, when nothing else pulls, the node at the other end lies in line with the port. The order of the nodes within a rank SHALL follow the order of the ports that their edges attach to. In LR and RL the offset along the rank is the port's vertical offset. The positions of the cells within the node SHALL stay fixed when the rank direction reverses on the same axis.

#### Scenario: Node in line with a port

- **WHEN** a node `a` has `shape=plaintext, label=<<TABLE BORDER="0" CELLBORDER="0" CELLSPACING="0" CELLPADDING="0"><TR><TD FIXEDSIZE="TRUE" WIDTH="40" HEIGHT="20" PORT="l"></TD><TD FIXEDSIZE="TRUE" WIDTH="60" HEIGHT="30" PORT="r"></TD></TR></TABLE>>` and the graph has `a:r -> b`
- **THEN** `b` lies 20 points right of the center of `a`, under the center of the cell `r`, and the edge starts one point below that cell

#### Scenario: Flat edge between ports

- **WHEN** nodes `a` and `b` have `shape=plaintext` and the same label, a table without borders, spacing or padding of three rows of three empty cells, whose middle cell is a fixed 40 by 20 points cell with `PORT="h"`, and the graph has `a:h -> b:h [minlen=0]`
- **THEN** `a` and `b` are neighbors of one rank, and the edge goes straight from the right side of the cell `h` of `a` to the left side of the cell `h` of `b`

#### Scenario: Order of the ports

- **WHEN** the graph has the node `a` of the "Node in line with a port" scenario and the edges `a:r -> b` and `a:l -> c`
- **THEN** `c` lies left of `b`

#### Scenario: Right cell with bottom-to-top flow

- **WHEN** the graph uses `rankdir=BT` and the two side-by-side cells of the node in the "Node in line with a port" scenario, with `a:r -> b`
- **THEN** `b` lies above `a`, 20 points to the right of its center, and the edge starts one point above the right cell

#### Scenario: Bottom cell with right-to-left flow

- **WHEN** in RL, `a` has a plaintext table with no borders, spacing or padding, two fixed cells 40 points wide stacked vertically, 20 and 30 points high in that order, and the bottom cell has `PORT="b"`
- **THEN** with `a:b -> b`, node `b` is to the left of `a` and 10 points below its center. The edge starts one point to the left of the bottom cell. With `b -> a:b [arrowhead=none]` it ends one point to the right of that cell

#### Scenario: Direct route blocked by another cell

- **WHEN** the stacked table above has `a:b -> b` in BT, or the side-by-side table has `a:r -> b` in RL
- **THEN** the edge leaves the right side of the bottom cell in BT and the bottom of the right cell in RL, clear of the adjacent cell

#### Scenario: Exposed cell with no arrow

- **WHEN** the graph of "Node in line with a port" has `a:r -> b [arrowhead=none]`
- **THEN** all four points have x = 78 and their y coordinates are 75, 61.972, 47.24 and 36.156, within 0.01 points
- **AND** with `rankdir=BT` and the reversed edge `b -> a:r [arrowhead=none]` those points occur in reverse order

#### Scenario: Port in a table with a single cell

- **WHEN** a plaintext node `a` has a table without borders, spacing or padding, with one fixed 40 by 28 point cell named `p`, and the edge is `a:p -> b [dir=none]`
- **THEN** the curve runs from y = 76.161 to y = 36.242 at x = 28, within 0.01 points
