## ADDED Requirements

### Requirement: Attribute option syntax

The command SHALL accept `-Gname=value`, `-Nname=value` and `-Ename=value` as single arguments. The first `=` separates the name from the plain string value. Without `=` the value SHALL be `true`. Repeating an option for the same kind and exact name SHALL keep the last value. A missing suffix SHALL give a missing-argument error and exit status 1.

#### Scenario: Repeated options

- **WHEN** `dot -Grankdir=TB -Grankdir=LR -Nshape=ellipse -Nshape=box -Ecolor=blue -Ecolor=red -Tcanon` runs on `digraph { a -> b }`
- **THEN** the root declares `rankdir=LR`, node shape `box` and edge color `red` once each

#### Scenario: Literal values and a bare name

- **WHEN** `dot -Gfoo '-Nlabel=<x>' '-Elabel=a b=c' -Tcanon` runs on `digraph { a -> b }`
- **THEN** the graph has `foo=true`, the node label is written as `"<x>"` and the edge label as `"a b=c"`
- **AND** the command exits successfully with no warning about the custom name

#### Scenario: Attribute names that need quotes

- **WHEN** `dot '-Gtwo words=G' -N=box -Eedge=E -Tcanon` runs on `digraph { a -> b }`
- **THEN** the graph, node and edge defaults include `"two words"=G`, `""=box` and `"edge"=E` respectively

#### Scenario: Empty value

- **WHEN** `dot -Nshape= -Tcanon` runs on `digraph { node [shape=box]; a }`
- **THEN** the root node defaults include `shape=""`
- **AND** on `digraph { a }` the root node defaults omit `shape`

#### Scenario: Missing suffix

- **WHEN** `dot -Tcanon -N shape=box` runs
- **THEN** the first line of standard error is `Missing argument for -N flag`, standard output is empty and the exit status is 1
- **AND** `-G` and `-E` alone give the same result with their respective letters

### Requirement: Scope of attribute options

For every graph in every input, `-G` SHALL set a root graph attribute, `-N` a node default and `-E` an edge default. These settings SHALL override matching root assignments and defaults. Subgraph settings and explicit node and edge attributes SHALL retain their normal scope. The effective attributes SHALL apply to diagnostics, layout and output for that invocation only.

#### Scenario: Root defaults and explicit objects

- **WHEN** `dot -Grankdir=LR -Nshape=box -Ecolor=red -Tplain` runs on `digraph { rankdir=BT; node [shape=ellipse]; edge [color=blue]; a [shape=diamond]; a -> b [color=green]; b -> c }`
- **THEN** the nodes run left to right, `a` is a diamond, `b` and `c` are boxes, the first edge is green and the second is red

#### Scenario: Subgraph defaults

- **WHEN** `dot -Glabel=Outer -Nshape=box -Ecolor=red -Tcanon` runs on `digraph { label=Root; subgraph s { label=Sub; node [shape=ellipse]; edge [color=blue]; a -> b } b -> c }`
- **THEN** the root has label `Outer`, node shape `box` and edge color `red`, and `s` retains label `Sub`, node shape `ellipse` and edge color `blue`

#### Scenario: Defaults across inputs

- **WHEN** `dot -Tcanon first.gv -Nshape=box second.gv -Ecolor=red` reads two files with one graph per file
- **THEN** both graphs have node default `shape=box` and edge default `color=red`, in file order
- **AND** the same defaults apply to both graphs when read on separate lines of standard input in one invocation with the same options
- **AND** a later invocation without the options retains neither setting

#### Scenario: Unsupported attribute value

- **WHEN** `dot -Nshape=Mrecord -Tsvg` runs on `digraph { a }`
- **THEN** the warning, SVG and exit status match those of `dot -Tsvg` on `digraph { a [shape=Mrecord] }`

## MODIFIED Requirements

### Requirement: Other flags

A flag of Graphviz's `dot` other than `-T`, `-o`, `-V`, `-K`, `-G`, `-N` and `-E` (for example `-A`, `-O`, `-n`, `-s`, `-y`, `-v`) SHALL be reported as not supported yet, with exit status 1, instead of being ignored.

#### Scenario: Default attribute flag

- **WHEN** `dot -Gnodesep=1 -Tsvg` runs on `digraph { {rank=same; a; b} }`
- **THEN** the SVG matches the output for the same input with `nodesep=1` on the graph, standard error is empty and the exit status is 0

#### Scenario: Unsupported options

- **WHEN** the command receives `-O` or `-Acolor=red`
- **THEN** it reports the unsupported flag and exits with status 1
