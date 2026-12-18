## MODIFIED Requirements

### Requirement: Supported attributes

The system SHALL act on the following attributes and values:

- graphs and clusters: `label`, `fontname`, `fontsize`, `fontcolor`, `labeljust` (`c`, `l`, `r`)
- graphs: `nodesep`, `ranksep`, `rankdir` (`TB`, `LR`), `splines` (`spline`, `polyline`), `remincross`, `searchsize`
- clusters: `style` (`solid`), `color`
- subgraphs: `rank` (`same`, `min`, `max`, `source`, `sink`)
- nodes: `label`, `xlabel`, `fontname`, `fontsize`, `fontcolor`, `shape` (`rect` and its synonyms `box` and `rectangle`, `box3d`, `plaintext`, `point`, `ellipse` and its synonym `oval`, `circle`, `diamond`, `hexagon`, `octagon`, `record`), `width`, `height`, `color`, `fillcolor`, `style` (`solid`, `filled`, and `rounded` except on `hexagon` and `octagon`), `tooltip`, `id`
- edges: `label`, `xlabel`, `headlabel`, `taillabel`, `fontname`, `fontsize`, `fontcolor`, `sametail`, `tailport` and `headport` (the `PORT` of a table cell of the node), `minlen`, `color`, `style` (`solid`, `invis`, `dotted`), `penwidth` (a number of points, at least 0), `weight` (a whole number, at least 0), `constraint`, `arrowhead` and `arrowtail` (`none`, `empty`, `normal`), `dir` (`forward`, `back`, `both`, `none`), `arrowsize`, `tooltip`, `labeltooltip`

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

- **WHEN** a node `a` has `style="filled,dashed"`
- **THEN** the system warns that `style=filled,dashed` of node `a` is not supported yet and draws `a` with `style=solid`

#### Scenario: Inherited style and a local style list

- **WHEN** the input is `digraph { node [style=rounded]; a [shape=record, label="{ a | b | c }"]; b [shape=diamond, style="rounded,filled", fillcolor=yellow] }`
- **THEN** both nodes have rounded outlines, the diamond is filled yellow and neither node gives a warning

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

- **WHEN** `subgraph cluster_x { style=filled; a }` is in the graph
- **THEN** the system warns that `style=filled` of `cluster_x` is not supported yet and draws `cluster_x` with `style=solid`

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

## ADDED Requirements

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
