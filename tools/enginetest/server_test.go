package enginetest

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/polestorm/gosqldiffgo/ddl"
	"github.com/polestorm/gosqldiffgo/diff"
	"github.com/polestorm/gosqldiffgo/internal/testkit"
	"github.com/polestorm/gosqldiffgo/livedb"
	"github.com/polestorm/gosqldiffgo/schema"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
)

// Testy serwerowe ruszają tylko wtedy, gdy wywołujący poda połączenie w zmiennej środowiska (README.md).
// Każdy test pracuje wyłącznie w bazie, którą sam zakłada i sam usuwa, o nazwie sqldiff_test_<numer procesu>_<n>;
// innych baz nie czyta i nie zmienia.
const (
	envMySQL      = "SQLDIFF_TEST_MYSQL"    // np. user:password@tcp(127.0.0.1:3306)/
	envPostgreSQL = "SQLDIFF_TEST_POSTGRES" // np. postgres://user:password@127.0.0.1:5432/postgres
	testPrefix    = "sqldiff_test_"
)

type server struct {
	engine schema.Engine
	admin  *sql.DB
	dsn    string
	n      int
}

func openServer(t *testing.T, engine schema.Engine) *server {
	t.Helper()
	env, driver := envMySQL, "mysql"
	if engine == schema.PostgreSQL {
		env, driver = envPostgreSQL, "pgx"
	}
	dsn := os.Getenv(env)
	if dsn == "" {
		t.Skipf("%s is not set: the %s tests are not run", env, engine)
	}
	admin, err := sql.Open(driver, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { admin.Close() })
	if err := admin.PingContext(ctx); err != nil {
		t.Fatalf("%s: %v", env, err)
	}
	return &server{engine: engine, admin: admin, dsn: dsn}
}

// fresh zakłada pustą bazę testową i zwraca połączenie do niej; baza znika po teście.
func (s *server) fresh(t *testing.T) *sql.DB {
	t.Helper()
	s.n++
	name := fmt.Sprintf("%s%d_%d", testPrefix, os.Getpid(), s.n)
	if !strings.HasPrefix(name, testPrefix) {
		t.Fatal("a test database must have the test prefix")
	}
	q := ddl.Quote(s.engine, name)
	if _, err := s.admin.ExecContext(ctx, "CREATE DATABASE "+q); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.admin.ExecContext(ctx, "DROP DATABASE IF EXISTS "+q) })
	var dsn, driver string
	if s.engine == schema.MySQL {
		driver = "mysql"
		slash := strings.LastIndex(s.dsn, "/")
		rest := ""
		if i := strings.Index(s.dsn[slash:], "?"); i >= 0 {
			rest = s.dsn[slash+i:]
		}
		dsn = s.dsn[:slash+1] + name + rest
	} else {
		driver = "pgx"
		slash := strings.LastIndex(s.dsn, "/")
		rest := ""
		if i := strings.Index(s.dsn[slash:], "?"); i >= 0 {
			rest = s.dsn[slash+i:]
		}
		dsn = s.dsn[:slash+1] + name + rest
	}
	db, err := sql.Open(driver, dsn)
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })
	return db
}

func (s *server) read(t *testing.T, db *sql.DB) *schema.Schema {
	t.Helper()
	res, err := livedb.Read(ctx, db, s.engine)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range res.Notes {
		t.Errorf("the reader of the live schema warns: %s", n.Text)
	}
	return res.Schema
}

func (s *server) create(t *testing.T, db *sql.DB, want *schema.Schema) bool {
	t.Helper()
	sc := ddl.Create(want, s.engine)
	if err := livedb.ApplyDB(ctx, db, sc); err != nil {
		t.Errorf("%v\n%s", err, sc)
		return false
	}
	return true
}

// ownTypes zakłada typy własne skryptu (CREATE TYPE, CREATE DOMAIN): biblioteka ich nie przenosi, a kolumny
// tego samego silnika z nich korzystają.
func (s *server) ownTypes(t *testing.T, db *sql.DB, name string) {
	t.Helper()
	src, err := os.ReadFile(filepath.Join(corpusDir, name+".sql"))
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range regexp.MustCompile(`(?s)CREATE (TYPE|DOMAIN) [^;]*;`).FindAllString(string(src), -1) {
		if _, err := db.ExecContext(ctx, m); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
}

// serverPairs: dla każdej pary baza założona ze starego schematu, skrypt, odczyt, porównanie (K2, K3), w trzech
// odmianach skryptu, oraz odczyt schematów korpusu.
func serverPairs(t *testing.T, engine schema.Engine) {
	s := openServer(t, engine)
	for _, c := range testkit.CorpusFiles {
		src := testkit.Corpus(t, corpusDir, c.Name, c.Engine)
		want, _ := schema.Resolve(src, engine)
		db := s.fresh(t)
		if engine == c.Engine {
			s.ownTypes(t, db, c.Name)
		}
		if !s.create(t, db, src) {
			continue
		}
		if res := diff.Compare(s.read(t, db), want, diff.Options{Engine: engine}); len(res.Changes) != 0 {
			t.Errorf("%s: the schema read back differs from the one written:\n%s", c.Name, res)
		}
	}
	variants := []struct {
		name  string
		opts  ddl.Options
		allow func(*diff.Change) bool
	}{
		{"safe only", ddl.Options{SafeOnly: true}, func(c *diff.Change) bool { return c.Class == diff.Safe }},
		{"default", ddl.Options{}, func(c *diff.Change) bool { return c.Class != diff.Destructive }},
		{"destructive", ddl.Options{Destructive: true}, nil},
	}
	for _, p := range testkit.Pairs(t, pairsDir) {
		for _, v := range variants {
			for _, withData := range []bool{false, true} {
				if withData && p.DataSQL == "" {
					continue
				}
				name := p.Name + "/" + v.name
				if withData {
					name += "/with rows"
				}
				db := s.fresh(t)
				if !s.create(t, db, p.Old) {
					continue
				}
				if withData {
					for _, st := range strings.Split(p.DataSQL, ";\n") {
						if strings.TrimSpace(st) == "" {
							continue
						}
						if _, err := db.ExecContext(ctx, st); err != nil {
							t.Fatalf("%s: rows: %v", name, err)
						}
					}
				}
				before := s.counts(t, db, p.Old)
				res := diff.Compare(s.read(t, db), p.New, diff.Options{Engine: engine})
				sc, err := ddl.Alter(res, v.opts)
				if err != nil {
					t.Fatal(err)
				}
				want := res.Patch(v.allow)
				err = livedb.ApplyDB(ctx, db, sc)
				// MySQL wypełnia nową kolumnę not null bez wartości domyślnej zerem albo pustym napisem
				if reason, expected := failsOnData[p.Name]; expected && withData && !v.opts.SafeOnly && engine != schema.MySQL {
					if err == nil {
						t.Errorf("%s: the script must fail (%s)", name, reason)
					}
					continue
				}
				if err != nil {
					t.Errorf("%s: %v\n%s", name, err, sc)
					continue
				}
				live := s.read(t, db)
				if left := diff.Compare(live, want, diff.Options{Engine: engine}); len(ownIndexes(engine, left)) != 0 {
					t.Errorf("%s: after the script the database still differs:\n%s\n%s", name, left, sc)
				}
				if left := diff.Compare(want, live, diff.Options{Engine: engine}); len(ownIndexes(engine, left)) != 0 {
					t.Errorf("%s: after the script the database has more than the script was to make:\n%s", name, left)
				}
				after := s.counts(t, db, want)
				for table, n := range before {
					if m, kept := after[table]; kept && m != n {
						t.Errorf("%s: table %s had %d rows and has %d", name, table, n, m)
					}
				}
			}
		}
	}
}

// counts: liczba wierszy każdej tabeli schematu.
func (s *server) counts(t *testing.T, db *sql.DB, sch *schema.Schema) map[string]int {
	t.Helper()
	out := map[string]int{}
	for _, tb := range sch.Tables {
		var n int
		if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+ddl.Quote(s.engine, tb.Name)).Scan(&n); err != nil {
			t.Fatal(err)
		}
		out[schema.Fold(tb.Name)] = n
	}
	return out
}

// ownIndexes zwraca zmiany bez indeksów, którymi MySQL sam zarządza: pod klucz obcy zakłada własny indeks,
// a usuwa go, gdy skrypt doda inny na tych samych kolumnach. Schemat wyliczony z listy zmian tego nie wie.
func ownIndexes(engine schema.Engine, res *diff.Result) []*diff.Change {
	var out []*diff.Change
	for _, ch := range res.Changes {
		if engine == schema.MySQL && ch.Code == diff.IndexAdd && !ch.NewIndex.Unique {
			backs := false
			if t := res.New.Table(ch.Table); t != nil {
				for _, f := range t.ForeignKeys {
					backs = backs || schema.SameColumns(f.Columns, ch.NewIndex.Columns)
				}
			}
			if backs {
				continue
			}
		}
		out = append(out, ch)
	}
	return out
}

// REQ: LIVE-005
func TestMySQLServer(t *testing.T) { serverPairs(t, schema.MySQL) }

// REQ: LIVE-005
func TestPostgreSQLServer(t *testing.T) { serverPairs(t, schema.PostgreSQL) }
