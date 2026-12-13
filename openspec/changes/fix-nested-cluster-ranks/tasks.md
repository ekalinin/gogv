# Tasks

## 1. Nested clusters

- [x] 1.1 Rank child blocks with source and sink constraints and verify both nested cases in TestRankConstraintScenarios.
- [x] 1.2 Position the nodes and label of a flat edge spanning clusters and route it through the available space. Add a layout regression test and compare both state3 graphs with the pinned reference.

## 2. Integration

- [ ] 2.1 Remove the resolved state3 entries, regenerate the full conformance report and run the 12 gopuml cases from issue #28 without known differences.
- [ ] 2.2 Run build, lint, tests, provenance, determinism, strict OpenSpec validation and the performance comparison against main.
