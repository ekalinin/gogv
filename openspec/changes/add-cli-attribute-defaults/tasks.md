# Tasks

## 1. Graph construction and rendering

- [ ] 1.1 Pass graph, node and edge settings to the DOT builder for each new graph. Test repeated flags, exact names, conflicting root assignments and attribute lists, unrelated keys, nested defaults and explicit objects in `internal/dotlang`.
- [ ] 1.2 Preserve the difference between an empty option and a root declaration. Check `canon` against the reference for `-Nshape=` with and without a root default, and verify that `-Nlabel=` clears the built-in label in `plain`.
- [ ] 1.3 Share the render loop between the CLI and the unchanged public Go API. Run the package tests and verify warning order, typed errors, cancellation and partial output when a later graph fails.

## 2. Command line

- [ ] 2.1 Accept joined `-G`, `-N` and `-E` arguments and update usage and `TestEngineAndOtherFlags`. Test bare names, empty values, literal strings, the first equals sign, missing suffixes and continued rejection of `-A`, `-O` and other engines.
- [ ] 2.2 Apply the options to every input. Add CLI tests for two graphs on stdin, options between files, named output, separate invocations, subgraphs and explicit overrides. Check stdout, stderr and exit status, including the `Mrecord` warning.
- [ ] 2.3 Compare the command with equivalent DOT through `gogv.Render` in all 15 formats for a graph with all three options. Verify the `-Gnodesep=1` SVG scenario and check that a run without options still matches the original input.
- [ ] 2.4 Update the README command line section with syntax and precedence. Run its example with the built command and check the resulting direction, shapes and edge color.

## 3. Integration checks

- [ ] 3.1 Run `make conformance-full` and commit the report. Verify 13 of 14 CLI cases pass, with only `cli/other-engine` unsupported. Expect 574 passes, 16 known differences, 20 unsupported and no failures in 610 cases, with the gopuml proxy unchanged at 290 of 296. Keep the pinned inputs, references and thresholds unchanged.
- [ ] 3.2 Run `make lint test provenance`, `go test -race ./...`, `make determinism`, `make perf BASE=main` and `openspec validate add-cli-attribute-defaults --no-interactive`. Check for regressions before opening the PR.

## Workflow follow-up

- Sync the CLI specification and archive the change after merge.
