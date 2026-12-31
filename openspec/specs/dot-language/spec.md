# dot-language Specification

## Purpose

Reads graphs written in the Graphviz DOT language, so that the layout, the outputs and `canon` see the same graph structure, attributes and labels as the reference `dot`.

## Requirements

### Requirement: DOT grammar

The system SHALL parse the whole DOT grammar as documented by Graphviz ("The DOT Language"):

- `graph`, `digraph` and `strict` graphs
- node, edge, attribute and `ID = ID` statements
- named and anonymous subgraphs
- edge chains whose operands are nodes or subgraphs
- node IDs with a port name and a compass point
- IDs written as identifiers, numerals, double-quoted strings and HTML strings
- `+` concatenation of double-quoted strings and backslash-newline continuation inside them
- C and C++ comments, and `#` with the rest of its line

Keywords SHALL be case-insensitive. An input with several graphs SHALL yield those graphs in input order. As the reference does, the rest of the line after the closing brace of a graph SHALL be ignored, and line numbers SHALL start again from 1 on the next line.

#### Scenario: Edge chain with a subgraph operand

- **WHEN** the input is `digraph { a -> { b c } -> d }`
- **THEN** the graph has the edges `a -> b`, `a -> c`, `b -> d` and `c -> d`

#### Scenario: Concatenated string

- **WHEN** a node has `label="Hel" + "lo"`
- **THEN** its label is `Hello`

#### Scenario: HTML string

- **WHEN** a node has `label=<<TABLE><TR><TD>x</TD></TR></TABLE>>`
- **THEN** the label is an HTML string, and `canon` writes it between `<` and `>`

#### Scenario: Two graphs in one input

- **WHEN** the input is `digraph A { a }` on one line and `digraph B { b }` on the next
- **THEN** the system yields graph `A`, then graph `B`

#### Scenario: Text after a graph on its line

- **WHEN** the input is `digraph A { a } digraph B { b }` on one line
- **THEN** the system yields graph `A` only

### Requirement: Attribute defaults and scope

`graph`, `node` and `edge` attribute statements SHALL set defaults for the objects created after them in the same graph or subgraph and in its subgraphs, as documented by Graphviz. Attributes given on an object SHALL override those defaults. A subgraph SHALL receive the graph attributes of its parent at the time of its definition, as documented by Graphviz.

#### Scenario: Node default inside a subgraph

- **WHEN** the input is `digraph { node [shape=rect]; a; subgraph s { node [shape=circle]; b } c }`
- **THEN** `a` and `c` have `shape=rect` and `b` has `shape=circle`

#### Scenario: Graph label received by a cluster

- **WHEN** the input is `digraph { label="G"; subgraph cluster_a { a } }`
- **THEN** `cluster_a` has the label `G`

### Requirement: Strict graphs

In a `strict` graph, the system SHALL keep at most one edge with a given tail and head (one edge per pair of nodes in an undirected graph). A later edge statement with the same two nodes SHALL apply its attributes to the existing edge, as documented by Graphviz.

#### Scenario: Repeated edge in a strict graph

- **WHEN** the input is `strict digraph { a -> b [color="#ff0000"]; a -> b [minlen=2] }`
- **THEN** the graph has one edge `a -> b`, with `color="#ff0000"` and `minlen=2`

### Requirement: Syntax errors

On a syntax error, the system SHALL report it in the reference's wording: the line and the token near which the error was found (`syntax error in line N near 'TOKEN'`), the line alone when the input ends too early (`syntax error in line N`), and the start of an unterminated quoted or HTML string. It SHALL produce no output for the graph that contains the error.

#### Scenario: Edge without a head

- **WHEN** the input is `digraph { a -> }`
- **THEN** the system reports `syntax error in line 1 near '}'` and produces no output

### Requirement: Plain-text labels

The `label` of nodes, edges, graphs and clusters, the `xlabel` of nodes and edges, and the `headlabel` and `taillabel` of edges SHALL be plain text unless they are HTML strings. In a plain-text label:

- `\N` SHALL be replaced by the node name, `\G` by the graph name, `\E` by the edge name, `\T` by the tail name, `\H` by the head name and `\L` by the object's label, as documented by Graphviz for escape strings
- `\n`, `\l` and `\r` SHALL end a line that is centered, left-justified and right-justified respectively, and the text after the last of them SHALL form a centered line when it is not empty

The default label of a node SHALL be `\N`.

#### Scenario: Default node label

- **WHEN** node `a` has no `label`
- **THEN** its label is `a`

#### Scenario: Escapes

- **WHEN** graph `G` has a node `a` with `label="\N in \G"`
- **THEN** the label of `a` is `a in G`

#### Scenario: Line breaks

- **WHEN** a node has `label="left\lright\rcenter\n"`
- **THEN** the label has three lines: `left` left-justified, `right` right-justified and `center` centered

#### Scenario: Escapes in an edge label

- **WHEN** an edge `a -> b` has `label="\T to \H"`
- **THEN** its label is `a to b`

### Requirement: Supported attributes

The system SHALL act on the following attributes and values:

- graphs and clusters: `label`, `fontname`, `fontsize`, `fontcolor`, `labeljust` (`c`, `l`, `r`)
- graphs: `nodesep`, `ranksep`, `rankdir` (`TB`, `BT`, `LR`, `RL`), `splines` (`spline`, `polyline`), `remincross`, `searchsize`
- clusters: `style` (`solid`, `dashed`, `dotted`, `bold`, `invis`, `filled`), `color`, `fillcolor`, `penwidth`
- subgraphs: `rank` (`same`, `min`, `max`, `source`, `sink`)
- nodes: `label`, `xlabel`, `fontname`, `fontsize`, `fontcolor`, `shape` (`rect` and its synonyms `box` and `rectangle`, `box3d`, `plaintext`, `none`, `plain`, `point`, `ellipse` and its synonym `oval`, `circle`, `doublecircle`, `diamond`, `hexagon`, `octagon`, `record`), `width`, `height`, `color`, `fillcolor`, `penwidth`, `style` (`solid`, `dashed`, `dotted`, `bold`, `invis`, `filled`, and `rounded` except on `hexagon` and `octagon`), `tooltip`, `id`
- edges: `label`, `xlabel`, `headlabel`, `taillabel`, `fontname`, `fontsize`, `fontcolor`, `sametail`, `tailport` and `headport` (the `PORT` of a table cell of the node), `minlen`, `color`, `style` (`solid`, `dashed`, `dotted`, `bold`, `invis`), `penwidth` (a number of points, at least 0), `weight` (a whole number, at least 0), `constraint`, `arrowhead` and `arrowtail` (`none`, `empty`, `normal`), `dir` (`forward`, `back`, `both`, `none`), `arrowsize`, `tooltip`, `labeltooltip`

`style` SHALL also be accepted as a comma-separated list of the values above, such as `filled,rounded`; a list with a value that is not supported is not supported.

DOT color attributes SHALL accept `#rrggbb` in either letter case and the name `yellow` for `#ffff00`.

#### Scenario: Supported attributes give no warning

- **WHEN** the input is `digraph { rankdir=LR; a [shape=diamond, color="#00FF00"]; a -> b [arrowhead=empty, minlen=2] }`
- **THEN** the system lays out the graph without a warning

#### Scenario: Cluster attributes give no warning

- **WHEN** the input is `digraph { subgraph cluster_a { label="A"; labeljust=l; style=solid; color="#FF0000"; a; { rank=source; b } } }`
- **THEN** the system lays out the graph without a warning

#### Scenario: Label attributes give no warning

- **WHEN** the input is `digraph { a [xlabel="X"]; a -> b [label="L", xlabel="X", headlabel="H", taillabel="T", fontname="Helvetica", fontsize=10, fontcolor="#0000FF", sametail=t] }`
- **THEN** the system lays out the graph without a warning

#### Scenario: Port attributes give no warning

- **WHEN** the input is `digraph { a [shape=plaintext, label=<<TABLE><TR><TD PORT="p"></TD></TR></TABLE>>]; a -> b [tailport=p] }`
- **THEN** the system lays out the graph without a warning

#### Scenario: Attributes that pprof writes give no warning

- **WHEN** the input is `digraph { node [style=filled fillcolor="#f8f8f8"]; N1 [label="main" id="node1" shape=box tooltip="main (10ms)" color="#b20e00" fillcolor="#edd7d5"]; N1_0 [label="work:hash" id="N1_0" shape=box3d tooltip="10ms"]; N1 -> N1_0 [label=" 10ms" weight=100 penwidth=2 tooltip="10ms" labeltooltip="10ms"]; N1_0 -> N1 [weight=2 style="dotted"] }`
- **THEN** the system lays out the graph without a warning

#### Scenario: List of styles

- **WHEN** a node has `shape=box, style="filled,rounded"`
- **THEN** the system lays out the graph without a warning, and the node is filled and rounded

#### Scenario: Style that is not supported in a list

- **WHEN** a node `a` has `style="filled,striped"`
- **THEN** the system warns that `style=filled,striped` of node `a` is not supported yet and draws `a` with `style=solid`

#### Scenario: Inherited style and a local style list

- **WHEN** the input is `digraph { node [style=rounded]; a [shape=record, label="{ a | b | c }"]; b [shape=diamond, style="rounded,filled", fillcolor=yellow] }`
- **THEN** both nodes have rounded outlines, the diamond is filled yellow and neither node gives a warning

#### Scenario: Inherited drawing styles

- **WHEN** the input is `digraph { node [style="filled,dashed", penwidth=3]; subgraph cluster_a { style=filled; fillcolor=yellow; a; b [style=bold] } a -> b [style="dashed,bold"] }`
- **THEN** no warning is issued, a inherits the fill and dashes, b replaces the style but keeps the width, and the cluster has a yellow background

#### Scenario: Reverse rank directions are supported

- **WHEN** the input is `digraph { rankdir=BT; a -> b }` or `digraph { graph [rankdir=RL]; a -> b }`
- **THEN** the system accepts the direction without a warning and preserves the value in `canon`

#### Scenario: Unknown rank direction

- **WHEN** the input is `digraph { rankdir=XX; a -> b }`
- **THEN** the system warns that `rankdir=XX` is unsupported, uses `TB` for layout and keeps `rankdir=XX` in `canon`

#### Scenario: Borderless shapes in a node default

- **WHEN** the input is `digraph { node [shape=plain]; a -> b; b [shape=none] }`
- **THEN** the shapes of `a` and `b` are `plain` and `none` with no unsupported-shape warning
- **AND** canonical output keeps the node default and the explicit override

#### Scenario: Borderless shape from the command line

- **WHEN** `dot -Nshape=plain -Tplain` reads `digraph { node [shape=box]; a -> b; b [shape=none] }`
- **THEN** the node lines name `plain` for `a` and `none` for `b`, standard error is empty and the exit status is 0

#### Scenario: Double circle in DOT and command-line defaults

- **WHEN** `digraph { node [shape=doublecircle]; a -> b; b [shape=circle] }` is rendered in `plain`, or `dot -Nshape=doublecircle -Tplain` reads `digraph { a -> b; b [shape=circle] }`
- **THEN** the node lines report `doublecircle` for `a` and `circle` for `b` with no warnings

### Requirement: Graphviz features that are not supported yet

For a feature that Graphviz documents but this system does not support yet, the system SHALL emit a warning and continue as if the feature were absent, using the documented default:

- an attribute of the Graphviz documentation that is not in the supported list, or a supported attribute with a value that is not supported: the attribute takes its default value
- a compass point on a node ID, alone or after a port: the edge attaches to the node itself, or to the port
- a port on a loop: the loop is drawn on the node itself
- an HTML label that is not a table label, or an HTML label of the root graph: the object takes its default label
- an undirected graph: its edges take the documented default `dir=none`
- `style=rounded` on a `hexagon` or `octagon` node: the node is drawn without rounded corners
- a record with a port declaration, an HTML label or malformed field groups: the node uses the ellipse fallback for an unsupported shape
- a `fontname` for which the reference has metrics that this system does not have yet (`DejaVu Sans`, `Verdana`, `Georgia`, `Consolas`, `Calibri`, `Trebuchet MS`, `Open Sans`, compared without regard to case): the text takes the Times metrics

The warning SHALL start with `Warning:`, SHALL name the object and the feature, SHALL say `not supported yet`, and SHALL name the default used when there is one. Attributes that Graphviz does not document SHALL be kept without a warning, as Graphviz keeps them.

#### Scenario: Unsupported shape

- **WHEN** a node `a` has `shape=Mrecord`
- **THEN** the system warns that `shape=Mrecord` of node `a` is not supported yet and draws `a` as an `ellipse`

#### Scenario: Cluster before its slice

- **WHEN** the graph has `subgraph cluster_x { label=<<TABLE><TR><TD>x</TD></TR></TABLE>>; a }`
- **THEN** the system warns that HTML labels are not supported yet and draws `cluster_x` without a label

#### Scenario: Unsupported cluster style

- **WHEN** `subgraph cluster_x { style=rounded; a }` is in the graph
- **THEN** the system warns that `style=rounded` of `cluster_x` is not supported yet and draws `cluster_x` with `style=solid`

#### Scenario: Font without metrics yet

- **WHEN** a node `a` has `fontname="Verdana"`
- **THEN** the system warns that `fontname=Verdana` of node `a` is not supported yet and measures its label with the Times metrics

#### Scenario: Attribute unknown to Graphviz

- **WHEN** a node has `foo=bar`
- **THEN** the system emits no warning, and `canon` keeps `foo=bar`

#### Scenario: Head label angle

- **WHEN** an edge `a -> b` has `headlabel="H"` and `labelangle=30`
- **THEN** the system warns that `labelangle=30` of edge `a->b` is not supported yet, and places `H` as without `labelangle`

#### Scenario: Compass point

- **WHEN** an edge is written `a:n -> b`
- **THEN** the system warns that `tailport=n` of edge `a->b` is not supported yet, and the edge attaches to `a` itself

#### Scenario: Port on a loop

- **WHEN** a node `a` has `shape=plaintext, label=<<TABLE><TR><TD PORT="p"></TD></TR></TABLE>>` and an edge is written `a:p -> a`
- **THEN** the system warns that `tailport=p` of edge `a->a` is not supported yet, and draws the loop on `a`

#### Scenario: A record with port declarations

- **WHEN** `a` has `shape=record, label="<left>x|<right>y"`
- **THEN** the system warns about the unsupported record ports and draws the node as an ellipse

#### Scenario: Other rounded polygons

- **WHEN** a node has `shape=hexagon, style=rounded`
- **THEN** the system warns about the style on that shape and draws straight sides with sharp corners

### Requirement: Cluster subgraphs

A subgraph whose name starts with `cluster`, compared without regard to case, SHALL be a cluster. A cluster SHALL be nested in the nearest enclosing cluster, through any subgraphs that are not clusters.

A node SHALL belong to at most one cluster and to the clusters that enclose it. When several clusters contain a node, it SHALL belong to the innermost of them; when two of them do not contain each other, the one that comes first in the input SHALL keep the node. A cluster SHALL be drawn only when it has a node.

When a node of a cluster is also in a subgraph with `rank` that is not inside that cluster, the system SHALL warn and take the node out of the cluster, as the reference does.

A node taken out of a cluster SHALL also be taken out of the subgraphs inside that cluster, and `canon` SHALL write the graph without it there, as the reference does.

#### Scenario: Cluster name in another case

- **WHEN** the graph has `subgraph Cluster_x { a }`
- **THEN** `Cluster_x` is a cluster

#### Scenario: Node in two sibling clusters

- **WHEN** the graph is `digraph { subgraph cluster_a { a } subgraph cluster_b { a b } }`
- **THEN** `a` belongs to `cluster_a` only, `cluster_b` contains only `b`, and `canon` writes `a` in `cluster_a` only

#### Scenario: Node in nested clusters

- **WHEN** the graph is `digraph { subgraph cluster_a { subgraph cluster_b { a } a c } }`
- **THEN** `a` belongs to `cluster_b` and `cluster_a`, and `c` belongs to `cluster_a` only

#### Scenario: Cluster without nodes

- **WHEN** the graph is `digraph { subgraph cluster_e { } a }`
- **THEN** `cluster_e` is not drawn

#### Scenario: Rank set across a cluster

- **WHEN** the graph is `digraph { subgraph cluster_x { a; b } c; { rank=same; b; c } }`
- **THEN** the system warns that `b` is taken out of `cluster_x`, `cluster_x` contains only `a`, and `canon` writes `b` outside `cluster_x`
### Requirement: Table labels

An HTML label SHALL be a table label when it is a `TABLE` element that holds one or more `TR` elements, each of which holds one or more empty `TD` elements, with these attributes only, all optional:

- on the `TABLE`: `BORDER`, `CELLBORDER`, `CELLSPACING` and `CELLPADDING` (whole points), `BGCOLOR` and `COLOR` (`#rrggbb` colors), `FIXEDSIZE` (`TRUE` or `FALSE`), `WIDTH` and `HEIGHT` (points), `PORT`
- on a `TD`: `BORDER`, `CELLSPACING` and `CELLPADDING` (whole points), `BGCOLOR` and `COLOR`, `COLSPAN` (a whole number of columns), `FIXEDSIZE`, `WIDTH` and `HEIGHT`, `PORT`
- on a `TR`: none

Element and attribute names SHALL be compared without regard to case, and white space between the elements SHALL be allowed. A table label SHALL be accepted as the `label` and the `xlabel` of a node, as the `label`, `xlabel`, `headlabel` and `taillabel` of an edge, and as the `label` of a cluster; its ports SHALL count only on the `label` of a node.

#### Scenario: Table that gopuml writes

- **WHEN** an edge has `label=<<TABLE BGCOLOR="#000009" FIXEDSIZE="TRUE" WIDTH="57" HEIGHT="17"><TR><TD></TD></TR></TABLE>>`
- **THEN** the system lays out the graph without a warning, with a table label on the edge

#### Scenario: Cell with content

- **WHEN** a node `a` has `label=<<TABLE><TR><TD>x</TD></TR></TABLE>>`
- **THEN** the system warns that HTML labels of node `a` are not supported yet and gives `a` its default label

#### Scenario: Cell with a port

- **WHEN** a node `a` has `label=<<TABLE><TR><TD PORT="p"></TD></TR></TABLE>>`
- **THEN** the system lays out the graph without a warning, with a table label on `a` whose cell has the port `p`

#### Scenario: Grid that gopuml writes

- **WHEN** a node has `shape=plaintext` and a label of three rows of three empty cells, with `BORDER="0" CELLBORDER="0" CELLSPACING="0" CELLPADDING="0"` on the `TABLE` and `FIXEDSIZE`, `WIDTH`, `HEIGHT`, `BGCOLOR` and `PORT` on its cells
- **THEN** the system lays out the graph without a warning

#### Scenario: Row span

- **WHEN** a node `a` has `label=<<TABLE><TR><TD ROWSPAN="2"></TD></TR><TR><TD></TD></TR></TABLE>>`
- **THEN** the system warns that HTML labels of node `a` are not supported yet and gives `a` its default label

### Requirement: Node ports

An edge end written `node:port`, or set by the edge's `tailport` or `headport`, SHALL name a port of the node: the `PORT` of a cell, or of the `TABLE`, of the node's table label. A name that the node defines as a port SHALL be that port, even when it is also the name of a compass point. When the node has no port of that name and the name is not a compass point, the system SHALL warn as the reference does, `node a, port P unrecognized`, once for each edge end that names it: the edges of one tail node after those of the previous one, in the order of the nodes, and the tail of an edge before its head. The edge SHALL then attach to the node itself, and this warning SHALL NOT say that a feature is not supported yet.

#### Scenario: Port of a cell

- **WHEN** a node `a` has `shape=plaintext, label=<<TABLE><TR><TD PORT="l"></TD><TD PORT="r"></TD></TR></TABLE>>` and an edge is written `a:r -> b`
- **THEN** the edge attaches to the cell `r` of `a`, without a warning

#### Scenario: Unknown port

- **WHEN** a node `a` has `shape=rect` and an edge is written `a:P -> b`
- **THEN** the system warns `node a, port P unrecognized`, and the edge attaches to `a` itself

#### Scenario: Port named like a compass point

- **WHEN** a node `a` has `shape=plaintext, label=<<TABLE><TR><TD PORT="n"></TD><TD WIDTH="40"></TD></TR></TABLE>>` and an edge is written `a:n -> b`
- **THEN** the edge attaches to the cell `n` of `a`, without a warning

### Requirement: Record fields

In a plain-text label of a `record` node, unescaped `|` SHALL separate fields and braces SHALL enclose nested groups. A backslash SHALL quote a literal field delimiter, brace, angle bracket or space. Unescaped spaces around field text SHALL be trimmed. Empty fields SHALL retain their place. Plain-text escapes and substitutions SHALL apply within each field.

#### Scenario: Escaped divider and empty field

- **WHEN** a record label is `"a\|b| c |"`
- **THEN** its three fields contain `a|b`, `c` and a blank, in that order

#### Scenario: Single default field

- **WHEN** a node `a` has `shape=record` and no explicit label
- **THEN** its only field displays `a` without a warning

#### Scenario: Ordinary text is unchanged

- **WHEN** a box has `label="{ a | b | c }"`
- **THEN** the braces and bars remain visible in one label

### Requirement: Default color palette

In addition to six-digit RGB, supported DOT color attributes SHALL accept all 679 names of the default Graphviz 16.1.0 X11 palette, without regard to ASCII letter case. A name may be bare or prefixed with `/`, `//` or `/x11/`. An unknown name SHALL follow the unsupported value rule.

#### Scenario: Inherited colors and local overrides

- **WHEN** the input is `digraph { node [color=ReD, style=filled, fillcolor=yellow]; a -> b [color=blue]; b [color=gray52, fontcolor="/X11/purple"] }`
- **THEN** both nodes inherit yellow fill, a has a red outline, b has a gray52 outline and purple text, and the edge is blue, with no warning

#### Scenario: Unknown color name

- **WHEN** the input is `digraph { a [color=nosuchcolor] }`
- **THEN** the system warns that `color=nosuchcolor` of node a is not supported yet, draws a black outline and preserves the attribute in `canon`
