package diff

import (
	"strings"
	"testing"

	"github.com/polestorm/gosqldiffgo/internal/testkit"
	"github.com/polestorm/gosqldiffgo/schema"
)

func render(res *Result) string {
	out := res.String()
	for _, c := range res.Changes {
		if c.Reason == "" {
			out += "NO REASON: " + c.String() + "\n"
		}
	}
	if len(res.Notes) > 0 {
		out += "--- notes\n" + strings.Join(res.Notes, "\n") + "\n"
	}
	return out
}

// TestPairs: każda para wzorców daje listę zmian zapisaną we wzorcu, osobno dla każdego silnika; każda zmiana
// ma kod, klasę i uzasadnienie klasy; dwa przebiegi dają to samo.
// REQ: DIFF-001 DIFF-002 DIFF-005
func TestPairs(t *testing.T) {
	for _, p := range testkit.Pairs(t, "../testdata/pairs") {
		for _, e := range schema.Engines {
			res := Compare(p.Old, p.New, Options{Engine: e})
			got := render(res)
			testkit.Golden(t, p.Dir+"/changes."+string(e)+".txt", got)
			if again := render(Compare(p.Old, p.New, Options{Engine: e})); again != got {
				t.Errorf("%s %s: two runs differ", p.Name, e)
			}
			for _, c := range res.Changes {
				if !strings.HasPrefix(c.Code, "change.") || c.Table == "" || c.Reason == "" {
					t.Errorf("%s %s: incomplete change %+v", p.Name, e, c)
				}
			}
		}
	}
}

// TestSame: schemat porównany z samym sobą nie daje zmian, także zapisany inaczej (para 13) i także po
// przeniesieniu na inny silnik (korpus Chinook i Sakila na każdym z trzech silników).
// REQ: DIFF-004
func TestSame(t *testing.T) {
	for _, p := range testkit.Pairs(t, "../testdata/pairs") {
		for _, e := range schema.Engines {
			if res := Compare(p.Old, p.Old, Options{Engine: e}); len(res.Changes) != 0 {
				t.Errorf("%s %s: a schema differs from itself:\n%s", p.Name, e, res)
			}
			if p.Name == "13-same" {
				if res := Compare(p.Old, p.New, Options{Engine: e}); len(res.Changes) != 0 {
					t.Errorf("%s %s: two spellings of one schema differ:\n%s", p.Name, e, res)
				}
			}
		}
	}
	for _, c := range testkit.CorpusFiles {
		s := testkit.Corpus(t, "../sqlread/testdata", c.Name, c.Engine)
		for _, e := range schema.Engines {
			if res := Compare(s, s, Options{Engine: e}); len(res.Changes) != 0 {
				t.Errorf("%s as %s: a schema differs from itself:\n%s", c.Name, e, res)
			}
		}
		if res := Compare(s, s, Options{}); res.Engine != c.Engine || len(res.Changes) != 0 {
			t.Errorf("%s: engine %q, changes:\n%s", c.Name, res.Engine, res)
		}
	}
}

// TestEmptySides: brak schematu to schemat pusty; wszystko dochodzi albo wszystko znika.
// REQ: DIFF-001
func TestEmptySides(t *testing.T) {
	s := testkit.Corpus(t, "../sqlread/testdata", "chinook/sqlite", schema.SQLite)
	res := Compare(nil, s, Options{})
	if len(res.Changes) != 11 || res.Class() != Safe || res.Count(Safe) != 11 {
		t.Errorf("from nothing: %d changes, class %s", len(res.Changes), res.Class())
	}
	res = Compare(s, nil, Options{})
	if len(res.Changes) != 11 || res.Class() != Destructive || res.Count(Destructive) != 11 {
		t.Errorf("to nothing: %d changes, class %s", len(res.Changes), res.Class())
	}
	if res := Compare(nil, nil, Options{}); len(res.Changes) != 0 || res.Class() != Safe || res.Engine != "" {
		t.Errorf("nothing to nothing: %v", res.Changes)
	}
}

// TestRenameHint: przemianowania nie zgadujemy; jedyna para „znika i dochodzi” tego samego typu dostaje
// wskazówkę, a dwie takie pary już nie.
// REQ: DIFF-003
func TestRenameHint(t *testing.T) {
	table := func(cols ...string) *schema.Schema {
		tb := &schema.Table{Name: "t"}
		for _, c := range cols {
			name, typ, _ := strings.Cut(c, " ")
			tb.Columns = append(tb.Columns, &schema.Column{Name: name, Type: schema.ParseNative(schema.SQLite, typ)})
		}
		return &schema.Schema{Engine: schema.SQLite, Tables: []*schema.Table{tb}}
	}
	res := Compare(table("id int", "surname text"), table("id int", "last_name text"), Options{})
	if len(res.Changes) != 2 || res.Changes[0].Code != ColumnAdd || res.Changes[0].Rename != "surname" ||
		res.Changes[1].Code != ColumnDrop || res.Changes[1].Rename != "last_name" || res.Class() != Destructive {
		t.Errorf("one pair:\n%s", res)
	}
	res = Compare(table("id int", "a text", "b text"), table("id int", "c text", "d text"), Options{})
	for _, c := range res.Changes {
		if c.Rename != "" {
			t.Errorf("two pairs: a hint on %s", c)
		}
	}
	res = Compare(table("id int", "a text"), table("id int", "b int"), Options{})
	for _, c := range res.Changes {
		if c.Rename != "" {
			t.Errorf("another type: a hint on %s", c)
		}
	}
	for _, p := range testkit.Pairs(t, "../testdata/pairs") {
		if p.Name != "11-rename-table" {
			continue
		}
		res := Compare(p.Old, p.New, Options{})
		if len(res.Changes) != 2 || res.Changes[0].Code != TableAdd || res.Changes[0].Rename != "client" || res.Changes[1].Rename != "customer" {
			t.Errorf("a renamed table:\n%s", res)
		}
	}
}

// TestTypeChange: ocena zmiany typu.
// REQ: DIFF-002
func TestTypeChange(t *testing.T) {
	cases := []struct {
		old, new string
		want     Class
	}{
		{"varchar(10)", "varchar(20)", Safe}, {"varchar(10)", "text", Safe}, {"varchar(20)", "varchar(10)", Destructive},
		{"text", "varchar(10)", Destructive}, {"smallint", "bigint", Safe}, {"bigint", "smallint", Data}, {"integer", "bigint", Safe},
		{"decimal(10,2)", "decimal(12,2)", Safe}, {"decimal(10,2)", "decimal(10,4)", Data}, {"decimal(10,4)", "decimal(12,2)", Destructive},
		{"decimal(10,2)", "decimal(8,2)", Data}, {"decimal(10,2)", "numeric", Safe}, {"numeric", "decimal(10,2)", Destructive},
		{"integer", "text", Safe}, {"integer", "varchar(5)", Data}, {"text", "integer", Destructive}, {"boolean", "integer", Safe},
		{"date", "datetime", Safe}, {"datetime", "date", Destructive}, {"decimal(10,2)", "integer", Destructive},
		{"integer", "decimal(10,2)", Data}, {"integer", "decimal(30,2)", Safe}, {"integer", "real", Data}, {"blob", "text", Destructive},
		{"date", "integer", Destructive}, {"datetime", "time", Destructive},
	}
	for _, c := range cases {
		got, reason := TypeChange(schema.ParseNative(schema.SQLite, c.old), schema.ParseNative(schema.SQLite, c.new))
		if got != c.want || reason == "" {
			t.Errorf("%s -> %s: %s (%s), want %s", c.old, c.new, got, reason, c.want)
		}
	}
	if got, _ := TypeChange(schema.ParseNative(schema.MySQL, "int"), schema.ParseNative(schema.MySQL, "int unsigned")); got != Data {
		t.Errorf("int -> int unsigned: %s", got)
	}
	if got, _ := TypeChange(schema.ParseNative(schema.PostgreSQL, "real"), schema.ParseNative(schema.PostgreSQL, "double precision")); got != Safe {
		t.Errorf("real -> double precision: %s", got)
	}
	if got, _ := TypeChange(schema.ParseNative(schema.PostgreSQL, "double precision"), schema.ParseNative(schema.PostgreSQL, "real")); got != Destructive {
		t.Errorf("double precision -> real: %s", got)
	}
}

// TestEquivalences: nazwy ograniczeń nie są porównywane; unique jako ograniczenie i jako zwykły indeks unikalny
// to to samo; check porównujemy po treści, a z CheckByName po nazwie.
// REQ: DIFF-006
func TestEquivalences(t *testing.T) {
	read := func(src string) *schema.Schema {
		return readSQL(t, src, schema.PostgreSQL)
	}
	a := read(`create table t (id int constraint pk primary key, a int, b int,
		constraint u unique (a), constraint c check (a > 0),
		constraint f foreign key (b) references t (id) on delete no action);`)
	b := read(`create table t (id int primary key, a int, b int, check ((A > 0)), foreign key (b) references t);
		create unique index other on t (a);`)
	if res := Compare(a, b, Options{}); len(res.Changes) != 0 {
		t.Errorf("equivalent schemas differ:\n%s", res)
	}
	// warunek przepisany przez serwer: bez CheckByName to usunięcie i dodanie
	live := read(`create table t (id int primary key, a int, b int, constraint c check (((a >= 1) AND (a <= 2))));`)
	file := read(`create table t (id int primary key, a int, b int, constraint c check (a between 1 and 2));`)
	if res := Compare(live, file, Options{}); len(res.Changes) != 2 || res.Changes[0].Code != CheckDrop || res.Changes[1].Code != CheckAdd {
		t.Errorf("a rewritten condition:\n%s", res)
	}
	if res := Compare(live, file, Options{CheckByName: true}); len(res.Changes) != 0 {
		t.Errorf("a rewritten condition with CheckByName:\n%s", res)
	}
	// zapisy, które serwery oddają inaczej, niż je dostały, a które rozpoznajemy
	for _, pair := range [][2]string{
		{"a in (1, 2)", "((a = ANY (ARRAY[1, 2])))"},
		{"a not in (1, 2)", "((a <> ALL (ARRAY[1, 2])))"},
		{"c like 'x%' or c is null", "((((c)::text ~~ 'x%'::text) OR (c IS NULL)))"},
		{"c not like 'x%'", "(((c)::text !~~ 'x%'::text))"},
		{"c in ('G','PG-13')", "((`c` in (_utf8mb4'G',_utf8mb4'PG-13')))"},
		{"c in ('G','PG-13')", "(((c)::text = ANY ((ARRAY['G'::character varying, 'PG-13'::character varying])::text[])))"},
	} {
		if NormalizeExpr(pair[0]) != NormalizeExpr(pair[1]) {
			t.Errorf("%s and %s: %s, %s", pair[0], pair[1], NormalizeExpr(pair[0]), NormalizeExpr(pair[1]))
		}
	}
	// unique na innej kolejności kolumn to inne ograniczenie
	x := read(`create table t (a int, b int, unique (a, b));`)
	y := read(`create table t (a int, b int, unique (b, a));`)
	if res := Compare(x, y, Options{}); len(res.Changes) != 2 || res.Class() != Data {
		t.Errorf("unique (a, b) and unique (b, a):\n%s", res)
	}
}

// TestNormalize: postać porównywalna wyrażeń i liczb.
// REQ: DIFF-006
func TestNormalize(t *testing.T) {
	for _, c := range [][2]string{
		{`((total >= (0)::numeric))`, `total>=0`},
		{"(`flag` in (0,1))", `flagin0,1`},
		{`"Name"  <>  'A b' `, `name<>'A b'`},
		{`x = 'it''s'::character varying`, `x='it''s'`},
		{`(made >= '2007-01-01 00:00:00'::timestamp without time zone) AND a`, `made>='2007-01-01 00:00:00'anda`},
		{`a::numeric(10,2) > 1`, `a>1`},
		{`'unterminated`, `'unterminated`},
		{`::`, ``},
	} {
		if got := NormalizeExpr(c[0]); got != c[1] {
			t.Errorf("NormalizeExpr(%q) = %q, want %q", c[0], got, c[1])
		}
	}
	d := func(kind, text string) *schema.Default { return &schema.Default{Kind: kind, Text: text} }
	if !SameDefault(d(schema.DefaultNumber, "1.0"), d(schema.DefaultNumber, "+1")) || !SameDefault(d(schema.DefaultNumber, "-0.50"), d(schema.DefaultNumber, "-.5")) ||
		SameDefault(d(schema.DefaultNumber, "1"), d(schema.DefaultNumber, "10")) || SameDefault(d(schema.DefaultNumber, "1"), d(schema.DefaultText, "1")) ||
		!SameDefault(d(schema.DefaultNow, "now()"), d(schema.DefaultNow, "CURRENT_TIMESTAMP")) || SameDefault(nil, d(schema.DefaultText, "")) ||
		!SameDefault(nil, nil) || !SameDefault(d(schema.DefaultExpression, "(1 + 2)"), d(schema.DefaultExpression, "1+2")) ||
		!SameDefault(d(schema.DefaultNumber, "-0"), d(schema.DefaultNumber, "0.0")) {
		t.Error("SameDefault is wrong")
	}
}

// TestPatch: stary schemat po zastosowaniu wszystkich zmian jest równy nowemu, a po zastosowaniu tylko
// bezpiecznych różni się od nowego dokładnie pozostałymi zmianami. To sprawdza, że lista zmian jest pełna.
// REQ: DIFF-007
func TestPatch(t *testing.T) {
	check := func(name string, old, new *schema.Schema, e schema.Engine) {
		res := Compare(old, new, Options{Engine: e})
		if rest := Compare(res.Patch(nil), new, Options{Engine: e}); len(rest.Changes) != 0 {
			t.Errorf("%s %s: after all changes the schema still differs:\n%s", name, e, rest)
		}
		safe := res.Patch(func(c *Change) bool { return c.Class == Safe })
		rest := Compare(safe, new, Options{Engine: e})
		if len(rest.Changes) != len(res.Changes)-res.Count(Safe) || rest.Count(Safe) != 0 {
			t.Errorf("%s %s: after the safe changes %d remain, want %d:\n%s", name, e, len(rest.Changes), len(res.Changes)-res.Count(Safe), rest)
		}
		if before := res.Old.String(); before != Compare(old, new, Options{Engine: e}).Old.String() {
			t.Errorf("%s %s: Patch changed the result", name, e)
		}
	}
	for _, p := range testkit.Pairs(t, "../testdata/pairs") {
		for _, e := range schema.Engines {
			check(p.Name, p.Old, p.New, e)
			check(p.Name+" reversed", p.New, p.Old, e)
		}
	}
	// korpus: z jednego schematu w zupełnie inny
	a := testkit.Corpus(t, "../sqlread/testdata", "chinook/sqlite", schema.SQLite)
	b := testkit.Corpus(t, "../sqlread/testdata", "sakila/sqlite", schema.SQLite)
	check("chinook to sakila", a, b, schema.SQLite)
}

// TestMySQLForeignKeyIndex: MySQL sam zakłada indeks pod klucz obcy; brak takiego indeksu w nowym schemacie nie
// jest zmianą, dopóki klucz zostaje.
// REQ: DIFF-006
func TestMySQLForeignKeyIndex(t *testing.T) {
	live := readSQL(t, "CREATE TABLE p (id int PRIMARY KEY); CREATE TABLE c (id int PRIMARY KEY, p_id int, KEY `fk` (`p_id`), CONSTRAINT `fk` FOREIGN KEY (`p_id`) REFERENCES `p` (`id`));", schema.MySQL)
	file := readSQL(t, "CREATE TABLE p (id int PRIMARY KEY); CREATE TABLE c (id int PRIMARY KEY, p_id int, FOREIGN KEY (p_id) REFERENCES p (id));", schema.MySQL)
	if res := Compare(live, file, Options{}); len(res.Changes) != 0 {
		t.Errorf("the index of a foreign key:\n%s", res)
	}
	gone := readSQL(t, "CREATE TABLE p (id int PRIMARY KEY); CREATE TABLE c (id int PRIMARY KEY, p_id int);", schema.MySQL)
	if res := Compare(live, gone, Options{}); len(res.Changes) != 2 {
		t.Errorf("the key and its index dropped:\n%s", res)
	}
}
