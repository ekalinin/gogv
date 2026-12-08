// SPDX-License-Identifier: MIT
// Provenance: original

// Package textmetrics measures text with advance-width tables of the
// Liberation fonts, which are metrically compatible with Times New Roman,
// Arial and Courier New. The tables are generated from the fonts by
// tools/fontmetrics. PNG draws a subset of the Liberation 2.1.5 outlines
// under the SIL Open Font License 1.1. Text size is independent of host fonts.
package textmetrics

//go:generate go run ../../tools/fontmetrics -out tables.go
