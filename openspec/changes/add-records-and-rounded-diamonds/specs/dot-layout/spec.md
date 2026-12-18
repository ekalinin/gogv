## MODIFIED Requirements

### Requirement: Node size and shape

A node SHALL be at least `width` wide and `height` high (in inches, defaults 0.75 and 0.5), and SHALL grow to fit its label with margins. The shapes SHALL be drawn as documented by Graphviz:

- `rect`, `box`, `rectangle`: a rectangle
- `box3d`: a rectangle with a depth of 4 points drawn inside it, at its upper right, sized as a rectangle
- `ellipse`, `oval`: an ellipse
- `circle`: a circle, as wide as it is high
- `diamond`, `hexagon`, `octagon`: the regular polygons of the documentation
- `record`: a rectangle subdivided into fields
- `point`: a small filled circle, sized only by `width` and `height`, without its label
- `plaintext`: the label without an outline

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

## ADDED Requirements

### Requirement: Record geometry

A record SHALL arrange its outer fields left to right for `rankdir=TB` and top to bottom for `rankdir=LR`. Each nested group SHALL switch direction. Fields SHALL fit their text with margins and share the available space along the group's axis. The outer box SHALL honor node size minima. Each separator SHALL span its own group, with only the outer outline rounded for `style=rounded`.

#### Scenario: Vertical stack

- **WHEN** a node has `shape=record, label="{ a | b | c }"` with default sizes
- **THEN** the node measures 54 by 75.4 points, with three stacked fields in order and two horizontal separators

#### Scenario: Nested middle field

- **WHEN** a node has `shape=record, label="left|{top|bottom}|right"`
- **THEN** the middle column has two fields, and the horizontal separator stops at its two borders

#### Scenario: Left to right graph

- **WHEN** the graph has `rankdir=LR` and a record with `label="{ a | b | c }"`
- **THEN** the fields appear from left to right as `a`, `b`, `c` with two vertical separators
