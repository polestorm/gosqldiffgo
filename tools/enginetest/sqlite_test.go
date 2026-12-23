package enginetest

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/polestorm/gosqldiffgo/ddl"
	"github.com/polestorm/gosqldiffgo/diff"
	"github.com/polestorm/gosqldiffgo/internal/testkit"
	"github.com/polestorm/gosqldiffgo/livedb"
	"github.com/polestorm/gosqldiffgo/schema"
	"github.com/polestorm/gosqldiffgo/sqlread"

	_ "modernc.org/sqlite"
)

const (
	pairsDir  = "../../testdata/pairs"
	corpusDir = "../../sqlread/testdata"
)

var ctx = context.Background()

// open daje pustą bazę SQLite w pamięci na jednym połączeniu, z włączonymi kluczami obcymi.
func open(t testing.TB) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })
	exec(t, db, "PRAGMA foreign_keys=ON")
	return db
}

func exec(t testing.TB, db *sql.DB, script string) {
	t.Helper()
	if strings.TrimSpace(script) == "" {
		return
	}
	if _, err := db.ExecContext(ctx, script); err != nil {
		t.Fatalf("%v\n%s", err, script)
	}
}

func read(t testing.TB, db *sql.DB) *schema.Schema {
	t.Helper()
	res, err := livedb.Read(ctx, db, schema.SQLite)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Notes) > 0 {
		t.Fatalf("the reader of the live schema has warnings: %v", res.Notes)
	}
	return res.Schema
}

// snapshot zwraca wartości każdej kolumny każdej tabeli jako posortowane napisy.
func snapshot(t testing.TB, db *sql.DB, s *schema.Schema) map[string][]string {
	t.Helper()
	out := map[string][]string{}
	for _, tb := range s.Tables {
		for _, c := range tb.Columns {
			rows, err := db.QueryContext(ctx, fmt.Sprintf(`SELECT quote(%s) FROM %s`, ddl.Quote(schema.SQLite, c.Name), ddl.Quote(schema.SQLite, tb.Name)))
			if err != nil {
				t.Fatal(err)
			}
			var vals []string
			for rows.Next() {
				var v string
				rows.Scan(&v)
				vals = append(vals, v)
			}
			rows.Close()
			sort.Strings(vals)
			out[schema.Fold(tb.Name+"."+c.Name)] = vals
		}
	}
	return out
}

func foreignKeysOn(t testing.TB, db *sql.DB) bool {
	var on int
	if err := db.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&on); err != nil {
		t.Fatal(err)
	}
	return on == 1
}

// TestSQLiteReadBack: schemat odczytany z bazy jest równy schematowi ze skryptu, z którego bazę założono (K2):
// dla skryptów SQLite z korpusu, dla każdego schematu z par i dla skryptów MySQL i PostgreSQL z korpusu
// przeniesionych na SQLite przez ddl.Create.
// REQ: LIVE-001 DDL-003
func TestSQLiteReadBack(t *testing.T) {
	check := func(name string, want *schema.Schema, script string) {
		db := open(t)
		exec(t, db, script)
		got := read(t, db)
		if res := diff.Compare(want, got, diff.Options{Engine: schema.SQLite}); len(res.Changes) != 0 {
			t.Errorf("%s: the schema read back differs from the script:\n%s", name, res)
		}
		if res := diff.Compare(got, want, diff.Options{Engine: schema.SQLite}); len(res.Changes) != 0 {
			t.Errorf("%s: the script differs from the schema read back:\n%s", name, res)
		}
		if len(got.Tables) != len(want.Tables) {
			t.Errorf("%s: %d tables read back, want %d", name, len(got.Tables), len(want.Tables))
		}
	}
	for _, c := range testkit.CorpusFiles {
		want := testkit.Corpus(t, corpusDir, c.Name, c.Engine)
		if c.Engine == schema.SQLite {
			src, _ := os.ReadFile(corpusDir + "/" + c.Name + ".sql")
			check(c.Name, want, string(src))
			// to samo po zapisaniu przez bibliotekę: tabele, indeksy i wyzwalacze
			check(c.Name+" written by ddl.Create", want, ddl.Create(want, schema.SQLite).String())
			continue
		}
		lite, _ := schema.Resolve(want, schema.SQLite)
		check(c.Name+" as sqlite", lite, ddl.Create(want, schema.SQLite).String())
	}
	for _, p := range testkit.Pairs(t, pairsDir) {
		check(p.Name+" old", p.Old, p.OldSQL)
		check(p.Name+" new", p.New, p.NewSQL)
		check(p.Name+" new written by ddl.Create", p.New, ddl.Create(p.New, schema.SQLite).String())
	}
}

// failsOnData: pary, w których zmiana klasy „data” nie może się udać na danych z data.sql.
var failsOnData = map[string]string{
	"03-add-columns": "a new column that may not be empty and has no default",
}

// TestSQLiteAlter: dla każdej pary wykonanie skryptu daje bazę bez różnic względem tego, co skrypt miał zrobić,
// a dane przeżywają (K3). Trzy skrypty: tylko zmiany bezpieczne, domyślny (bez niszczących) i ze wszystkim.
// REQ: DDL-004 DDL-005 DDL-007 LIVE-002 LIVE-006
func TestSQLiteAlter(t *testing.T) {
	variants := []struct {
		name  string
		opts  ddl.Options
		allow func(*diff.Change) bool
	}{
		{"safe only", ddl.Options{SafeOnly: true}, func(c *diff.Change) bool { return c.Class == diff.Safe }},
		{"default", ddl.Options{}, func(c *diff.Change) bool { return c.Class != diff.Destructive }},
		{"destructive", ddl.Options{Destructive: true}, nil},
	}
	// te same trzy odmiany raz bez wersji (przebudowa wszędzie, gdzie musiałaby ją robić stara biblioteka) i raz
	// z wersją silnika, na którym biegnie test (zmiany w miejscu, które ta wersja umie)
	version, err := livedb.Version(ctx, open(t), schema.SQLite)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range variants[:3] {
		v.name += "/sqlite " + version
		v.opts.SQLiteVersion = version
		variants = append(variants, v)
	}
	for _, p := range testkit.Pairs(t, pairsDir) {
		for _, v := range variants {
			for _, withData := range []bool{false, true} {
				name := fmt.Sprintf("%s/%s/data=%v", p.Name, v.name, withData)
				db := open(t)
				exec(t, db, p.OldSQL)
				if withData {
					exec(t, db, p.DataSQL)
				}
				before := snapshot(t, db, p.Old)
				res := diff.Compare(read(t, db), p.New, diff.Options{})
				sc, err := ddl.Alter(res, v.opts)
				if err != nil {
					t.Fatal(err)
				}
				want := res.Patch(v.allow)
				err = livedb.ApplyDB(ctx, db, sc)
				if !foreignKeysOn(t, db) {
					t.Errorf("%s: foreign keys are off after the script", name)
				}
				if reason, expected := failsOnData[p.Name]; expected && withData && !v.opts.SafeOnly {
					var e *livedb.Error
					if !errors.As(err, &e) || e.Code != livedb.ErrExec {
						t.Errorf("%s: the script must fail (%s), got %v", name, reason, err)
					}
					if left := diff.Compare(p.Old, read(t, db), diff.Options{}); len(left.Changes) != 0 {
						t.Errorf("%s: a failed script changed the schema:\n%s", name, left)
					}
					if fmt.Sprint(snapshot(t, db, p.Old)) != fmt.Sprint(before) {
						t.Errorf("%s: a failed script changed the data", name)
					}
					continue
				}
				if err != nil {
					t.Errorf("%s: %v\n%s", name, err, sc)
					continue
				}
				live := read(t, db)
				if left := diff.Compare(live, want, diff.Options{}); len(left.Changes) != 0 {
					t.Errorf("%s: after the script the database still differs from what the script was to make:\n%s\n%s", name, left, sc)
				}
				if left := diff.Compare(want, live, diff.Options{}); len(left.Changes) != 0 {
					t.Errorf("%s: after the script the database has more than the script was to make:\n%s", name, left)
				}
				if v.allow == nil {
					if left := diff.Compare(live, p.New, diff.Options{}); len(left.Changes) != 0 {
						t.Errorf("%s: with every change allowed the database must equal the new schema:\n%s", name, left)
					}
				}
				// dane: każda kolumna, która była i jest, ma te same wartości, chyba że jej typ zmieniono
				// (SQLite przelicza wtedy wartości na nowy typ)
				retyped := map[string]bool{}
				for _, ch := range res.Changes {
					if ch.Code == diff.ColumnType && (v.allow == nil || v.allow(ch)) {
						retyped[schema.Fold(ch.Table+"."+ch.Object)] = true
					}
				}
				after := snapshot(t, db, live)
				kept := 0
				for key, vals := range before {
					now, ok := after[key]
					if !ok || retyped[key] {
						continue
					}
					kept++
					if fmt.Sprint(now) != fmt.Sprint(vals) {
						t.Errorf("%s: the values of %s changed: %v -> %v", name, key, vals, now)
					}
				}
				if !v.opts.Destructive && kept != len(before)-len(retypedIn(before, retyped)) {
					t.Errorf("%s: without destructive changes every column must stay; %d of %d are left", name, kept, len(before))
				}
				// drugi przebieg niczego już nie zmienia
				again, _ := ddl.Alter(diff.Compare(live, want, diff.Options{}), v.opts)
				if !again.Empty() {
					t.Errorf("%s: a second script is not empty:\n%s", name, again)
				}
			}
		}
	}
}

func retypedIn(before map[string][]string, retyped map[string]bool) []string {
	var out []string
	for k := range before {
		if retyped[k] {
			out = append(out, k)
		}
	}
	return out
}

func mustRead(t testing.TB, src string) *schema.Schema {
	t.Helper()
	res, err := sqlread.Read([]byte(src), sqlread.Options{Engine: schema.SQLite})
	if err != nil {
		t.Fatal(err)
	}
	return res.Schema
}

// TestSQLiteRebuildKeepsViewsAndTriggers: przebudowa tabeli nie gubi wyzwalaczy (odtwarzamy je) ani widoków
// (SQLite ich nie usuwa razem z tabelą), a indeks z wyrażeniem i warunkiem wraca.
// REQ: DDL-005
func TestSQLiteRebuildKeepsViewsAndTriggers(t *testing.T) {
	db := open(t)
	exec(t, db, `
		CREATE TABLE doc (id INTEGER PRIMARY KEY, title TEXT COLLATE NOCASE, state TEXT, n INTEGER);
		CREATE TABLE log (doc_id INTEGER REFERENCES doc (id), what TEXT);
		CREATE INDEX doc_lower ON doc (lower(title)) WHERE state IS NOT NULL;
		CREATE VIEW open_docs AS SELECT id, title FROM doc WHERE state = 'open';
		CREATE TRIGGER doc_log AFTER UPDATE OF state ON doc BEGIN
			INSERT INTO log (doc_id, what) VALUES (new.id, CASE WHEN new.state = 'open' THEN 'opened' ELSE 'closed' END);
		END;
		INSERT INTO doc (id, title, state, n) VALUES (1, 'One', 'open', 5), (2, 'Two', NULL, 6);
		INSERT INTO log (doc_id, what) VALUES (1, 'made');`)
	// nowy schemat zbudowany w kodzie z odczytanego: n staje się obowiązkowe (to wymaga przebudowy)
	old := read(t, db)
	want := old.Clone()
	want.Table("doc").Column("n").NotNull = true
	want.Table("doc").Attached = nil // schemat z kodu nie zna wyzwalaczy
	res := diff.Compare(old, want, diff.Options{})
	sc, err := ddl.Alter(res, ddl.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(sc.String(), "gosqldiff_new_doc") {
		t.Fatalf("the table is not rebuilt:\n%s", sc)
	}
	if err := livedb.ApplyDB(ctx, db, sc); err != nil {
		t.Fatalf("%v\n%s", err, sc)
	}
	live := read(t, db)
	doc := live.Table("doc")
	if !doc.Column("n").NotNull || !strings.EqualFold(doc.Column("title").Collation, "nocase") || len(doc.Indexes) != 1 || doc.Indexes[0].Expr == "" ||
		len(doc.Attached) != 1 || doc.Attached[0].Name != "doc_log" {
		t.Errorf("after the rebuild:\n%s", live)
	}
	// wyzwalacz i widok działają
	exec(t, db, `UPDATE doc SET state = 'open' WHERE id = 2`)
	var n int
	if err := db.QueryRow(`SELECT count(*) FROM open_docs`).Scan(&n); err != nil || n != 2 {
		t.Errorf("the view after the rebuild: %d rows, %v", n, err)
	}
	if err := db.QueryRow(`SELECT count(*) FROM log WHERE what = 'opened'`).Scan(&n); err != nil || n != 1 {
		t.Errorf("the trigger after the rebuild: %d rows, %v", n, err)
	}
	if err := db.QueryRow(`SELECT count(*) FROM log WHERE doc_id = 1`).Scan(&n); err != nil || n != 1 {
		t.Errorf("rows that point to the rebuilt table: %d, %v", n, err)
	}
}

// TestSQLiteVerify: gdy po przebudowie baza ma zerwany klucz obcy, skrypt jest wycofywany i zwraca
// livedb.verify; połączenie, które pracowało bez kluczy obcych, dalej pracuje bez nich.
// REQ: LIVE-002
func TestSQLiteVerify(t *testing.T) {
	db := open(t)
	exec(t, db, `PRAGMA foreign_keys=OFF`)
	exec(t, db, `
		CREATE TABLE parent (id INTEGER PRIMARY KEY);
		CREATE TABLE child (id INTEGER PRIMARY KEY, parent_id INTEGER REFERENCES parent (id), n INTEGER);
		INSERT INTO child (id, parent_id, n) VALUES (1, 99, 1);`)
	old := read(t, db)
	want := old.Clone()
	want.Table("child").Column("n").NotNull = true
	sc, _ := ddl.Alter(diff.Compare(old, want, diff.Options{}), ddl.Options{})
	err := livedb.ApplyDB(ctx, db, sc)
	var e *livedb.Error
	if !errors.As(err, &e) || e.Code != livedb.ErrVerify || e.Statement < 0 || e.SQL != "PRAGMA foreign_key_check" {
		t.Fatalf("a broken foreign key: %v", err)
	}
	if foreignKeysOn(t, db) {
		t.Error("foreign keys were off before the script and are on after it")
	}
	if left := diff.Compare(old, read(t, db), diff.Options{}); len(left.Changes) != 0 {
		t.Errorf("a script that was rolled back changed the schema:\n%s", left)
	}
	// po naprawie danych ten sam skrypt przechodzi i klucze obce zostają wyłączone
	exec(t, db, `INSERT INTO parent (id) VALUES (99)`)
	if err := livedb.ApplyDB(ctx, db, sc); err != nil {
		t.Fatal(err)
	}
	if foreignKeysOn(t, db) || !read(t, db).Table("child").Column("n").NotNull {
		t.Error("the second run")
	}
}

// TestSQLiteCodeBuilt: schemat zbudowany w kodzie z typów neutralnych daje po założeniu bazy schemat bez różnic,
// a jego zmiana w kodzie daje skrypt, po którym baza znów nie różni się od schematu. To jest droga goslogicgo.
// REQ: LIVE-001 DDL-003
func TestSQLiteCodeBuilt(t *testing.T) {
	build := func() *schema.Schema {
		return &schema.Schema{Tables: []*schema.Table{
			{
				Name: "Customers",
				Columns: []*schema.Column{
					{Name: "Id", Type: schema.Type{Kind: schema.Integer}, NotNull: true, Auto: true},
					{Name: "Code", Type: schema.Type{Kind: schema.Text}, NotNull: true},
					{Name: "Name", Type: schema.Type{Kind: schema.Text, Length: 80}, NotNull: true, Default: &schema.Default{Kind: schema.DefaultText, Text: "?"}},
					{Name: "Since", Type: schema.Type{Kind: schema.Date}, Default: &schema.Default{Kind: schema.DefaultToday}},
					{Name: "Active", Type: schema.Type{Kind: schema.Boolean}, NotNull: true, Default: &schema.Default{Kind: schema.DefaultBool, Text: "true"}},
				},
				PrimaryKey: &schema.Key{Columns: []string{"Id"}},
				Uniques:    []*schema.Key{{Columns: []string{"Code"}}},
			},
			{
				Name: "Orders",
				Columns: []*schema.Column{
					{Name: "Id", Type: schema.Type{Kind: schema.Integer}, NotNull: true, Auto: true},
					{Name: "Customer", Type: schema.Type{Kind: schema.Integer}, NotNull: true},
					{Name: "Total", Type: schema.Type{Kind: schema.Decimal, Precision: 12, Scale: 2}, Default: &schema.Default{Kind: schema.DefaultNumber, Text: "0"}},
					{Name: "Made", Type: schema.Type{Kind: schema.DateTime}, Default: &schema.Default{Kind: schema.DefaultNow}},
					{Name: "Body", Type: schema.Type{Kind: schema.Binary}},
					{Name: "Weight", Type: schema.Type{Kind: schema.Float}},
				},
				PrimaryKey:  &schema.Key{Columns: []string{"Id"}},
				ForeignKeys: []*schema.ForeignKey{{Columns: []string{"Customer"}, RefTable: "Customers", OnDelete: "cascade"}},
				Checks:      []*schema.Check{{Name: "ck_total", Expr: "Total >= 0"}},
				Indexes:     []*schema.Index{{Name: "ix_made", Columns: []string{"Made"}}},
			},
		}}
	}
	db := open(t)
	first := build()
	exec(t, db, ddl.Create(first, schema.SQLite).String())
	if res := diff.Compare(read(t, db), first, diff.Options{Engine: schema.SQLite}); len(res.Changes) != 0 {
		t.Fatalf("a database made from a schema built in code differs from it:\n%s", res)
	}
	exec(t, db, `INSERT INTO Customers (Code) VALUES ('C1'); INSERT INTO Orders (Customer, Total) VALUES (1, 5)`)
	second := build()
	second.Tables[0].Columns = append(second.Tables[0].Columns, &schema.Column{Name: "Email", Type: schema.Type{Kind: schema.Text, Length: 120}})
	second.Tables[1].Columns[2].Type.Precision = 14
	second.Tables[1].Indexes = append(second.Tables[1].Indexes, &schema.Index{Name: "ix_customer", Columns: []string{"Customer"}})
	res := diff.Compare(read(t, db), second, diff.Options{Engine: schema.SQLite})
	if res.Class() != diff.Safe || len(res.Changes) != 3 {
		t.Fatalf("the changes:\n%s", res)
	}
	sc, _ := ddl.Alter(res, ddl.Options{SafeOnly: true})
	if err := livedb.ApplyDB(ctx, db, sc); err != nil {
		t.Fatalf("%v\n%s", err, sc)
	}
	if res := diff.Compare(read(t, db), second, diff.Options{Engine: schema.SQLite}); len(res.Changes) != 0 {
		t.Errorf("after the script:\n%s", res)
	}
	var total string
	if err := db.QueryRow(`SELECT Total FROM Orders`).Scan(&total); err != nil || total != "5" {
		t.Errorf("the row after the script: %q, %v", total, err)
	}
}
