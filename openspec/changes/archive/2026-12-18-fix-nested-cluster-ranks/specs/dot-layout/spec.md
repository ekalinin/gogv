## MODIFIED Requirements

### Requirement: Rank constraints

On ordinary subgraphs, `rank` SHALL group nodes on one rank (`same`), the first (`min`, `source`) or last (`max`, `sink`) at the enclosing level. Only the first or last groups may share a source or sink rank, respectively. Count a child cluster by its first rank. An edge from a source into a child SHALL count its endpoint's offset, allowing the child to start alongside the source. The root and clusters SHALL ignore their own `rank`.

#### Scenario: Same rank

- **WHEN** the graph is `digraph { a -> b -> c; { rank=same; a; c } }`
- **THEN** `a` and `c` are on the same rank, and `b` is one rank below them

#### Scenario: Minimum rank

- **WHEN** the graph is `digraph { a -> b -> c; d -> e; { rank=min; d } }`
- **THEN** `d` is on the rank of `a`

#### Scenario: Source

- **WHEN** the graph is `digraph { a -> b -> c; d -> e; { rank=source; d } }`
- **THEN** `d` is alone on the first rank, and `a` and `e` are on the second rank

#### Scenario: Sink

- **WHEN** the graph is `digraph { a -> b -> c; d; { rank=sink; d } }`
- **THEN** `d` is alone on the last rank, one rank below `c`

#### Scenario: Source inside a cluster

- **WHEN** the graph is `digraph { x -> a; subgraph cluster_c { a -> b -> c; d; { rank=source; d } } }`
- **THEN** `d` is alone on the first rank of `cluster_c`, and `a` is one rank below `d`

#### Scenario: Rank on a cluster

- **WHEN** the graph is `digraph { subgraph cluster_x { rank=same; a -> b } }`
- **THEN** `b` is one rank below `a`

#### Scenario: Sink beside a nested cluster

- **WHEN** the graph is `digraph { subgraph cluster1 { {rank=source; s} {rank=sink; z} subgraph cluster2 { a -> b -> c } } }`
- **THEN** the ranks from top to bottom are `s`, `a`, `b` with `z`, and `c`

#### Scenario: Source linked into a nested cluster

- **WHEN** the graph is `digraph { subgraph cluster1 { {rank=source; s} {rank=sink; z} subgraph cluster2 { a -> b -> c } } s -> b }`
- **THEN** the ranks from top to bottom are `s` with `a`, `b` with `z`, and `c`
