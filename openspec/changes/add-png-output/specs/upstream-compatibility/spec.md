## ADDED Requirements

### Requirement: PNG compared with the reference's SVG

The reference does not write `png`. For every case with a recorded `svg`, the conformance run SHALL compare the `png` output with the reference's `svg` at 96 dpi, its size in points times 4/3: width and height each within 5% of that size, and an SSIM (grayscale) of at least 0.90 with the reference's `svg` rasterized by the pinned `resvg` at that size, with the Liberation 2.1.5 fonts as the only fonts. Such a case SHALL pass only when this comparison passes too.

#### Scenario: PNG close to the reference's SVG

- **WHEN** a case has a recorded `svg`, and its PNG is 2% larger than the reference's SVG at 96 dpi and reaches SSIM 0.93 with it, rasterized by `resvg` at that size
- **THEN** its `png` output passes

#### Scenario: PNG too large

- **WHEN** a case has a recorded `svg` and passes every other comparison, and its PNG is 6% wider than the reference's SVG at 96 dpi
- **THEN** the case fails
