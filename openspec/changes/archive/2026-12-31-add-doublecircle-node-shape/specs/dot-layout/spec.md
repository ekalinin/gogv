## MODIFIED Requirements

### Requirement: Node size and shape

Unless the shape has a specific sizing rule below, a node SHALL be at least `width` wide and `height` high (in inches, defaults 0.75 and 0.5), and SHALL grow to fit its label with margins. The shapes SHALL be drawn as documented by Graphviz:

- `rect`, `box`, `rectangle`: a rectangle
- `box3d`: a rectangle with a depth of 4 points drawn inside it, at its upper right, sized as a rectangle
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
