package project

import (
	"io/fs"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// prefixRow to wiersz tabeli prefiksów w requirements/README.md, np. "| `SCH` | `schema.md` | ...".
var prefixRow = regexp.MustCompile("^\\| `([A-Z]{2,5})` \\|")

// anyID to wszystko, co wygląda jak identyfikator wymagania; w wierszu „REQ:” każde takie słowo musi być
// zdefiniowane, także gdy jego prefiksu nie ma w tabeli.
var anyID = regexp.MustCompile(`\b[A-Z]{2,5}-\d{3}\b`)

// TestRequirementsCovered: każde przyjęte wymaganie z requirements/ ma test, a każde odwołanie „REQ:” wskazuje
// istniejące wymaganie (przyjęte albo szkic). Wiersz „Status: szkic” albo „Status: przyjęte” dotyczy tabel pod
// nim, do następnego takiego wiersza (requirements/README.md). Przeniesiony z goslogicgo (tam z gozipgo).
// REQ: API-001
func TestRequirementsCovered(t *testing.T) {
	prefixes := map[string]bool{}
	for _, line := range strings.Split(readFile(t, "requirements/README.md"), "\n") {
		if m := prefixRow.FindStringSubmatch(line); m != nil {
			prefixes[m[1]] = true
		}
	}
	if len(prefixes) == 0 {
		t.Fatal("no prefixes in requirements/README.md")
	}

	accepted := map[string]bool{} // identyfikator → czy przyjęty
	withdrawn := map[string]bool{}
	docs, _ := filepath.Glob("requirements/*.md")
	for _, doc := range docs {
		if filepath.Base(doc) == "README.md" {
			continue
		}
		status := ""
		for _, line := range strings.Split(readFile(t, doc), "\n") {
			if s, ok := strings.CutPrefix(line, "Status: "); ok {
				status = strings.TrimSpace(s)
				if status != "szkic" && status != "przyjęte" && status != "wycofane" {
					t.Errorf("%s: unknown status %q", doc, status)
				}
				continue
			}
			id := anyID.FindString(line)
			if id == "" || !strings.HasPrefix(line, "| "+id+" |") {
				continue
			}
			if !prefixes[id[:strings.IndexByte(id, '-')]] {
				t.Errorf("%s: %s has a prefix that is not in requirements/README.md", doc, id)
			}
			if status == "" {
				t.Errorf("%s: %s is defined before any Status line", doc, id)
			}
			if _, dup := accepted[id]; dup {
				t.Errorf("requirement %s is defined twice", id)
			}
			accepted[id] = status == "przyjęte"
			withdrawn[id] = status == "wycofane"
		}
	}

	var sources []string
	filepath.WalkDir(".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if p == "out" || (strings.HasPrefix(d.Name(), ".") && p != ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(p, "_test.go") {
			sources = append(sources, p)
		}
		return nil
	})
	used := map[string]bool{}
	for _, f := range sources {
		for _, line := range strings.Split(readFile(t, f), "\n") {
			i := strings.Index(line, "REQ:")
			// w tym pliku odwołaniem jest tylko komentarz, nie literał w kodzie testu
			if i < 0 || filepath.Base(f) == "requirements_test.go" && !strings.Contains(line, "// REQ:") {
				continue
			}
			for _, id := range anyID.FindAllString(line[i:], -1) {
				used[id] = true
				if _, ok := accepted[id]; !ok {
					t.Errorf("%s refers to unknown requirement %s", f, id)
				}
				if withdrawn[id] {
					t.Errorf("%s refers to withdrawn requirement %s", f, id)
				}
			}
		}
	}
	var ids []string
	for id := range accepted {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	nAccepted, nDraft := 0, 0
	for _, id := range ids {
		if withdrawn[id] {
			continue
		}
		if !accepted[id] {
			nDraft++
			continue
		}
		nAccepted++
		if !used[id] {
			t.Errorf("accepted requirement %s has no test", id)
		}
	}
	t.Logf("requirements: %d accepted, %d draft; %d referenced by tests", nAccepted, nDraft, len(used))
}
