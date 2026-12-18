## MODIFIED Requirements

### Requirement: Playground

The page SHALL provide a playground: an editor whose DOT source is rendered as SVG in the browser by a WebAssembly build of the release that the page names, without a server. The rendering SHALL follow the edits of the source. The playground SHALL:

- offer example graphs, all of which render without a warning;
- show the warnings of a rendering, as the command line words them;
- show the message of a syntax error, with its line;
- name the release that it runs;
- let the visitor download the rendered SVG.

#### Scenario: Simple graph

- **WHEN** a visitor types `digraph { a -> b }` in the editor
- **THEN** the playground shows the rendered graph as SVG, with `b` below `a` and an arrow from `a` to `b`

#### Scenario: Feature not supported yet

- **WHEN** the source is `digraph { a [shape=Mrecord] }`
- **THEN** the playground shows the graph, and the warning that `shape=Mrecord` of node `a` is not supported yet

#### Scenario: Syntax error

- **WHEN** the source has a syntax error on its third line
- **THEN** the playground shows the message of the error, which names line 3

#### Scenario: Example graph

- **WHEN** a visitor selects an example graph
- **THEN** its source replaces the source of the editor and is rendered, without a warning

#### Scenario: Download

- **WHEN** a visitor downloads the result after a successful rendering
- **THEN** the browser saves the rendered SVG document
