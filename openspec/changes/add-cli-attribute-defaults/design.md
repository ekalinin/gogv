# Design

## Context

`internal/cli.Run` collects files and options, checks the format and calls
`gogv.Render` for each input. The latter parses all declarations, calls
`dotlang.Build` once per graph, checks the resulting objects and writes
the chosen format. The graph model already copies graph attributes into
subgraphs and takes node and edge defaults at object creation.

The pinned `gogv-reference` image (Graphviz 16.1.0 without Pango) produced
the following results with `-Grankdir=LR -Nshape=box -Ecolor=red`.
Both `canon` and `plain` show which settings take effect.

| Input in the root graph | Effect |
|---|---|
| `rankdir=BT; node [shape=ellipse]; edge [color=blue]; a -> b` | LR, two boxes and a red edge |
| `a [shape=diamond]; a -> b [color=green]; b -> c` | A diamond at a, boxes at b and c, green then red |
| `subgraph s { node [shape=ellipse]; edge [color=blue]; a -> b } b -> c` | Ellipses at a and b, a blue edge inside s, then a red edge to a box |

## Goals / Non-Goals

Make the three options work for stdin and files in one invocation. Apply
them before warnings, layout and serialization. Keep the existing public
API, diagnostics for unsupported features and behavior without flags.
Other engines, new layout attributes and multiple output jobs are separate
changes.

## Decisions

1. Parse a joined option in the existing CLI loop. Split the suffix at
   the first equals sign. A bare name gives the string `true`. An empty
   value stays empty. A missing suffix gives the existing missing-argument
   diagnostic for that letter, even if another argument follows. The
   reference accepts a quoted argument with spaces and treats `<x>` as
   plain text. Keep options in argument order so repeated values and
   diagnostics are deterministic. The reference accepts even an empty
   name in `-N=box`. Quote names as DOT IDs when writing attribute lists
   so empty names, spaces and reserved words survive a round trip.
2. Pass the settings explicitly through one internal rendering path.
   Keep `gogv.Render` as the public entry point with no CLI defaults.
   Share the parse, build, check and output loop with the command inside
   the module. Keep file I/O in the CLI and preserve public error types,
   warnings, cancellation and partial output. A second format switch
   would require every new writer to be registered twice. Process-wide
   defaults would leak across concurrent renders.
3. Seed each new root after `graph.New` installs the built-in node label,
   before executing its statements. Match options by object kind and exact
   name, with the last setting winning. For matching root attributes use
   the flag value in both assignments and attribute lists. Process other
   entries in the same list normally. Keep subgraph statements and
   individual node and edge attributes on the existing builder path.
   Merely prepending DOT loses to later root assignments. Rewriting the
   input string also changes diagnostics and could turn a value into DOT.
4. Keep an empty CLI value distinct from an absent option. In `canon`
   the reference omits a default whose only declaration is an empty
   flag. If the DOT root declares it, the empty value is written.
   For example, `-Nshape=` suppresses a root `node [shape=box]` and prints
   `shape=""`. The graph model already separates a symbol's default
   from `SetAtRoot`. Keep the metadata specific to each graph, including
   for `-Nlabel=`, which clears the built-in label.

## Risks / Trade-offs

- The command accepts options between file names and applies them to both
  earlier and later files. Test this and two graphs on separate lines.
  Also run the command twice in one process to detect leaked settings.
- Unsupported documented attributes must still reach the existing warning
  checks. Unknown custom names stay silent. Compare output and diagnostics
  with equivalent effective DOT, including errors on later graphs.
- The existing `cli/default-attribute-flag` case has a pinned reference.
  Keep that case unchanged and check its actual outcome. Use CLI tests
  for the extra probes so the 610-case comparison stays comparable.
  The expected change is one additional pass, with the other engine
  case still unsupported.
