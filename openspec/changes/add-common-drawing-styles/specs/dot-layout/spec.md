## ADDED Requirements

### Requirement: Geometry of styled objects

Invisible nodes and clusters SHALL occupy the same space as their visible counterparts, including labels. Their contents and incident edges SHALL keep their own visibility. A node's explicit pen width SHALL affect clipping at its outline without changing its reported size. Bold alone SHALL change drawing width without moving the edge ends.

#### Scenario: Invisible container and endpoint

- **WHEN** a labeled cluster containing `a -> b` and node b both become invisible
- **THEN** cluster bounds, node positions and edge control points stay unchanged and a and the edge remain visible

#### Scenario: Wide node outlines

- **WHEN** both endpoints of `a -> b` have `penwidth=5` instead of 1
- **THEN** their centers and dimensions stay unchanged and the edge meets each outline about two points farther from the center

#### Scenario: Bold edge and explicit width

- **WHEN** the same edge is drawn with default attributes, with `style=bold`, and with `penwidth=2`
- **THEN** bold keeps the default control points, `penwidth=2` shortens the curve, and both draw the same arrow polygon on a straight edge
