## ADDED Requirements

### Requirement: Full conformance check

CI SHALL run the full conformance check on pull requests and pushes to `main`. In addition to the curated and CLI cases, this check SHALL require both harvested corpora from the pinned gopuml release, with their expected case counts and a readable `canon`, `plain` and `svg` reference for each input. Invalid prerequisites SHALL fail the check and identify the affected corpus. Ordinary local runs SHALL continue to allow absent harvested corpora.

#### Scenario: Clean runner

- **WHEN** CI starts with no harvested data and the pinned inputs are available
- **THEN** the full check collects and compares both corpora and reports 260 `gopuml` cases and 36 `gopuml-clusters` cases for `gopuml v0.3.0`, alongside the curated and CLI cases
- **AND** the report gives the proxy result for all 296 harvested cases without changing their outcomes

#### Scenario: Reused harvest

- **WHEN** CI obtains both corpora and their references from a matching cache
- **THEN** the full check validates the inputs and compares the current build against the references again

#### Scenario: Missing or unreadable corpus

- **WHEN** either harvested corpus is absent, empty or unreadable at the start of the full comparison
- **THEN** the check fails and names that corpus even when the other one is complete

#### Scenario: Partial harvest

- **WHEN** the pinned release yields 259 original cases and 36 cluster variants
- **THEN** the full check fails and reports 259 actual and 260 expected cases for `gopuml`

#### Scenario: Wrong source

- **WHEN** either harvested corpus has no recorded source or records a local checkout or another release
- **THEN** the full check fails and names the corpus and expected release

#### Scenario: Missing comparison

- **WHEN** a harvested case lacks an SVG reference or its metadata omits that format
- **THEN** the full check fails and identifies the corpus, case and missing format

#### Scenario: Local run without a harvest

- **WHEN** a developer runs `make conformance` without either harvested corpus
- **THEN** the curated and CLI cases run and the report lists only those corpora

### Requirement: Current CI conformance report

CI SHALL publish only a report produced by the current run. It SHALL retain a fresh report when a comparison fails.

#### Scenario: Preparation failed

- **WHEN** the checkout contains a committed report and the harvest fails before comparison
- **THEN** CI fails without publishing the committed report as a result of the run

#### Scenario: Comparison failed

- **WHEN** a full run writes a report with an unlisted failure
- **THEN** the job fails and its report artifact identifies the failing case
