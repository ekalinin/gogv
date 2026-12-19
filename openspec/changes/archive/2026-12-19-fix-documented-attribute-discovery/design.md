# Design

## Context

`tools/attrdoc` filters rows in the Graphviz attribute table. At runtime
`attrs.Check` uses the generated name and object kind to distinguish
unsupported features from custom attributes.

## Goals / Non-Goals

Keep the documentation as the source of names and scopes. Leave DOT
parsing and the list of supported layout options alone.

## Decisions

Keep the initial ASCII letter or underscore and allow digits thereafter.
Accepting digits everywhere would also admit numeric table cells. A
handwritten entry for `nslimit1` would disappear on regeneration.

## Risks / Trade-offs

The generator and the checked-in table can drift. Exercise the name
filter offline, inspect the regenerated diff and test the CLI with the
checked-in table.
