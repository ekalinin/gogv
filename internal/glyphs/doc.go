// SPDX-License-Identifier: MIT
// Provenance: original

// Package glyphs holds the outlines drawn by the PNG writer.
package glyphs

import _ "embed"

//go:generate go run ../../tools/fontmetrics -outlines outlines.gz

//go:embed outlines.gz
var outlines []byte
