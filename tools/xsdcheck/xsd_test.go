package xsdcheck

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/polestorm/gosqldiffgo/ddl"
	"github.com/polestorm/gosqldiffgo/diff"
	"github.com/polestorm/gosqldiffgo/report"
	"github.com/polestorm/gosqldiffgo/schema"
	"github.com/polestorm/gosqldiffgo/sqlread"
	"github.com/polestorm/goxsdgo/xsd"
)

func compile(t *testing.T) *xsd.Set {
	t.Helper()
	set, err := xsd.Compile(fstest.MapFS{"report.xsd": {Data: []byte(report.XSD)}}, "report.xsd")
	if err != nil {
		t.Fatalf("the schema of the report does not compile: %v", err)
	}
	return set
}

func validate(t *testing.T, set *xsd.Set, doc []byte) []xsd.Error {
	t.Helper()
	errs, err := set.Validate(bytes.NewReader(doc))
	if err != nil {
		t.Fatal(err)
	}
	return errs
}

// TestGoldenReportsAreValid: każdy wzorzec raportu w testdata/pairs jest poprawny względem report.xsd.
func TestGoldenReportsAreValid(t *testing.T) {
	set := compile(t)
	files, _ := filepath.Glob("../../testdata/pairs/*/report.*.xml")
	if len(files) < 39 {
		t.Fatalf("%d reports found", len(files))
	}
	for _, f := range files {
		doc, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range validate(t, set, doc) {
			t.Errorf("%s:%d: %s %s", f, e.Line, e.Code, e.Message)
		}
	}
}

// TestOtherReportsAreValid: raport bez skryptu, bez silnika, pusty, z uwagami i z trudnymi znakami.
func TestOtherReportsAreValid(t *testing.T) {
	set := compile(t)
	read := func(e schema.Engine, src string) *schema.Schema {
		res, err := sqlread.Read([]byte(src), sqlread.Options{Engine: e})
		if err != nil {
			t.Fatal(err)
		}
		return res.Schema
	}
	old := read(schema.MySQL, "create table `a<b&c` (id int primary key, `q\"x` enum('a','b') default 'a', n int, check (n < 5 and n > 0));")
	new := read(schema.MySQL, "create table `a<b&c` (id int primary key, n bigint);")
	docs := map[string][]byte{
		"empty":          report.New(diff.Compare(nil, nil, diff.Options{}), nil).XML(),
		"no script":      report.New(diff.Compare(old, new, diff.Options{}), nil).XML(),
		"other engine":   nil,
		"hand-made":      (&report.Report{Class: "safe", Changes: []report.Change{{ID: 1, Code: "change.table-add", Class: "safe", Table: "t\x01"}}}).XML(),
		"all statements": nil,
	}
	for _, e := range schema.Engines {
		res := diff.Compare(old, new, diff.Options{Engine: e})
		sc, _ := ddl.Alter(res, ddl.Options{Destructive: true})
		docs["all statements "+string(e)] = report.New(res, sc).XML()
	}
	for name, doc := range docs {
		if doc == nil {
			continue
		}
		for _, e := range validate(t, set, doc) {
			t.Errorf("%s: line %d: %s %s\n%s", name, e.Line, e.Code, e.Message, doc)
		}
	}
}

// TestSchemaRejects: schemat nie jest pusty formalnie: odrzuca nieznaną klasę, brak podsumowania, zły kod
// i powtórzony numer zmiany.
func TestSchemaRejects(t *testing.T) {
	set := compile(t)
	good := string((&report.Report{Class: "safe", Safe: 2, Changes: []report.Change{
		{ID: 1, Code: "change.table-add", Class: "safe", Table: "a"}, {ID: 2, Code: "change.table-add", Class: "safe", Table: "b"}}}).XML())
	if errs := validate(t, set, []byte(good)); len(errs) != 0 {
		t.Fatalf("the base document: %v", errs)
	}
	for name, bad := range map[string]string{
		"unknown class":  strings.Replace(good, `class="safe" table="a"`, `class="harmless" table="a"`, 1),
		"no summary":     good[:strings.Index(good, "  <summary")] + good[strings.Index(good, "  <changes>"):],
		"bad code":       strings.Replace(good, `code="change.table-add" class="safe" table="a"`, `code="Table Add" class="safe" table="a"`, 1),
		"repeated id":    strings.Replace(good, `id="2"`, `id="1"`, 1),
		"other version":  strings.Replace(good, `version="1"`, `version="2"`, 1),
		"unknown engine": strings.Replace(good, `version="1"`, `version="1" engine="oracle"`, 1),
	} {
		if bad == good {
			t.Fatalf("%s: the document was not changed", name)
		}
		if errs := validate(t, set, []byte(bad)); len(errs) == 0 {
			t.Errorf("%s: the schema accepts the document", name)
		}
	}
}
