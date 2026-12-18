// SPDX-License-Identifier: MIT
// Provenance: observed dot 16.1.0

package label

import (
	"reflect"
	"testing"
)

func text(lines []Line) []string {
	var out []string
	for _, l := range lines {
		out = append(out, l.Text)
	}
	return out
}

// The expected texts are those the reference draws for the same labels.
func TestExpandMatchesReference(t *testing.T) {
	node := Object{Graph: "G", Node: "a"}
	edge := Object{Graph: "G", Edge: true, Tail: "a", Head: "b", DirectedEdgeName: true}
	graph := Object{Graph: "G"}
	tests := []struct {
		obj  Object
		src  string
		want string
	}{
		{node, `\N in \G`, "a in G"},
		{node, `\L|\E|\T|\H`, "L||T|H"},
		{edge, `\E \T \H \G \N`, "a->b a b G N"},
		{Object{Graph: "U", Edge: true, Tail: "a", Head: "b"}, `\E`, "a--b"},
		{edge, `\L|\N`, "L|N"},
		{graph, `\N|\G|\E|\T|\H|\L|end\\`, `N|G||T|H|L|end\`},
		{Object{Graph: "cluster_s"}, `\G`, "cluster_s"},
		{node, `x\\y \x \q end`, `x\y x q end`},
		{node, `x\\`, `x\`},
		{node, `\\N`, `\N`},
	}
	for _, tt := range tests {
		lines := Lines(Expand(tt.src, tt.obj))
		var got string
		for i, l := range lines {
			if i > 0 {
				got += "/"
			}
			got += l.Text
		}
		if got != tt.want {
			t.Errorf("%q for %+v: %q, want %q", tt.src, tt.obj, got, tt.want)
		}
	}
}

func TestLines(t *testing.T) {
	tests := []struct {
		src  string
		want []Line
	}{
		{`left\lright\rcenter\n`, []Line{{"left", Left}, {"right", Right}, {"center", Center}}},
		{`two\nlines`, []Line{{"two", Center}, {"lines", Center}}},
		{`tail\l`, []Line{{"tail", Left}}},
		{`trail\n\n`, []Line{{"trail", Center}, {"", Center}}},
		{"real\nnewline", []Line{{"real", Center}, {"newline", Center}}},
		{``, nil},
	}
	for _, tt := range tests {
		if got := Lines(tt.src); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("Lines(%q) = %+v, want %+v", tt.src, got, tt.want)
		}
	}
}

func TestDefaultNodeLabel(t *testing.T) {
	got := text(Lines(Expand(`\N`, Object{Graph: "G", Node: "a"})))
	if !reflect.DeepEqual(got, []string{"a"}) {
		t.Errorf("default label of a: %q", got)
	}
}

func TestRecordFields(t *testing.T) {
	for _, tc := range []struct {
		s    string
		want []Record
	}{
		{`a\|b| c |`, []Record{{Text: `a\|b`}, {Text: "c"}, {Text: " "}}},
		{` left | { top | bottom } | right `, []Record{
			{Text: "left"}, {Fields: []Record{{Text: "top"}, {Text: "bottom"}}}, {Text: "right"},
		}},
		{`\ \{\<x\>\}\ |a  b|\\|`, []Record{{Text: `\ \{\<x\>\}\ `}, {Text: "a b"}, {Text: `\\`}, {Text: " "}}},
	} {
		got, err := ParseRecord(tc.s)
		if err != nil || !reflect.DeepEqual(got.Fields, tc.want) {
			t.Errorf("ParseRecord(%q) = %+v, %v, want %+v", tc.s, got, err, tc.want)
		}
	}
	for _, s := range []string{"a|{b", "a}", "{a}b", "a{b}", "<port>a", "{a|<p>b}"} {
		if _, err := ParseRecord(s); err == nil {
			t.Errorf("accepted %q", s)
		}
	}
}

func TestRecordEscapes(t *testing.T) {
	obj := Object{Node: "a|b"}
	r, err := ParseRecord(`\N|\{\|x\}\ny`)
	if err != nil || len(r.Fields) != 2 {
		t.Fatalf("got %+v, %v", r, err)
	}
	for i, want := range [][]string{{"a|b"}, {"{|x}", "y"}} {
		if got := text(Lines(Expand(r.Fields[i].Text, obj))); !reflect.DeepEqual(got, want) {
			t.Errorf("field %d = %q, want %q", i, got, want)
		}
	}
	if got := text(Lines(Expand(`{a|b}`, obj))); !reflect.DeepEqual(got, []string{"{a|b}"}) {
		t.Errorf("ordinary label = %q", got)
	}
}
