# Design

## Context

Both reduced state3 fixtures already place their nodes correctly. The harvested DOT retains the nested clusters, source and sink sets and the labeled flat edge that crosses the middle cluster.

## Goals / Non-Goals

Match the pinned reference on both harvested variants and check the resulting PlantUML diagram. Keep the existing handling of adjacent flat edges and node ports. Changes to the renderer and to gopuml are outside this fix.

## Decisions

- Rank a child by the start of its block. Counting the entire height again when adding the sink constraint pushes the sink past the last internal node. Preserve the offset already included in a source edge into the child.
- Reserve space for the crossing label during positioning. Moving the label after routing leaves no room for it on the preceding rank. Use the order of the branches to find room and the existing cluster boundaries to route the edge.
- Compare against the same graph with the crossing label removed. The reference reserves additional vertical space for cluster titles only when it has to place this label.

## Risks / Trade-offs

The order of equal-cost choices can affect unrelated graphs. Compare the full corpora with the base, keep the usual order outside the affected layouts and check the reduced examples with the pinned reference.
