## MODIFIED Requirements

### Requirement: Messages and exit status

Warnings SHALL be written to standard error with the prefix `Warning:` and errors with the prefix `Error:`. When there are only warnings, the output SHALL be written and the exit status SHALL be 0. A syntax error SHALL give exit status 1.

#### Scenario: Warning only

- **WHEN** `dot -Tsvg` runs on `digraph { a [shape=Mrecord] }`
- **THEN** a `Warning:` line saying that `shape=Mrecord` is not supported yet is written to standard error, the SVG is written to standard output, and the exit status is 0

#### Scenario: Syntax error

- **WHEN** `dot -Tsvg` runs on `digraph { a -> }`
- **THEN** an `Error:` line with the syntax error is written to standard error and the exit status is 1
