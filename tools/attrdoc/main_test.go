// SPDX-License-Identifier: MIT
// Provenance: original

package main

import "testing"

func TestAttributeName(t *testing.T) {
	for _, tt := range []struct {
		name string
		want bool
	}{
		{"nslimit", true},
		{"nslimit1", true},
		{"_background", true},
		{"1", false},
		{"1name", false},
	} {
		if got := nameRE.MatchString(tt.name); got != tt.want {
			t.Errorf("nameRE.MatchString(%q) = %v, want %v", tt.name, got, tt.want)
		}
	}
}
