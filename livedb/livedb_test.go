package livedb

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"strings"
	"sync"
	"testing"

	"github.com/polestorm/gosqldiffgo/ddl"
	"github.com/polestorm/gosqldiffgo/diff"
	"github.com/polestorm/gosqldiffgo/schema"
	"github.com/polestorm/gosqldiffgo/sqlread"
)

// Sterownik udawany: odpowiada na zapytania wierszami z tablicy (klucz to fragment zapytania) i zapisuje
// wykonane polecenia. Serwerów MySQL i PostgreSQL w testach biblioteki nie ma; prawdziwe silniki sprawdza
// moduł tools/enginetest.
type fake struct {
	mu      sync.Mutex
	answers []answer
	log     []string
	failOn  string // polecenie zawierające ten tekst kończy się błędem
}

type answer struct {
	part string
	cols []string
	rows [][]any
}

func (f *fake) Open(string) (driver.Conn, error) { return &fakeConn{f}, nil }

type fakeConn struct{ f *fake }

func (c *fakeConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("not used") }
func (c *fakeConn) Close() error                        { return nil }
func (c *fakeConn) Begin() (driver.Tx, error)           { return nil, errors.New("not used") }

func (c *fakeConn) QueryContext(_ context.Context, q string, _ []driver.NamedValue) (driver.Rows, error) {
	c.f.mu.Lock()
	defer c.f.mu.Unlock()
	c.f.log = append(c.f.log, q)
	if c.f.failOn != "" && strings.Contains(q, c.f.failOn) {
		return nil, errors.New("fake failure")
	}
	for _, a := range c.f.answers {
		if strings.Contains(q, a.part) {
			return &fakeRows{cols: a.cols, rows: a.rows}, nil
		}
	}
	return &fakeRows{cols: []string{"x"}}, nil
}

func (c *fakeConn) ExecContext(_ context.Context, q string, _ []driver.NamedValue) (driver.Result, error) {
	c.f.mu.Lock()
	defer c.f.mu.Unlock()
	c.f.log = append(c.f.log, q)
	if c.f.failOn != "" && strings.Contains(q, c.f.failOn) {
		return nil, errors.New("fake failure")
	}
	return driver.RowsAffected(0), nil
}

type fakeRows struct {
	cols []string
	rows [][]any
	at   int
}

func (r *fakeRows) Columns() []string { return r.cols }
func (r *fakeRows) Close() error      { return nil }
func (r *fakeRows) Next(dest []driver.Value) error {
	if r.at >= len(r.rows) {
		return io.EOF
	}
	for i, v := range r.rows[r.at] {
		dest[i] = v
	}
	r.at++
	return nil
}

var fakeSeq struct {
	sync.Mutex
	n int
}

func openFake(t *testing.T, f *fake) *sql.DB {
	t.Helper()
	fakeSeq.Lock()
	fakeSeq.n++
	name := "fake" + strings.Repeat("x", fakeSeq.n)
	fakeSeq.Unlock()
	sql.Register(name, f)
	db, err := sql.Open(name, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func same(t *testing.T, name string, e schema.Engine, got *schema.Schema, wantSQL string) {
	t.Helper()
	want, err := sqlread.Read([]byte(wantSQL), sqlread.Options{Engine: e})
	if err != nil {
		t.Fatal(err)
	}
	if res := diff.Compare(got, want.Schema, diff.Options{Engine: e}); len(res.Changes) != 0 || len(got.Tables) != len(want.Schema.Tables) {
		t.Errorf("%s: the schema read differs from the expected one:\n%s\n%s", name, res, got)
	}
}

// TestReadPostgreSQL: z wierszy katalogu PostgreSQL powstaje ten sam schemat co ze skryptu.
// REQ: LIVE-003
func TestReadPostgreSQL(t *testing.T) {
	f := &fake{answers: []answer{
		{"FROM pg_catalog.pg_attribute", []string{"t", "c", "type", "nn", "def", "ident", "gen"}, [][]any{
			{"Customer", "id", "integer", "true", nil, "d", ""},
			{"Customer", "Name", "character varying(80)", "true", "'?'::character varying", "", ""},
			{"Customer", "since", "timestamp without time zone", "false", "now()", "", ""},
			{"orders", "id", "bigint", "true", "nextval('orders_id_seq'::regclass)", "", ""},
			{"orders", "customer_id", "integer", "true", nil, "", ""},
			{"orders", "total", "numeric(12,2)", "false", "0", "", ""},
			{"orders", "gross", "numeric", "false", "(total * 1.23)", "", "s"},
			{"orders_2026", "id", "bigint", "true", nil, "", ""},
		}},
		{"FROM pg_catalog.pg_constraint con JOIN", []string{"t", "name", "def"}, [][]any{
			{"Customer", "Customer_pkey", `PRIMARY KEY (id)`},
			{"Customer", "customer_name_key", `UNIQUE ("Name")`},
			{"orders", "orders_pkey", "PRIMARY KEY (id)"},
			{"orders", "orders_total_check", "CHECK ((total >= (0)::numeric))"},
			{"orders", "orders_customer_id_fkey", `FOREIGN KEY (customer_id) REFERENCES "Customer"(id) ON DELETE CASCADE`},
		}},
		{"pg_get_indexdef", []string{"def"}, [][]any{
			{`CREATE INDEX orders_customer ON public.orders USING btree (customer_id)`},
			{`CREATE UNIQUE INDEX orders_lower ON public.orders USING btree (lower((total)::text)) WHERE (total IS NOT NULL)`},
		}},
		{"FROM pg_catalog.pg_proc", []string{"name"}, [][]any{{"touch"}}},
		{"FROM pg_catalog.pg_trigger", []string{"name"}, [][]any{{"orders_touch"}}},
		{"FROM pg_catalog.pg_class c JOIN pg_catalog.pg_namespace", []string{"name", "kind", "child"}, [][]any{
			{"Customer", "r", "false"}, {"orders", "p", "false"}, {"orders_2026", "r", "true"},
			{"orders_id_seq", "S", "false"}, {"open_orders", "v", "false"},
		}},
	}}
	res, err := Read(context.Background(), openFake(t, f), schema.PostgreSQL)
	if err != nil {
		t.Fatal(err)
	}
	same(t, "postgresql", schema.PostgreSQL, res.Schema, `
		CREATE TABLE "Customer" (id integer GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY, "Name" varchar(80) NOT NULL DEFAULT '?' UNIQUE,
			since timestamp DEFAULT now());
		CREATE TABLE orders (id bigserial PRIMARY KEY, customer_id integer NOT NULL REFERENCES "Customer" (id) ON DELETE CASCADE,
			total numeric(12,2) DEFAULT 0 CHECK (total >= 0), gross numeric GENERATED ALWAYS AS (total * 1.23) STORED);
		CREATE INDEX orders_customer ON orders (customer_id);
		CREATE UNIQUE INDEX orders_lower ON orders (lower((total)::text)) WHERE (total IS NOT NULL);`)
	if res.Schema.Table("Customer") == nil || res.Schema.Tables[0].Name != "Customer" {
		t.Errorf("the name of a table keeps its case: %s", res.Schema)
	}
	kinds := map[string]string{}
	for _, s := range res.Schema.Skipped {
		kinds[s.Name] = s.Kind
	}
	for name, kind := range map[string]string{"orders_2026": "table", "orders_id_seq": "sequence", "open_orders": "view", "touch": "function", "orders_touch": "trigger"} {
		if kinds[name] != kind {
			t.Errorf("skipped %s: %q, want %q (%v)", name, kinds[name], kind, res.Schema.Skipped)
		}
	}
	if len(res.Notes) != 0 || !strings.Contains(res.DDL, `ALTER TABLE ONLY "orders" ADD CONSTRAINT "orders_pkey" PRIMARY KEY (id);`) {
		t.Errorf("notes %v, definitions:\n%s", res.Notes, res.DDL)
	}
}

// TestReadMySQL: definicje z SHOW CREATE TABLE dają ten sam schemat co skrypt; widoki, wyzwalacze i procedury
// trafiają do pominiętych.
// REQ: LIVE-003
func TestReadMySQL(t *testing.T) {
	f := &fake{answers: []answer{
		{"information_schema.TABLES", []string{"name", "type"}, [][]any{{"customer", "BASE TABLE"}, {"open orders", "VIEW"}, {"orders", "BASE TABLE"}}},
		{"SHOW CREATE TABLE `customer`", []string{"Table", "Create Table"}, [][]any{{"customer", []byte("CREATE TABLE `customer` (\n" +
			"  `id` int NOT NULL AUTO_INCREMENT,\n  `name` varchar(80) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '?',\n" +
			"  `since` datetime DEFAULT CURRENT_TIMESTAMP,\n  PRIMARY KEY (`id`),\n  UNIQUE KEY `name` (`name`)\n" +
			") ENGINE=InnoDB AUTO_INCREMENT=17 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci")}}},
		{"SHOW CREATE TABLE `orders`", []string{"Table", "Create Table"}, [][]any{{"orders", "CREATE TABLE `orders` (\n" +
			"  `id` bigint unsigned NOT NULL AUTO_INCREMENT,\n  `customer_id` int NOT NULL,\n  `total` decimal(12,2) DEFAULT '0.00',\n" +
			"  PRIMARY KEY (`id`),\n  KEY `orders_customer` (`customer_id`),\n" +
			"  CONSTRAINT `orders_ibfk_1` FOREIGN KEY (`customer_id`) REFERENCES `customer` (`id`) ON DELETE CASCADE,\n" +
			"  CONSTRAINT `orders_chk_1` CHECK ((`total` >= 0))\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4"}}},
		{"information_schema.TRIGGERS", []string{"name"}, [][]any{{"orders_touch"}}},
		{"information_schema.ROUTINES", []string{"name"}, [][]any{{"touch"}}},
	}}
	res, err := Read(context.Background(), openFake(t, f), schema.MySQL)
	if err != nil {
		t.Fatal(err)
	}
	same(t, "mysql", schema.MySQL, res.Schema, "CREATE TABLE customer (id int NOT NULL AUTO_INCREMENT PRIMARY KEY, name varchar(80) NOT NULL DEFAULT '?' UNIQUE, since datetime DEFAULT CURRENT_TIMESTAMP);"+
		"CREATE TABLE orders (id bigint unsigned NOT NULL AUTO_INCREMENT PRIMARY KEY, customer_id int NOT NULL, total decimal(12,2) DEFAULT 0, "+
		"FOREIGN KEY (customer_id) REFERENCES customer (id) ON DELETE CASCADE, CHECK (total >= 0));")
	if len(res.Schema.Skipped) != 3 || res.Schema.Skipped[0].Name != "open orders" || res.Schema.Skipped[0].Kind != "view" {
		t.Errorf("skipped: %v", res.Schema.Skipped)
	}
}

// TestReadErrors: nieznany silnik, błąd zapytania i definicja nie do odczytania mają stałe kody.
// REQ: LIVE-004
func TestReadErrors(t *testing.T) {
	var e *Error
	if _, err := Read(context.Background(), openFake(t, &fake{}), "oracle"); !errors.As(err, &e) || e.Code != ErrEngine {
		t.Errorf("unknown engine: %v", err)
	}
	if _, err := Read(context.Background(), openFake(t, &fake{failOn: "sqlite_master"}), schema.SQLite); !errors.As(err, &e) || e.Code != ErrQuery || e.SQL == "" || e.Unwrap() == nil {
		t.Errorf("a failed query: %v", err)
	}
	if !strings.HasPrefix(e.Error(), "livedb.query: ") || !strings.HasSuffix(e.Error(), "fake failure") {
		t.Errorf("the text of the error: %s", e.Error())
	}
	f := &fake{answers: []answer{{"sqlite_master", []string{"sql"}, [][]any{{"CREATE TABLE t (a int, b text)"}, {nil}}}}}
	res, err := Read(context.Background(), openFake(t, f), "SQLite3")
	if err != nil || len(res.Schema.Tables) != 1 || len(res.Schema.Tables[0].Columns) != 2 {
		t.Errorf("sqlite from definitions: %v %v", res, err)
	}
}

// TestApply: Apply wykonuje polecenia po kolei, pomija wyłączone, po błędzie wycofuje transakcję i podaje
// numer polecenia; skrypt dla MySQL nie ma transakcji, więc niczego nie wycofuje.
// REQ: LIVE-002
func TestApply(t *testing.T) {
	sc := &ddl.Script{Engine: schema.PostgreSQL, Statements: []ddl.Statement{
		{SQL: "BEGIN", Kind: ddl.Begin},
		{SQL: "ALTER TABLE a ADD COLUMN x int"},
		{SQL: "DROP TABLE gone", Disabled: true},
		{SQL: "ALTER TABLE b ADD COLUMN y int"},
		{SQL: "COMMIT", Kind: ddl.Commit},
	}}
	f := &fake{}
	if err := ApplyDB(context.Background(), openFake(t, f), sc); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(f.log, "; "); got != "BEGIN; ALTER TABLE a ADD COLUMN x int; ALTER TABLE b ADD COLUMN y int; COMMIT" {
		t.Errorf("executed: %s", got)
	}
	f = &fake{failOn: "ALTER TABLE b"}
	err := ApplyDB(context.Background(), openFake(t, f), sc)
	var e *Error
	if !errors.As(err, &e) || e.Code != ErrExec || e.Statement != 3 || e.SQL != "ALTER TABLE b ADD COLUMN y int" {
		t.Fatalf("a failed statement: %v", err)
	}
	if got := strings.Join(f.log, "; "); got != "BEGIN; ALTER TABLE a ADD COLUMN x int; ALTER TABLE b ADD COLUMN y int; ROLLBACK" {
		t.Errorf("executed: %s", got)
	}
	f = &fake{failOn: "ALTER TABLE b"}
	my := &ddl.Script{Engine: schema.MySQL, Statements: []ddl.Statement{{SQL: "ALTER TABLE a ADD COLUMN x int"}, {SQL: "ALTER TABLE b ADD COLUMN y int"}}}
	if err := ApplyDB(context.Background(), openFake(t, f), my); !errors.As(err, &e) || e.Statement != 1 {
		t.Fatalf("mysql: %v", err)
	}
	if got := strings.Join(f.log, "; "); strings.Contains(got, "ROLLBACK") {
		t.Errorf("mysql has no transaction to roll back: %s", got)
	}
}
