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

// Nazwy porównań są w każdym silniku inne, więc te schematy nie leżą w testdata/pairs, tylko tutaj: kolumna a
// zmienia porównanie, b dostaje je, c wraca do domyślnego; indeks częściowy zmienia warunek (bez MySQL, który
// takich indeksów nie ma).
var collationCases = map[schema.Engine][2]string{
	schema.SQLite: {
		`CREATE TABLE t (id INTEGER PRIMARY KEY, a TEXT COLLATE NOCASE, b TEXT, c TEXT COLLATE RTRIM, active INT);
		 CREATE INDEX t_a ON t (a) WHERE active = 1;
		 INSERT INTO t (id, a, b, c, active) VALUES (1, 'x', 'y', 'z', 1), (2, 'X', 'Y', 'Z', 0);`,
		`CREATE TABLE t (id INTEGER PRIMARY KEY, a TEXT COLLATE RTRIM, b TEXT COLLATE NOCASE, c TEXT, active INT);
		 CREATE INDEX t_a ON t (a) WHERE active = 0;`,
	},
	schema.MySQL: {
		"CREATE TABLE t (id INT PRIMARY KEY, a VARCHAR(20) COLLATE utf8mb4_bin, b VARCHAR(20), c VARCHAR(20) COLLATE utf8mb4_polish_ci, active INT);\n" +
			"CREATE INDEX t_a ON t (a);\n" +
			"INSERT INTO t (id, a, b, c, active) VALUES (1, 'x', 'y', 'z', 1), (2, 'X', 'Y', 'Z', 0);",
		"CREATE TABLE t (id INT PRIMARY KEY, a VARCHAR(20) COLLATE utf8mb4_polish_ci, b VARCHAR(20) COLLATE utf8mb4_bin, c VARCHAR(20), active INT);\n" +
			"CREATE INDEX t_a ON t (a);",
	},
	schema.PostgreSQL: {
		`CREATE TABLE t (id INT PRIMARY KEY, a TEXT COLLATE "C", b TEXT, c TEXT COLLATE "POSIX", active BOOLEAN);
		 CREATE INDEX t_a ON t (a) WHERE active;
		 INSERT INTO t (id, a, b, c, active) VALUES (1, 'x', 'y', 'z', true), (2, 'X', 'Y', 'Z', false);`,
		`CREATE TABLE t (id INT PRIMARY KEY, a TEXT COLLATE "POSIX", b TEXT COLLATE "C", c TEXT, active BOOLEAN);
		 CREATE INDEX t_a ON t (a) WHERE NOT active;`,
	},
}

// collation: zmiana porównania kolumny i warunku indeksu częściowego trafia na listę zmian, a skrypt wykonuje
// ją na silniku tak, że drugie porównanie nie znajduje już różnic i wiersze zostają.
func collation(t *testing.T, engine schema.Engine, db *sql.DB, version string) {
	t.Helper()
	c := collationCases[engine]
	for _, st := range strings.Split(c[0], ";\n") {
		if strings.TrimSpace(st) == "" {
			continue
		}
		if _, err := db.ExecContext(ctx, st); err != nil {
			t.Fatalf("%s: %v\n%s", engine, err, st)
		}
	}
	parsed, err := sqlread.Read([]byte(c[1]), sqlread.Options{Engine: engine})
	if err != nil {
		t.Fatal(err)
	}
	live := func() *schema.Schema {
		res, err := livedb.Read(ctx, db, engine)
		if err != nil {
			t.Fatal(err)
		}
		return res.Schema
	}
	res := diff.Compare(live(), parsed.Schema, diff.Options{Engine: engine})
	codes := map[string]int{}
	for _, ch := range res.Changes {
		codes[ch.Code]++
	}
	wantIndex := 1
	if engine == schema.MySQL {
		wantIndex = 0
	}
	if codes[diff.ColumnCollation] != 3 || codes[diff.IndexChange] != wantIndex || len(res.Changes) != 3+wantIndex {
		t.Fatalf("%s: want three collation changes and %d index change(s), got:\n%s", engine, wantIndex, res)
	}
	sc, err := ddl.Alter(res, ddl.Options{SQLiteVersion: version})
	if err != nil {
		t.Fatal(err)
	}
	if err := livedb.ApplyDB(ctx, db, sc); err != nil {
		t.Fatalf("%s: %v\n%s", engine, err, sc)
	}
	if left := diff.Compare(live(), parsed.Schema, diff.Options{Engine: engine}); len(left.Changes) != 0 {
		t.Errorf("%s: after the script the database still differs:\n%s\n%s", engine, left, sc)
	}
	var n int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM t").Scan(&n); err != nil || n != 2 {
		t.Errorf("%s: the table must still have 2 rows, has %d (%v)", engine, n, err)
	}
}

// REQ: DIFF-008
func TestSQLiteCollation(t *testing.T) {
	version, err := livedb.Version(ctx, open(t), schema.SQLite)
	if err != nil {
		t.Fatal(err)
	}
	collation(t, schema.SQLite, open(t), "")
	collation(t, schema.SQLite, open(t), version)
}

// REQ: DIFF-008
func TestMySQLCollation(t *testing.T) {
	s := openServer(t, schema.MySQL)
	collation(t, schema.MySQL, s.fresh(t), "")
}

// REQ: DIFF-008
func TestPostgreSQLCollation(t *testing.T) {
	s := openServer(t, schema.PostgreSQL)
	collation(t, schema.PostgreSQL, s.fresh(t), "")
}
