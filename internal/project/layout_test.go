package project

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// TestRootFiles: w katalogu głównym leżą najwyżej LICENSE, NOTICE, README.md i go.mod (go.sum tylko przy
// zależnościach); pliki ukryte się nie liczą. Szkielet docs/ i requirements/ jest na miejscu.
// REQ: API-002
func TestRootFiles(t *testing.T) {
	allowed := []string{"LICENSE", "NOTICE", "README.md", "go.mod"}
	if strings.Contains(readFile(t, "go.mod"), "require") {
		allowed = append(allowed, "go.sum")
	}
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		if !slices.Contains(allowed, e.Name()) {
			t.Errorf("file %s does not belong in the repository root (allowed: %v)", e.Name(), allowed)
		}
	}
	for _, p := range []string{
		"LICENSE", "NOTICE", "README.md", "go.mod",
		"docs/adr/0001-scope-and-acceptance.md", "docs/adr/open-questions.md",
		"docs/roadmap.md", "docs/testing.md", "docs/test-log.md", "docs/provenance.md",
		"docs/CHANGELOG.md", "docs/errors.md", "requirements/README.md", ".github/workflows/test.yml",
	} {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("missing %s", p)
		}
	}
	license := readFile(t, "LICENSE")
	if !strings.Contains(license, "Apache License") || !strings.Contains(license, "Version 2.0") {
		t.Error("LICENSE is not the Apache License 2.0")
	}
}

// modules zwraca ścieżki wszystkich go.mod w repozytorium.
func modules(t *testing.T) []string {
	var mods []string
	filepath.WalkDir(".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() && (p == "out" || (strings.HasPrefix(d.Name(), ".") && p != ".")) {
			return filepath.SkipDir
		}
		if !d.IsDir() && d.Name() == "go.mod" {
			mods = append(mods, p)
		}
		return nil
	})
	if len(mods) == 0 {
		t.Fatal("no go.mod found")
	}
	return mods
}

// TestGoVersion: każdy go.mod w repozytorium (moduł główny, cmd/, tools/) ma „go 1.26”; CI testuje na 1.26
// i bieżącym wydaniu.
// REQ: API-003
func TestGoVersion(t *testing.T) {
	for _, m := range modules(t) {
		if !slices.Contains(strings.Split(readFile(t, m), "\n"), "go 1.26") {
			t.Errorf("%s: want the line \"go 1.26\"", m)
		}
	}
	if !strings.Contains(readFile(t, ".github/workflows/test.yml"), `go: ["1.26", "stable"]`) {
		t.Error(`CI does not test on ["1.26", "stable"]`)
	}
}

// TestDependencies: moduł główny nie ma żadnej zależności (ADR 0002 pkt 1): sterowniki baz i biblioteki
// rodziny potrzebne tylko narzędziom są w modułach tools/ i cmd/. W każdym module zależność od rodziny go*go
// musi być wydanym tagiem, nie pseudo-wersją.
// REQ: SAFE-001
func TestDependencies(t *testing.T) {
	for _, m := range modules(t) {
		for _, line := range strings.Split(readFile(t, m), "\n") {
			f := strings.Fields(line)
			if len(f) >= 2 && f[0] == "require" && f[1] != "(" {
				f = f[1:]
			}
			if len(f) >= 2 && f[0] == "replace" {
				// moduły narzędzi wskazują bibliotekę w tym samym repozytorium
				if !strings.HasPrefix(f[len(f)-1], "..") {
					t.Errorf("%s: replace to %s; only the library of this repository may be replaced", m, f[len(f)-1])
				}
				continue
			}
			if len(f) < 2 || !strings.Contains(f[0], "/") || f[0] == "module" || strings.HasPrefix(f[0], "//") {
				continue
			}
			if m == "go.mod" {
				t.Errorf("go.mod requires %s; the library has no dependencies", f[0])
			}
			family := strings.HasPrefix(f[0], "github.com/polestorm/") && !strings.HasPrefix(f[0], "github.com/polestorm/gosqldiffgo")
			if family && (strings.Contains(f[1], "-0.") || strings.Count(f[1], "-") >= 2) {
				t.Errorf("%s requires %s at %s; only a released tag is allowed", m, f[0], f[1])
			}
		}
	}
}

// libraryFiles woła fn dla każdego pliku biblioteki: bez testów, internal/project, cmd/, tools/ i testdata.
func libraryFiles(t *testing.T, fn func(path string)) {
	n := 0
	filepath.WalkDir(".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if p == "out" || p == "tools" || p == "cmd" || p == "examples" || p == "testdata" ||
				strings.HasSuffix(p, "/testdata") || p == filepath.Join("internal", "project") ||
				(strings.HasPrefix(d.Name(), ".") && p != ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(p, ".go") && !strings.HasSuffix(p, "_test.go") {
			n++
			fn(p)
		}
		return nil
	})
	if n == 0 {
		t.Error("no library files found")
	}
}

// TestImports: pakiety biblioteki importują tylko bibliotekę standardową i własny moduł; nie importują cgo,
// sieci, procesów, unsafe ani os. Sterownik bazy podaje wywołujący (K8).
// REQ: SAFE-002
func TestImports(t *testing.T) {
	forbidden := map[string]bool{
		"C": true, "net": true, "os": true, "os/exec": true, "syscall": true, "unsafe": true, "plugin": true,
	}
	fset := token.NewFileSet()
	libraryFiles(t, func(p string) {
		f, err := parser.ParseFile(fset, p, nil, parser.ImportsOnly)
		if err != nil {
			t.Error(err)
			return
		}
		for _, imp := range f.Imports {
			path, _ := strconv.Unquote(imp.Path.Value)
			first, _, _ := strings.Cut(path, "/")
			switch {
			case forbidden[path] || strings.HasPrefix(path, "net/"):
				t.Errorf("%s imports %s", p, path)
			case strings.Contains(first, ".") && !strings.HasPrefix(path, "github.com/polestorm/gosqldiffgo/"):
				t.Errorf("%s imports %s, outside the module", p, path)
			}
		}
	})
}

// TestCodesDocumented: kody błędów, uwag i zmian w kodzie i w docs/errors.md są te same.
// REQ: API-004
func TestCodesDocumented(t *testing.T) {
	const groups = `(?:schema|sqlread|note|change|ddl|livedb|report)`
	code := regexp.MustCompile(`= "(` + groups + `\.[a-z-]+)"`)
	doc := regexp.MustCompile("`(" + groups + "\\.[a-z-]+)`")
	inCode, inDoc := map[string]bool{}, map[string]bool{}
	libraryFiles(t, func(p string) {
		for _, m := range code.FindAllStringSubmatch(readFile(t, p), -1) {
			inCode[m[1]] = true
		}
	})
	for _, m := range doc.FindAllStringSubmatch(readFile(t, "docs/errors.md"), -1) {
		inDoc[m[1]] = true
	}
	if len(inCode) < 15 {
		t.Fatalf("only %d codes found in the code", len(inCode))
	}
	for c := range inCode {
		if !inDoc[c] {
			t.Errorf("%s is not described in docs/errors.md", c)
		}
	}
	for c := range inDoc {
		if !inCode[c] {
			t.Errorf("docs/errors.md describes %s, which the code does not have", c)
		}
	}
}
