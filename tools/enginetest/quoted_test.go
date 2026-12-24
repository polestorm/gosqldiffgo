package enginetest

import (
	"database/sql"
	"strings"
	"testing"

	"github.com/polestorm/gosqldiffgo/ddl"
	"github.com/polestorm/gosqldiffgo/diff"
	"github.com/polestorm/gosqldiffgo/livedb"
	"github.com/polestorm/gosqldiffgo/schema"
	"github.com/polestorm/gosqldiffgo/sqlread"
)

// quotedNames: nazwy tabeli, kolumny i indeksu ze znakiem cudzysłowu w środku (w skrypcie podwojonym) trafiają
// do bazy takie, jak je napisano, odczyt z bazy zgadza się ze skryptem, a zmiana schematu (nowa kolumna
// z takim znakiem, usunięta kolumna) wykonuje się na silniku i zostawia wiersz.
func quotedNames(t *testing.T, engine schema.Engine, db *sql.DB, version string) {
	t.Helper()
	q := `"`
	if engine == schema.MySQL {
		q = "`"
	}
	n := func(s string) string { return q + strings.ReplaceAll(s, "|", q+q) + q }
	typ := "integer"
	old := "CREATE TABLE " + n("t|x") + " (id " + typ + " PRIMARY KEY, " + n("a|b") + " " + typ + " NOT NULL, c " + typ + ");\n" +
		"CREATE INDEX " + n("i|x") + " ON " + n("t|x") + " (" + n("a|b") + ");\n"
	next := "CREATE TABLE " + n("t|x") + " (id " + typ + " PRIMARY KEY, " + n("a|b") + " " + typ + " NOT NULL, " + n("e|f") + " " + typ + ");\n" +
		"CREATE INDEX " + n("i|x") + " ON " + n("t|x") + " (" + n("a|b") + ");\n"
	read := func(src string) *schema.Schema {
		res, err := sqlread.Read([]byte(src), sqlread.Options{Engine: engine})
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range res.Warnings() {
			t.Errorf("%s: %s", engine, w.Text)
		}
		return res.Schema
	}
	live := func() *schema.Schema {
		res, err := livedb.Read(ctx, db, engine)
		if err != nil {
			t.Fatal(err)
		}
		return res.Schema
	}
	first := read(old)
	name := "t" + q + "x"
	if first.Table(name) == nil || first.Table(name).Columns[1].Name != "a"+q+"b" {
		t.Fatalf("%s: the script is read as\n%s", engine, first)
	}
	if err := livedb.ApplyDB(ctx, db, ddl.Create(first, engine)); err != nil {
		t.Fatalf("%s: %v\n%s", engine, err, ddl.Create(first, engine))
	}
	if d := diff.Compare(live(), first, diff.Options{Engine: engine}); len(d.Changes) != 0 {
		t.Fatalf("%s: the new database differs from its script:\n%s", engine, d)
	}
	if _, err := db.ExecContext(ctx, "INSERT INTO "+n("t|x")+" (id, "+n("a|b")+", c) VALUES (1, 2, 3)"); err != nil {
		t.Fatal(err)
	}
	second := read(next)
	res := diff.Compare(live(), second, diff.Options{Engine: engine})
	if len(res.Changes) != 2 {
		t.Fatalf("%s: want a column added and a column dropped, got:\n%s", engine, res)
	}
	sc, err := ddl.Alter(res, ddl.Options{Destructive: true, SQLiteVersion: version})
	if err != nil {
		t.Fatal(err)
	}
	if err := livedb.ApplyDB(ctx, db, sc); err != nil {
		t.Fatalf("%s: %v\n%s", engine, err, sc)
	}
	if left := diff.Compare(live(), second, diff.Options{Engine: engine}); len(left.Changes) != 0 {
		t.Errorf("%s: after the script the database still differs:\n%s\n%s", engine, left, sc)
	}
	var v int
	if err := db.QueryRowContext(ctx, "SELECT "+n("a|b")+" FROM "+n("t|x")+" WHERE id = 1").Scan(&v); err != nil || v != 2 {
		t.Errorf("%s: the row must stay, got %d (%v)", engine, v, err)
	}
}

// REQ: READ-003
func TestSQLiteQuotedNames(t *testing.T) {
	version, err := livedb.Version(ctx, open(t), schema.SQLite)
	if err != nil {
		t.Fatal(err)
	}
	quotedNames(t, schema.SQLite, open(t), "")
	quotedNames(t, schema.SQLite, open(t), version)
}

// REQ: READ-003
func TestMySQLQuotedNames(t *testing.T) {
	quotedNames(t, schema.MySQL, openServer(t, schema.MySQL).fresh(t), "")
}

// REQ: READ-003
func TestPostgreSQLQuotedNames(t *testing.T) {
	quotedNames(t, schema.PostgreSQL, openServer(t, schema.PostgreSQL).fresh(t), "")
}
