# Conformance report

- Reference: Graphviz 16.1.0 built without Pango
- Cases: 607
- Corpora: curated 297, gopuml 260 (gopuml v0.3.0), gopuml-clusters 36 (gopuml v0.3.0), cli 14

## By capability

| Name | Cases | Passed | Known differences | Not supported yet | Failed |
|---|---|---|---|---|---|
| chen-eer-diagram | 24 | 23 | 1 | 0 | 0 |
| class-diagram | 9 | 9 | 0 | 0 | 0 |
| cli | 14 | 12 | 0 | 2 | 0 |
| description-diagram | 11 | 11 | 0 | 0 | 0 |
| diagram-source | 4 | 4 | 0 | 0 | 0 |
| dot-language | 107 | 68 | 3 | 36 | 0 |
| dot-layout | 159 | 139 | 19 | 1 | 0 |
| gopuml-clusters | 36 | 35 | 1 | 0 | 0 |
| graph-layout | 1 | 1 | 0 | 0 | 0 |
| legacy-activity-diagram | 13 | 13 | 0 | 0 | 0 |
| output-formats | 25 | 25 | 0 | 0 | 0 |
| pprof | 7 | 3 | 4 | 0 | 0 |
| preprocessor | 2 | 2 | 0 | 0 | 0 |
| state-diagram | 25 | 24 | 1 | 0 | 0 |
| styling | 3 | 3 | 0 | 0 | 0 |
| vega-graphml | 1 | 1 | 0 | 0 | 0 |
| vega-migration | 7 | 4 | 3 | 0 | 0 |
| vega-nonreg | 67 | 64 | 3 | 0 | 0 |
| vega-scxml | 8 | 6 | 2 | 0 | 0 |
| vega-state | 64 | 64 | 0 | 0 | 0 |
| vega-svg | 14 | 12 | 2 | 0 | 0 |
| vega-tikz | 2 | 2 | 0 | 0 | 0 |
| vega-xmi | 4 | 4 | 0 | 0 | 0 |

## By format

| Name | Cases | Passed | Known differences | Not supported yet | Failed |
|---|---|---|---|---|---|
| canon | 593 | 556 | 0 | 37 | 0 |
| plain | 593 | 540 | 16 | 37 | 0 |
| plain-ext | 24 | 24 | 0 | 0 | 0 |
| svg | 593 | 517 | 39 | 37 | 0 |
| svg_inline | 24 | 24 | 0 | 0 | 0 |
| dot | 297 | 251 | 9 | 37 | 0 |
| gv | 24 | 24 | 0 | 0 | 0 |
| xdot | 297 | 251 | 9 | 37 | 0 |
| xdot1.2 | 24 | 24 | 0 | 0 | 0 |
| xdot1.4 | 24 | 24 | 0 | 0 | 0 |
| json | 297 | 251 | 9 | 37 | 0 |
| json0 | 24 | 24 | 0 | 0 | 0 |
| dot_json | 24 | 24 | 0 | 0 | 0 |
| xdot_json | 24 | 24 | 0 | 0 | 0 |
| png | 593 | 517 | 39 | 37 | 0 |

## gopuml contract proxy

279 of 296 cases of the gopuml corpora pass the proxy of gopuml's contract: a `plain` size within 2%, every node and edge label center within 2% of the graph size, and an SVG at SSIM 0.90 or more. The proxy does not change the outcomes.

| Case | Largest deviation | Object | SSIM |
|---|---|---|---|
| chen-eer-diagram/entities-relationship-and-attributes-1 | 53.9% | label of sh0010->sh0006#0 | 0.7404 |
| vega-migration/ChenMovie_Test-1 | 48.0% | node sh0007 | 0.8046 |
| gopuml-clusters/vega-scxml-state3-1 | 37.1% | label of sh0025->sh0017#0 | 0.4358 |
| vega-scxml/state3-1 | 37.1% | label of sh0025->sh0017#0 | 0.5920 |
| vega-migration/ChenMovieExtended_Test-1 | 30.8% | node sh0013 | 0.8704 |
| vega-migration/ChenMovieAlias_Test-1 | 28.6% | node sh0013 | 0.8694 |
| vega-svg/interactive-SVG0006_Svek-1 | 12.6% | label of sh0006->sh0007#0 | 0.8362 |
| gopuml-clusters/vega-scxml-state4-1 | 10.6% | node sh0010 | 0.9786 |
| vega-scxml/state4-1 | 10.6% | node sh0010 | 0.9786 |
| vega-svg/id-component_01-1 | 9.1% | graph height | 0.5905 |
| vega-nonreg/simple-A0004-1 | 4.8% | node sh0014 | 0.8743 |
| vega-scxml/state2-1 | 4.2% | graph width | 0.8699 |
| vega-nonreg/simple-ComponentExtraArrows_0001-1 | 4.1% | node sh0007 | 0.8178 |
| state-diagram/junction-1 | 4.0% | label of sh0006->sh0008#0 | 0.9506 |
| chen-eer-diagram/bold-only-from-the-left-1 | 3.9% | label of sh0006->sh0008#0 | 0.9194 |
| state-diagram/choice-fork-join-1 | 1.2% | node sh0008 | 0.8509 |
| vega-nonreg/group2917-smetana_hide_state_plain_edges-1 | 1.0% | label of sh0007->sh0008#0 | 0.8785 |

## Cases not passed

| Case | Outcome | Problems |
|---|---|---|
| dot-language/canon-canon-02 | not supported yet |  |
| dot-language/canon-canon-03 | known difference | plain: plain height 1.2889 is not within 5% of the reference 1.5467; svg: svg height 101 is not within 5% of the reference 119 SSIM 0.5358 is below 0.90; dot: bb height 92.8 is not within 5% of the reference 111.36; xdot: bb height 92.8 is not within 5% of the reference 111.36; json: bb height 92.8 is not within 5% of the reference 111.36; png: png height 135 is not within 5% of the reference 159 SSIM 0.6066 is below 0.90 |
| dot-language/canon-canon-04 | not supported yet |  |
| dot-language/canon-canon-05 | not supported yet |  |
| dot-language/canon-canon-06 | not supported yet |  |
| dot-language/canon-canon-08 | not supported yet |  |
| dot-language/canon-canon-10 | not supported yet |  |
| dot-language/canon-canon-11 | not supported yet |  |
| dot-language/canon-canon2-17 | not supported yet |  |
| dot-language/canon-canon2-18 | not supported yet |  |
| dot-language/canon-canon2-20 | not supported yet |  |
| dot-language/canon-canon3-B2 | not supported yet |  |
| dot-language/canon-canon3-F | not supported yet |  |
| dot-language/canon-canon4-M | not supported yet |  |
| dot-language/canon-canon5-N10 | not supported yet |  |
| dot-language/canon-canon5-N11 | not supported yet |  |
| dot-language/canon-canon5-N12 | not supported yet |  |
| dot-language/canon-canon5-N3 | not supported yet |  |
| dot-language/canon-canon5-N6 | not supported yet |  |
| dot-language/canon-p-P1 | not supported yet |  |
| dot-language/canon-p-P10 | not supported yet |  |
| dot-language/canon-p-P11 | not supported yet |  |
| dot-language/canon-p-P12 | not supported yet |  |
| dot-language/canon-p-P4 | not supported yet |  |
| dot-language/canon-p-P5 | not supported yet |  |
| dot-language/canon-p-P7 | not supported yet |  |
| dot-language/cluster-html-label | not supported yet |  |
| dot-language/cluster-style-filled | not supported yet |  |
| dot-language/compass-point | not supported yet |  |
| dot-language/grammar-all | not supported yet |  |
| dot-language/grammar-several-graphs | not supported yet |  |
| dot-language/head-label-angle | not supported yet |  |
| dot-language/node-lists | known difference | svg: SSIM 0.7568 is below 0.90; png: SSIM 0.7937 is below 0.90 |
| dot-language/port-loop | not supported yet |  |
| dot-language/pprof-attributes | known difference | plain: plain width 1.1838 is not within 5% of the reference 1.0323; svg: svg width 93 is not within 5% of the reference 82 SSIM 0.5281 is below 0.90; dot: bb width 85.236 is not within 5% of the reference 74.324; xdot: bb width 85.236 is not within 5% of the reference 74.324; json: bb width 85.236 is not within 5% of the reference 74.324; png: png width 124 is not within 5% of the reference 110 SSIM 0.5856 is below 0.90 |
| dot-language/style-list-unsupported | not supported yet |  |
| dot-language/table-bad-values | not supported yet |  |
| dot-language/table-label-forms | not supported yet |  |
| dot-language/table-row-span | not supported yet |  |
| dot-layout/cluster-edges-between | known difference | svg: SSIM 0.4339 is below 0.90; png: SSIM 0.5049 is below 0.90 |
| dot-layout/cluster-two-chains | known difference | svg: SSIM 0.8553 is below 0.90; png: SSIM 0.8566 is below 0.90 |
| dot-layout/edge-label-cycle | known difference | plain: plain width 0.8358 is not within 5% of the reference 0.75; svg: svg width 68 is not within 5% of the reference 62 SSIM 0.5052 is below 0.90; dot: bb width 60.178 is not within 5% of the reference 54; xdot: bb width 60.178 is not within 5% of the reference 54; json: bb width 60.178 is not within 5% of the reference 54; png: png width 91 is not within 5% of the reference 83 SSIM 0.5576 is below 0.90 |
| dot-layout/edge-label-long | known difference | svg: SSIM 0.8838 is below 0.90; png: SSIM 0.8940 is below 0.90 |
| dot-layout/edge-label-minlen | known difference | svg: SSIM 0.8283 is below 0.90; png: SSIM 0.8460 is below 0.90 |
| dot-layout/edge-label-parallel | known difference | svg: SSIM 0.8169 is below 0.90; png: SSIM 0.8324 is below 0.90 |
| dot-layout/fontname-verdana | not supported yet |  |
| dot-layout/long-edges | known difference | svg: SSIM 0.4496 is below 0.90; png: SSIM 0.5348 is below 0.90 |
| dot-layout/reduced-ChenMovieAlias_Test-1 | known difference | svg: SSIM 0.8223 is below 0.90; png: SSIM 0.8433 is below 0.90 |
| dot-layout/reduced-ChenMovieAlias_Test-1-worst | known difference | svg: SSIM 0.6148 is below 0.90; png: SSIM 0.6833 is below 0.90 |
| dot-layout/reduced-ChenMovie_Test-1 | known difference | svg: SSIM 0.8738 is below 0.90; png: SSIM 0.8896 is below 0.90 |
| dot-layout/reduced-entities-relationship-and-attributes-1 | known difference | svg: SSIM 0.8195 is below 0.90; png: SSIM 0.8415 is below 0.90 |
| dot-layout/reduced-entities-relationship-and-attributes-1-worst | known difference | svg: SSIM 0.8213 is below 0.90; png: SSIM 0.8425 is below 0.90 |
| dot-layout/reduced-interactive-SVG0006_Svek-1 | known difference | svg: SSIM 0.8984 is below 0.90; png: SSIM 0.8995 is below 0.90 |
| dot-layout/reduced-simple-A0004-1-worst | known difference | plain: plain width 2.4592 is not within 5% of the reference 2.6176; svg: svg width 185 is not within 5% of the reference 196 SSIM 0.7076 is below 0.90; dot: bb width 177.06 is not within 5% of the reference 188.47; xdot: bb width 177.06 is not within 5% of the reference 188.47; json: bb width 177.06 is not within 5% of the reference 188.47; png: png width 247 is not within 5% of the reference 262 SSIM 0.7472 is below 0.90 |
| dot-layout/reduced-simple-ComponentExtraArrows_0001-1 | known difference | plain: plain width 2.0739 is not within 5% of the reference 1.9353; svg: svg width 157 is not within 5% of the reference 147 SSIM 0.6155 is below 0.90; dot: bb width 149.32 is not within 5% of the reference 139.34; xdot: bb width 149.32 is not within 5% of the reference 139.34; json: bb width 149.32 is not within 5% of the reference 139.34; png: png width 210 is not within 5% of the reference 196 SSIM 0.6685 is below 0.90 |
| dot-layout/reduced-simple-ComponentExtraArrows_0001-1-worst | known difference | svg: SSIM 0.7624 is below 0.90; png: SSIM 0.7895 is below 0.90 |
| dot-layout/reduced-state2-1 | known difference | svg: SSIM 0.6324 is below 0.90; png: SSIM 0.6729 is below 0.90 |
| dot-layout/reduced-state2-1-worst | known difference | svg: SSIM 0.7171 is below 0.90; png: SSIM 0.7435 is below 0.90 |
| dot-layout/reduced-state3-1-worst | known difference | plain: plain width 2.4149 is not within 5% of the reference 2.2344; svg: svg width 182 is not within 5% of the reference 169 SSIM 0.6828 is below 0.90; dot: bb width 173.87 is not within 5% of the reference 160.87; xdot: bb width 173.87 is not within 5% of the reference 160.87; json: bb width 173.87 is not within 5% of the reference 160.87; png: png width 243 is not within 5% of the reference 226 SSIM 0.7081 is below 0.90 |
| pprof/cpu | known difference | plain: plain width 28.245 is not within 5% of the reference 24.544; svg: svg width 2042 is not within 5% of the reference 1775 SSIM 0.8153 is below 0.90; dot: bb width 2033.6 is not within 5% of the reference 1767.1; xdot: bb width 2033.6 is not within 5% of the reference 1767.1; json: bb width 2033.6 is not within 5% of the reference 1767.1; png: png width 2723 is not within 5% of the reference 2367 SSIM 0.8381 is below 0.90 |
| pprof/cpu-diff | known difference | plain: plain width 24.319 is not within 5% of the reference 19.167; svg: svg width 1759 is not within 5% of the reference 1388 SSIM 0.7685 is below 0.90; dot: bb width 1751 is not within 5% of the reference 1380; xdot: bb width 1751 is not within 5% of the reference 1380; json: bb width 1751 is not within 5% of the reference 1380; png: png width 2346 is not within 5% of the reference 1851 SSIM 0.7953 is below 0.90 |
| pprof/cpu-focus | known difference | plain: plain width 11.397 is not within 5% of the reference 12.022; svg: svg width 829 is not within 5% of the reference 874 SSIM 0.8835 is below 0.90; dot: bb width 820.6 is not within 5% of the reference 865.6; xdot: bb width 820.6 is not within 5% of the reference 865.6; json: bb width 820.6 is not within 5% of the reference 865.6; png: png width 1106 is not within 5% of the reference 1166 SSIM 0.8954 is below 0.90 |
| pprof/heap-nodecount | known difference | svg: SSIM 0.8464 is below 0.90; png: SSIM 0.8638 is below 0.90 |
| chen-eer-diagram/entities-relationship-and-attributes-1 | known difference | plain: plain width 4.6543 is not within 5% of the reference 3.3385; svg: svg width 343 is not within 5% of the reference 248 SSIM 0.7404 is below 0.90; png: png width 458 is not within 5% of the reference 331 SSIM 0.7860 is below 0.90 |
| state-diagram/choice-fork-join-1 | known difference | svg: SSIM 0.8509 is below 0.90; png: SSIM 0.8642 is below 0.90 |
| vega-migration/ChenMovieAlias_Test-1 | known difference | plain: plain width 22.5 is not within 5% of the reference 20.408; svg: svg width 1628 is not within 5% of the reference 1477 SSIM 0.8694 is below 0.90; png: png width 2171 is not within 5% of the reference 1970 SSIM 0.8932 is below 0.90 |
| vega-migration/ChenMovieExtended_Test-1 | known difference | plain: plain width 22.918 is not within 5% of the reference 20.951; svg: svg width 1658 is not within 5% of the reference 1517 SSIM 0.8704 is below 0.90; png: png width 2211 is not within 5% of the reference 2023 SSIM 0.8931 is below 0.90 |
| vega-migration/ChenMovie_Test-1 | known difference | svg: SSIM 0.8046 is below 0.90; png: SSIM 0.8394 is below 0.90 |
| vega-nonreg/group2917-smetana_hide_state_plain_edges-1 | known difference | svg: SSIM 0.8785 is below 0.90; png: SSIM 0.8915 is below 0.90 |
| vega-nonreg/simple-A0004-1 | known difference | svg: SSIM 0.8743 is below 0.90; png: SSIM 0.8911 is below 0.90 |
| vega-nonreg/simple-ComponentExtraArrows_0001-1 | known difference | svg: SSIM 0.8178 is below 0.90; png: SSIM 0.8382 is below 0.90 |
| vega-scxml/state2-1 | known difference | svg: SSIM 0.8699 is below 0.90; png: SSIM 0.8921 is below 0.90 |
| vega-scxml/state3-1 | known difference | plain: plain height 5.7346 is not within 5% of the reference 6.0401; svg: SSIM 0.5920 is below 0.90; png: SSIM 0.6157 is below 0.90 |
| vega-svg/id-component_01-1 | known difference | plain: plain height 0.42083 is not within 5% of the reference 0.46307; svg: svg height 38 is not within 5% of the reference 41 SSIM 0.5905 is below 0.90; png: png height 51 is not within 5% of the reference 55 SSIM 0.6181 is below 0.90 |
| vega-svg/interactive-SVG0006_Svek-1 | known difference | plain: plain height 2.7083 is not within 5% of the reference 3.0929; svg: svg height 203 is not within 5% of the reference 231 SSIM 0.8362 is below 0.90; png: png height 271 is not within 5% of the reference 308 SSIM 0.8604 is below 0.90 |
| gopuml-clusters/vega-scxml-state3-1 | known difference | plain: plain height 4.947 is not within 5% of the reference 4.1137; svg: svg height 364 is not within 5% of the reference 304 SSIM 0.4358 is below 0.90; png: png height 486 is not within 5% of the reference 406 SSIM 0.5025 is below 0.90 |
| cli/other-engine | not supported yet |  |
| cli/default-attribute-flag | not supported yet |  |
