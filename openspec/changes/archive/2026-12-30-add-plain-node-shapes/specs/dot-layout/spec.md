## MODIFIED Requirements

### Requirement: Node size and shape

Except for `shape=plain`, a node SHALL be at least `width` wide and `height` high (in inches, defaults 0.75 and 0.5), and SHALL grow to fit its label with margins. The shapes SHALL be drawn as documented by Graphviz:

- `rect`, `box`, `rectangle`: a rectangle
- `box3d`: a rectangle with a depth of 4 points drawn inside it, at its upper right, sized as a rectangle
- `ellipse`, `oval`: an ellipse
- `circle`: a circle, as wide as it is high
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

### Requirement: Geometry of styled objects

Invisible nodes and clusters SHALL occupy the same space as their visible counterparts, including labels. Their contents and incident edges SHALL keep their own visibility. For a node with an outline, explicit pen width SHALL affect clipping without changing its reported size. For `plain`, `none` and `plaintext`, edges SHALL clip to the node rectangle without stroke expansion or to the selected port. Bold alone SHALL change drawing width without moving the edge ends.

#### Scenario: Invisible container and endpoint

- **WHEN** a labeled cluster containing `a -> b` and node b both become invisible
- **THEN** cluster bounds, node positions and edge control points stay unchanged and a and the edge remain visible

#### Scenario: Wide node outlines

- **WHEN** both endpoints of `a -> b` have `penwidth=5` instead of 1
- **THEN** their centers and dimensions stay unchanged and the edge meets each outline about two points farther from the center

#### Scenario: Bold edge and explicit width

- **WHEN** the same edge is drawn with default attributes, with `style=bold`, and with `penwidth=2`
- **THEN** bold keeps the default control points, `penwidth=2` shortens the curve, and both draw the same arrow polygon on a straight edge

#### Scenario: No stroke allowance for a borderless node

- **WHEN** the graph is `digraph { rankdir=LR; a [shape=plain label="A"]; a -> b [arrowhead=none] }` and the pen width of `a` changes from 1 to 6
- **THEN** the first edge point stays at about 0.13874 inches on the x axis
- **AND** with `shape=none` or `shape=plaintext` it stays at about 0.74899 inches, including with a filled background

#### Scenario: A named cell on a plain node

- **WHEN** a `plain` node in TB has a borderless table with no padding or spacing, a fixed 40 by 20 point left cell and a fixed 60 by 30 point right cell with `PORT="r"`, and the edge is `a:r -> b [arrowhead=none]`
- **THEN** the node is 100 by 30 points and the edge starts at the bottom of the right cell, 20 points right of the node center
- **AND** the same edge without a port starts on the vertical center line of the node
