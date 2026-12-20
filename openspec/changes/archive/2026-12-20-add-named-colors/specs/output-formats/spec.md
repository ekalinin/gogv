## ADDED Requirements

### Requirement: Named colors in drawings

DOT attributes and plain output SHALL keep color names as supplied. SVG SHALL retain bare SVG color names and express other opaque X11 names as lowercase RGB hex. PNG SHALL paint the SVG colors. Drawing operations in xdot and JSON SHALL use lowercase X11 RGB hex. The names `none`, `invis` and `transparent` SHALL paint nothing and use `#fffffe00` in drawing operations.

#### Scenario: Original spelling and numbered shade

- **WHEN** a filled box has `color=ReD, fillcolor=gray52`
- **THEN** `canon` and `plain` preserve both names, SVG uses `ReD` and `#858585`, and drawing operations use `#ff0000` and `#858585`

#### Scenario: Different SVG and X11 values

- **WHEN** an empty box has `style=filled, fillcolor=green`
- **THEN** SVG retains `green`, its PNG center is `#008000`, and xdot and JSON use `#00ff00` for the fill

#### Scenario: Transparent paints

- **WHEN** an edge has `color=transparent` and a filled box has `fillcolor=none, fontcolor=invis`
- **THEN** the edge, box interior and text leave the background visible, and their drawing operations use `#fffffe00`
