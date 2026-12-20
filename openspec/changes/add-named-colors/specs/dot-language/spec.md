## ADDED Requirements

### Requirement: Default color palette

In addition to six-digit RGB, supported DOT color attributes SHALL accept all 679 names of the default Graphviz 16.1.0 X11 palette, without regard to ASCII letter case. A name may be bare or prefixed with `/`, `//` or `/x11/`. An unknown name SHALL follow the unsupported value rule.

#### Scenario: Inherited colors and local overrides

- **WHEN** the input is `digraph { node [color=ReD, style=filled, fillcolor=yellow]; a -> b [color=blue]; b [color=gray52, fontcolor="/X11/purple"] }`
- **THEN** both nodes inherit yellow fill, a has a red outline, b has a gray52 outline and purple text, and the edge is blue, with no warning

#### Scenario: Unknown color name

- **WHEN** the input is `digraph { a [color=nosuchcolor] }`
- **THEN** the system warns that `color=nosuchcolor` of node a is not supported yet, draws a black outline and preserves the attribute in `canon`
