// SPDX-License-Identifier: MIT
// Provenance: original

package conformance_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ekalinin/gogv/internal/conformance"
)

type loadedCorpus struct {
	conformance.Corpus
	cases  []conformance.Case
	source string
}

// loadCorpora checks the full harvest before comparing any graphs. A local
// run without a pin can use whatever corpora the developer has collected.
func loadCorpora(root, version string, originals, clusters int) ([]loadedCorpus, error) {
	full := version != "" || originals != 0 || clusters != 0
	if full && (version == "" || originals < 1 || clusters < 1) {
		return nil, fmt.Errorf("full conformance requires a gopuml version and both case counts")
	}
	counts := map[string]int{"gopuml": originals, "gopuml-clusters": clusters}
	var loaded []loadedCorpus
	for _, c := range conformance.Corpora {
		dir := filepath.Join(root, c.Cases)
		cases, err := conformance.LoadCases(dir)
		if c.Optional && !full && (err != nil || len(cases) == 0) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("corpus %s: %w", c.Name, err)
		}
		if len(cases) == 0 {
			return nil, fmt.Errorf("corpus %s: no cases in %s", c.Name, dir)
		}
		source, err := os.ReadFile(filepath.Join(dir, "SOURCE"))
		src := strings.TrimSpace(string(source))
		if want, harvested := counts[c.Name]; full && harvested {
			if len(cases) != want {
				return nil, fmt.Errorf("corpus %s: case count %d, want %d", c.Name, len(cases), want)
			}
			if err != nil {
				return nil, fmt.Errorf("corpus %s: expected gopuml %s: %w", c.Name, version, err)
			}
			if src != "gopuml "+version {
				return nil, fmt.Errorf("corpus %s: source %q, want gopuml %s", c.Name, src, version)
			}
			for _, input := range cases {
				ref, err := conformance.ReadReference(filepath.Join(root, c.References), input.ID)
				if err != nil {
					return nil, fmt.Errorf("corpus %s: %s: %w", c.Name, input.ID, err)
				}
				// Run compares only the formats listed in the metadata.
				for _, format := range []string{"canon", "plain", "svg"} {
					if _, ok := ref[format]; !ok {
						return nil, fmt.Errorf("corpus %s: %s: missing %s reference", c.Name, input.ID, format)
					}
				}
			}
		}
		loaded = append(loaded, loadedCorpus{c, cases, src})
	}
	return loaded, nil
}

func writeInput(t *testing.T, path, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

// testCorpora makes two originals and one cluster variant.
func testCorpora(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, c := range conformance.Corpora {
		dir := filepath.Join(root, c.Cases)
		if c.Optional {
			writeInput(t, filepath.Join(dir, "SOURCE"), "gopuml v0.3.0\n")
		}
		names := []string{"a"}
		if c.Name == "gopuml" {
			names = append(names, "b")
		}
		for _, name := range names {
			id := "graphs/" + name
			writeInput(t, filepath.Join(dir, id+".gv"), "digraph { "+name+" }")
			ref := conformance.Reference{"canon": {}}
			if c.Optional {
				ref["plain"] = conformance.Result{}
				ref["svg"] = conformance.Result{}
			}
			if err := conformance.WriteReference(filepath.Join(root, c.References), id, ref); err != nil {
				t.Fatal(err)
			}
		}
	}
	return root
}

func TestHarvestedReferences(t *testing.T) {
	for _, c := range conformance.Corpora {
		if !c.Optional {
			continue
		}
		for _, format := range []string{"canon", "plain", "svg"} {
			for _, missing := range []string{"file", "metadata"} {
				t.Run(c.Name+"/"+format+"/"+missing, func(t *testing.T) {
					root := testCorpora(t)
					dir := filepath.Join(root, c.References)
					const id = "graphs/a"
					if missing == "file" {
						if err := os.Remove(filepath.Join(dir, id+"."+format)); err != nil {
							t.Fatal(err)
						}
					} else {
						ref, err := conformance.ReadReference(dir, id)
						if err != nil {
							t.Fatal(err)
						}
						delete(ref, format)
						if err := conformance.WriteReference(dir, id, ref); err != nil {
							t.Fatal(err)
						}
					}
					_, err := loadCorpora(root, "v0.3.0", 2, 1)
					if err == nil || !strings.Contains(err.Error(), c.Name) || !strings.Contains(err.Error(), id) || !strings.Contains(err.Error(), format) {
						t.Errorf("got %v, want %s, %s and %s", err, c.Name, id, format)
					}
				})
			}
		}
	}
}

func TestFullCorpora(t *testing.T) {
	got, err := loadCorpora(testCorpora(t), "v0.3.0", 2, 1)
	if err != nil || len(got) != 3 {
		t.Fatalf("got %d corpora, error %v", len(got), err)
	}
	for _, c := range conformance.Corpora {
		if !c.Optional {
			continue
		}
		for _, tc := range []struct {
			name, want string
			change     func(dir string) error
		}{
			{"missing", c.Cases, func(dir string) error { return os.Rename(dir, dir+".old") }},
			{"empty", "no cases", func(dir string) error { return os.RemoveAll(filepath.Join(dir, "graphs")) }},
			{"unreadable", "broken.gv", func(dir string) error { return os.Symlink("missing", filepath.Join(dir, "graphs/broken.gv")) }},
			{"no source", "gopuml v0.3.0", func(dir string) error { return os.Remove(filepath.Join(dir, "SOURCE")) }},
			{"wrong version", "gopuml v0.3.0", func(dir string) error {
				return os.WriteFile(filepath.Join(dir, "SOURCE"), []byte("gopuml v0.2.0"), 0o644)
			}},
			{"local", "gopuml v0.3.0", func(dir string) error {
				return os.WriteFile(filepath.Join(dir, "SOURCE"), []byte("gopuml abc local"), 0o644)
			}},
		} {
			t.Run(c.Name+"/"+tc.name, func(t *testing.T) {
				root := testCorpora(t)
				if err := tc.change(filepath.Join(root, c.Cases)); err != nil {
					t.Fatal(err)
				}
				_, err := loadCorpora(root, "v0.3.0", 2, 1)
				if err == nil || !strings.Contains(err.Error(), "corpus "+c.Name+":") || !strings.Contains(err.Error(), tc.want) {
					t.Errorf("got %v, want %s error containing %q", err, c.Name, tc.want)
				}
			})
		}
	}
	for _, tc := range []struct {
		originals, clusters int
		want                string
	}{
		{3, 1, "corpus gopuml: case count 2, want 3"},
		{2, 2, "corpus gopuml-clusters: case count 1, want 2"},
	} {
		_, err := loadCorpora(testCorpora(t), "v0.3.0", tc.originals, tc.clusters)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("got %v, want %q", err, tc.want)
		}
	}
}
