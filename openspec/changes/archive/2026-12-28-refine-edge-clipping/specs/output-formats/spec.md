## MODIFIED Requirements

### Requirement: Attributed DOT output

`dot` output SHALL be the `canon` output of the graph to which the layout adds its attributes, as the reference adds them:

- the graph and each drawn cluster: `bb`, the box of the drawing or of the cluster as `"llx,lly,urx,ury"`; with a label, `lp`, the label's center, and `lwidth` and `lheight`, its size in inches
- each node: `pos`, its center as `"x,y"`, `width` and `height`, its size in inches, and `xlp`, the center of its `xlabel`
- each record node also has `rects`, a space-separated list of `llx,lly,urx,ury` rectangles in points, one per leaf in label order
- each edge, invisible ones included: `pos`, the attachment `s,x,y` for a tail arrow, then `e,x,y` for a head arrow, followed by the control points of the visible curve. Each marker SHALL appear only for an arrow at that end and SHALL give the attachment before shortening the curve for arrows. The drawing operations give the painted vertices. The edge also has `lp`, `xlp`, `head_lp` and `tail_lp`, the centers of its `label`, `xlabel`, `headlabel` and `taillabel`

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

#### Scenario: Head attachment and visible curve

- **WHEN** `digraph { a -> b }` is rendered as `dot`, `gv`, `xdot`, `json` or `json0`
- **THEN** the edge's `pos` is `e,27,36.104 27,71.697 27,64.407 27,55.726 27,47.536`
- **AND** the painted tip in the drawing operations of `xdot` and `json` is at (27, 37.62)

#### Scenario: Markers follow the arrows

- **WHEN** the edge in `digraph { a -> b }` has `dir=both`
- **THEN** its `pos` begins with `s,27,71.697 e,27,36.104`
- **AND** with `dir=back` only the tail marker remains, and with `dir=none` the value starts with the first curve point
- **AND** with `dir=forward` and `penwidth=3` the head marker remains `e,27,36.104`

#### Scenario: Markers follow label translations

- **WHEN** the input is `digraph { a -> b; label="Root" }`
- **THEN** the edge's `pos` starts with `e,27,60.904 27,96.497`
- **AND** for `digraph { a -> b; a [xlabel="node"] }` it starts with `e,54.214,36.104 54.214,71.697`
