// Package testkit holds what the tests of several packages share: golden files and the pairs of schemas in
// testdata/pairs. It is not part of the library.
package testkit

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/polestorm/gosqldiffgo/schema"
	"github.com/polestorm/gosqldiffgo/sqlread"
)

var update = flag.Bool("update", false, "rewrite the golden files")

// Golden compares text with a golden file; the flag -update writes the file anew.
func Golden(t *testing.T, path, got string) {
	t.Helper()
	if *update {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v (run the test with -update to write it)", err)
	}
	if w := strings.ReplaceAll(string(want), "\r\n", "\n"); w != got {
		t.Errorf("%s differs from the result; run with -update and review the difference\n%s", path, FirstDifference(w, got))
	}
}

// FirstDifference names the first line in which two texts differ.
func FirstDifference(want, got string) string {
	w, g := strings.Split(want, "\n"), strings.Split(got, "\n")
	for i := 0; i < len(w) || i < len(g); i++ {
		a, b := "", ""
		if i < len(w) {
			a = w[i]
		}
		if i < len(g) {
			b = g[i]
		}
		if a != b {
			return fmt.Sprintf("line %d\n want: %s\n  got: %s", i+1, a, b)
		}
	}
	return ""
}

// Pair is a pair of schemas from testdata/pairs: the old one and the new one, written for SQLite.
type Pair struct {
	Name     string
	Dir      string
	OldSQL   string
	NewSQL   string
	DataSQL  string // rows for the old schema, as INSERT statements
	Old, New *schema.Schema
}

// Pairs reads the pairs under root (the path of testdata/pairs from the test's directory), in the order of
// their names.
func Pairs(t testing.TB, root string) []Pair {
	t.Helper()
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	var out []Pair
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		p := Pair{Name: e.Name(), Dir: filepath.Join(root, e.Name())}
		p.OldSQL, p.Old = read(t, filepath.Join(p.Dir, "old.sql"))
		p.NewSQL, p.New = read(t, filepath.Join(p.Dir, "new.sql"))
		if data, err := os.ReadFile(filepath.Join(p.Dir, "data.sql")); err == nil {
			p.DataSQL = string(data)
		}
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	if len(out) == 0 {
		t.Fatalf("no pairs under %s", root)
	}
	return out
}

func read(t testing.TB, path string) (string, *schema.Schema) {
	t.Helper()
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	res, err := sqlread.Read(src, sqlread.Options{Engine: schema.SQLite})
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	if w := res.Warnings(); len(w) > 0 {
		t.Fatalf("%s: the reader has warnings: %v", path, w)
	}
	return string(src), res.Schema
}

// Corpus reads a script of the corpus in sqlread/testdata; root is the path of that directory.
func Corpus(t testing.TB, root, name string, engine schema.Engine) *schema.Schema {
	t.Helper()
	src, err := os.ReadFile(filepath.Join(root, name+".sql"))
	if err != nil {
		t.Fatal(err)
	}
	res, err := sqlread.Read(src, sqlread.Options{Engine: engine})
	if err != nil {
		t.Fatal(err)
	}
	return res.Schema
}

// CorpusFiles lists the scripts of the corpus with their engines.
var CorpusFiles = []struct {
	Name   string
	Engine schema.Engine
}{
	{"chinook/sqlite", schema.SQLite}, {"chinook/mysql", schema.MySQL}, {"chinook/postgresql", schema.PostgreSQL},
	{"sakila/sqlite", schema.SQLite}, {"sakila/mysql", schema.MySQL}, {"sakila/postgresql", schema.PostgreSQL},
}
