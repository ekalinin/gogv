## MODIFIED Requirements

### Requirement: Warnings

The warnings of the "not supported yet" kind SHALL be returned separately from the output, as values from which a caller can read the object, the feature and the default used, and SHALL NOT be written to standard error by the package.

#### Scenario: Unsupported shape

- **WHEN** `digraph { a [shape=Mrecord] }` is rendered through the package
- **THEN** the output is returned with one warning that names node `a` and `shape=Mrecord`, and nothing is written to standard error
