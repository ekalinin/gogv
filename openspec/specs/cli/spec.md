# cli Specification

## Purpose

Provides a `dot` command that can replace Graphviz's `dot` for the flags and formats this project supports, and rejects the others explicitly instead of ignoring them.

## Requirements

### Requirement: Input

The command SHALL read the files named as arguments, in order, or standard input when no file is named. When a file cannot be read, the command SHALL report an error that names it and SHALL exit with a non-zero status.

#### Scenario: Standard input

- **WHEN** `echo 'digraph { a -> b }' | dot -Tsvg` runs
- **THEN** the SVG of the graph is written to standard output and the exit status is 0

#### Scenario: Missing file

- **WHEN** `dot -Tsvg missing.gv` runs and `missing.gv` does not exist
- **THEN** an error naming `missing.gv` is written to standard error and the exit status is not 0

### Requirement: Output format

`-T<format>` SHALL select the output format among `svg`, `svg_inline`, `plain`, `plain-ext`, `canon`, `dot`, `gv`, `xdot`, `xdot1.2`, `xdot1.4`, `json`, `json0`, `dot_json` and `xdot_json`, the formats of v1, and `png`. Without `-T`, the format SHALL be `dot`, as in Graphviz. For any other format, the command SHALL report it in the reference's wording (`Format: "NAME" not recognized. Use one of: ...`, listing the supported formats) and SHALL exit with status 1.

#### Scenario: Supported format

- **WHEN** `dot -Tplain` runs on `digraph { a }`
- **THEN** the `plain` output is written to standard output

#### Scenario: Format of a later slice

- **WHEN** `dot -Txdot` runs on `digraph { a }`, a format that the last slice of v1 adds
- **THEN** the `xdot` output, byte-identical to the reference's, is written to standard output and the exit status is 0

#### Scenario: Default format

- **WHEN** `dot` runs without `-T` on `digraph G { a }`
- **THEN** the `dot` output is written to standard output, starting with `digraph G {` and `graph [bb="0,0,54,36"];`, and the exit status is 0

#### Scenario: Unknown format

- **WHEN** `dot -Tfoo` runs
- **THEN** the command reports `Format: "foo" not recognized. Use one of: ...` and the exit status is 1

#### Scenario: PNG to a file

- **WHEN** `dot -Tpng -oout.png` runs on `digraph { a }`
- **THEN** `out.png` holds the bytes that the package renders for `png`, nothing is written to standard output, and the exit status is 0

### Requirement: Output file

`-o<file>` SHALL write the output to that file instead of standard output. The file name SHALL be accepted joined to the flag or as the next argument, as the reference accepts it.

#### Scenario: Output to a file

- **WHEN** `dot -Tsvg -oout.svg in.gv` runs
- **THEN** `out.svg` holds the SVG of the graph and nothing is written to standard output

### Requirement: Version

`-V` SHALL write `dot - graphviz version 16.1.0 (gogv VERSION)` to standard error, where `VERSION` is the version of this project, SHALL exit with status 0 and SHALL NOT read any input. The text before the parentheses SHALL keep the reference's form, so that programs that read the Graphviz version from it (PlantUML, gopuml) find 16.1.0.

#### Scenario: Version line

- **WHEN** `dot -V` runs
- **THEN** standard error holds one line that starts with `dot - graphviz version 16.1.0 (` and the exit status is 0

### Requirement: Layout engine flag

`-Kdot` SHALL be accepted. Any other `-K` value SHALL be reported as not supported yet, with exit status 1.

#### Scenario: Other engine

- **WHEN** `dot -Kneato -Tsvg` runs
- **THEN** the command reports that `neato` is not supported yet and the exit status is 1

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

### Requirement: Other flags

A flag of Graphviz's `dot` other than `-T`, `-o`, `-V`, `-K`, `-G`, `-N` and `-E` (for example `-A`, `-O`, `-n`, `-s`, `-y`, `-v`) SHALL be reported as not supported yet, with exit status 1, instead of being ignored.

#### Scenario: Default attribute flag

- **WHEN** `dot -Gnodesep=1 -Tsvg` runs on `digraph { {rank=same; a; b} }`
- **THEN** the SVG matches the output for the same input with `nodesep=1` on the graph, standard error is empty and the exit status is 0

#### Scenario: Unsupported options

- **WHEN** the command receives `-O` or `-Acolor=red`
- **THEN** it reports the unsupported flag and exits with status 1

### Requirement: Messages and exit status

Warnings SHALL be written to standard error with the prefix `Warning:` and errors with the prefix `Error:`. When there are only warnings, the output SHALL be written and the exit status SHALL be 0. A syntax error SHALL give exit status 1.

#### Scenario: Warning only

- **WHEN** `dot -Tsvg` runs on `digraph { a [shape=Mrecord] }`
- **THEN** a `Warning:` line saying that `shape=Mrecord` is not supported yet is written to standard error, the SVG is written to standard output, and the exit status is 0

#### Scenario: Syntax error

- **WHEN** `dot -Tsvg` runs on `digraph { a -> }`
- **THEN** an `Error:` line with the syntax error is written to standard error and the exit status is 1
