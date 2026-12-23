// Package livedb reads the schema of a live database and runs a script on it, through database/sql and a
// connection the caller opens. The library links no driver: the caller imports the one it uses.
//
//	db, _ := sql.Open("sqlite", "app.db")
//	live, err := livedb.Read(ctx, db, schema.SQLite)
//	res := diff.Compare(live.Schema, wanted, diff.Options{Engine: schema.SQLite})
//
// The schema is read the way the engine itself writes it down (the SQL kept in sqlite_schema, SHOW CREATE TABLE,
// the definitions pg_catalog gives) and then read by package sqlread, so a database and the script it was made
// from give the same schema.
package livedb

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/polestorm/gosqldiffgo/ddl"
	"github.com/polestorm/gosqldiffgo/schema"
	"github.com/polestorm/gosqldiffgo/sqlread"
)

// Error codes of package livedb.
const (
	ErrEngine = "livedb.engine" // the engine is not one of schema.Engines, or the script is for another engine
	ErrQuery  = "livedb.query"  // a query that reads the schema failed
	ErrRead   = "livedb.read"   // the definitions the engine gave could not be read as a schema
	ErrExec   = "livedb.exec"   // a statement of the script failed; the transaction was rolled back where there was one
	ErrVerify = "livedb.verify" // a verification query of the script returned rows; the transaction was rolled back
)

// Error is a failure to read a database or to run a script. Err is the error of the driver, when there is one.
type Error struct {
	Code      string
	Message   string
	Statement int    // for ErrExec and ErrVerify: the index of the statement in Script.Statements; otherwise -1
	SQL       string // the statement or query that failed
	Err       error
}

// Error returns the code, the message and the error of the driver.
func (e *Error) Error() string {
	out := e.Code + ": " + e.Message
	if e.Err != nil {
		out += ": " + e.Err.Error()
	}
	return out
}

// Unwrap returns the error of the driver.
func (e *Error) Unwrap() error { return e.Err }

// Queryer is the part of *sql.DB, *sql.Conn and *sql.Tx that Read needs.
type Queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// Execer is the part of *sql.Conn that Apply needs.
type Execer interface {
	Queryer
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// Result is the schema of a live database.
type Result struct {
	Schema *schema.Schema
	// Notes are the notes of the reader of definitions (sqlread) that are warnings: what the database holds that
	// could not be carried into the model.
	Notes []sqlread.Note
	// DDL is the text of definitions the schema was read from, as the engine gave it.
	DDL string
}

// Read reads the schema of the database behind db: for SQLite the main database, for MySQL the current
// database, for PostgreSQL the current schema. It only runs SELECT, PRAGMA-free catalog queries and, on MySQL,
// SHOW CREATE TABLE.
func Read(ctx context.Context, db Queryer, engine schema.Engine) (*Result, error) {
	e, ok := schema.ParseEngine(string(engine))
	if !ok {
		return nil, &Error{Code: ErrEngine, Message: fmt.Sprintf("unknown engine %q", string(engine)), Statement: -1}
	}
	var text string
	var skipped []schema.Skipped
	var err error
	switch e {
	case schema.SQLite:
		text, err = sqliteDDL(ctx, db)
	case schema.MySQL:
		text, skipped, err = mysqlDDL(ctx, db)
	default:
		text, skipped, err = postgresqlDDL(ctx, db)
	}
	if err != nil {
		return nil, err
	}
	res, rerr := sqlread.Read([]byte(text), sqlread.Options{Engine: e, MaxBytes: 1 << 30, MaxTables: 1 << 20})
	if rerr != nil {
		return nil, &Error{Code: ErrRead, Message: "the definitions the engine gave cannot be read", Statement: -1, SQL: text, Err: rerr}
	}
	res.Schema.Skipped = append(res.Schema.Skipped, skipped...)
	return &Result{Schema: res.Schema, Notes: res.Warnings(), DDL: text}, nil
}

// Version returns the version of the engine behind the connection, as the engine gives it: sqlite_version()
// for SQLite ("3.53.3"), version() for MySQL, server_version for PostgreSQL. For SQLite it is the version of
// the library that this connection uses, which is what ddl.Options.SQLiteVersion asks for when the script
// will run on the same connection.
func Version(ctx context.Context, db Queryer, engine schema.Engine) (string, error) {
	query := ""
	switch engine {
	case schema.SQLite:
		query = "SELECT sqlite_version()"
	case schema.MySQL:
		query = "SELECT version()"
	case schema.PostgreSQL:
		query = "SHOW server_version"
	default:
		return "", &Error{Code: ErrEngine, Message: fmt.Sprintf("unknown engine %q", string(engine)), Statement: -1}
	}
	got, err := rows(ctx, db, query)
	if err != nil {
		return "", err
	}
	if len(got) == 0 || len(got[0]) == 0 {
		return "", &Error{Code: ErrQuery, Message: "the engine gave no version", Statement: -1, SQL: query}
	}
	return got[0][0], nil
}

// rows wykonuje zapytanie i oddaje wiersze jako napisy; NULL to pusty napis.
func rows(ctx context.Context, db Queryer, query string, args ...any) ([][]string, error) {
	rs, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, &Error{Code: ErrQuery, Message: "a query that reads the schema failed", Statement: -1, SQL: query, Err: err}
	}
	defer rs.Close()
	cols, err := rs.Columns()
	if err != nil {
		return nil, &Error{Code: ErrQuery, Message: "a query that reads the schema failed", Statement: -1, SQL: query, Err: err}
	}
	var out [][]string
	for rs.Next() {
		vals := make([]sql.NullString, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rs.Scan(ptrs...); err != nil {
			return nil, &Error{Code: ErrQuery, Message: "a row of the schema could not be read", Statement: -1, SQL: query, Err: err}
		}
		row := make([]string, len(cols))
		for i, v := range vals {
			row[i] = v.String
		}
		out = append(out, row)
	}
	if err := rs.Err(); err != nil {
		return nil, &Error{Code: ErrQuery, Message: "a query that reads the schema failed", Statement: -1, SQL: query, Err: err}
	}
	return out, nil
}

// sqliteDDL: SQLite trzyma tekst CREATE każdego obiektu; tabele wewnętrzne (sqlite_…) pomijamy.
func sqliteDDL(ctx context.Context, db Queryer) (string, error) {
	list, err := rows(ctx, db, `SELECT sql FROM sqlite_master WHERE sql IS NOT NULL AND name NOT LIKE 'sqlite\_%' ESCAPE '\'
		ORDER BY CASE type WHEN 'table' THEN 0 WHEN 'index' THEN 1 ELSE 2 END, rowid`)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	for _, r := range list {
		b.WriteString(r[0] + ";\n")
	}
	return b.String(), nil
}

// mysqlDDL: SHOW CREATE TABLE daje definicję w tej samej postaci co mysqldump.
func mysqlDDL(ctx context.Context, db Queryer) (string, []schema.Skipped, error) {
	tables, err := rows(ctx, db, `SELECT TABLE_NAME, TABLE_TYPE FROM information_schema.TABLES WHERE TABLE_SCHEMA = DATABASE() ORDER BY TABLE_NAME`)
	if err != nil {
		return "", nil, err
	}
	var b strings.Builder
	var skipped []schema.Skipped
	for _, t := range tables {
		if t[1] != "BASE TABLE" {
			skipped = append(skipped, schema.Skipped{Kind: strings.ToLower(t[1]), Name: t[0]})
			continue
		}
		def, err := rows(ctx, db, "SHOW CREATE TABLE "+ddl.Quote(schema.MySQL, t[0]))
		if err != nil {
			return "", nil, err
		}
		if len(def) != 1 || len(def[0]) < 2 {
			return "", nil, &Error{Code: ErrQuery, Message: "SHOW CREATE TABLE gave no definition for " + t[0], Statement: -1}
		}
		b.WriteString(def[0][1] + ";\n")
	}
	for _, q := range []struct{ kind, query string }{
		{"trigger", `SELECT TRIGGER_NAME FROM information_schema.TRIGGERS WHERE TRIGGER_SCHEMA = DATABASE() ORDER BY TRIGGER_NAME`},
		{"routine", `SELECT ROUTINE_NAME FROM information_schema.ROUTINES WHERE ROUTINE_SCHEMA = DATABASE() ORDER BY ROUTINE_NAME`},
	} {
		list, err := rows(ctx, db, q.query)
		if err != nil {
			return "", nil, err
		}
		for _, r := range list {
			skipped = append(skipped, schema.Skipped{Kind: q.kind, Name: r[0]})
		}
	}
	return b.String(), skipped, nil
}

// Zapytania do katalogu PostgreSQL: tabele, kolumny, ograniczenia, indeksy, które nie stoją za ograniczeniem.
const (
	pgTables = `SELECT c.relname, c.relkind::text,
		(c.relispartition OR EXISTS (SELECT 1 FROM pg_catalog.pg_inherits i WHERE i.inhrelid = c.oid))::text
		FROM pg_catalog.pg_class c JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = current_schema() AND c.relkind IN ('r', 'p', 'v', 'm', 'S') ORDER BY c.relname`
	pgColumns = `SELECT c.relname, a.attname, pg_catalog.format_type(a.atttypid, a.atttypmod), a.attnotnull::text,
		pg_catalog.pg_get_expr(d.adbin, d.adrelid), a.attidentity::text, a.attgenerated::text,
		(SELECT co.collname FROM pg_catalog.pg_collation co JOIN pg_catalog.pg_type ty ON ty.oid = a.atttypid
			WHERE co.oid = a.attcollation AND a.attcollation <> ty.typcollation)
		FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
		JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
		LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
		WHERE n.nspname = current_schema() AND c.relkind IN ('r', 'p') AND a.attnum > 0 AND NOT a.attisdropped
		ORDER BY c.relname, a.attnum`
	pgConstraints = `SELECT c.relname, con.conname, pg_catalog.pg_get_constraintdef(con.oid)
		FROM pg_catalog.pg_constraint con JOIN pg_catalog.pg_class c ON c.oid = con.conrelid
		JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = current_schema() AND con.contype IN ('p', 'u', 'f', 'c')
		ORDER BY c.relname, CASE con.contype WHEN 'p' THEN 0 WHEN 'u' THEN 1 WHEN 'c' THEN 2 ELSE 3 END, con.conname`
	pgIndexes = `SELECT pg_catalog.pg_get_indexdef(i.indexrelid)
		FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid = i.indrelid
		JOIN pg_catalog.pg_class x ON x.oid = i.indexrelid
		JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = current_schema() AND c.relkind IN ('r', 'p')
		AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_constraint con WHERE con.conindid = i.indexrelid)
		ORDER BY c.relname, x.relname`
	pgRoutines = `SELECT p.proname FROM pg_catalog.pg_proc p JOIN pg_catalog.pg_namespace n ON n.oid = p.pronamespace
		WHERE n.nspname = current_schema() ORDER BY p.proname`
	pgTriggers = `SELECT t.tgname FROM pg_catalog.pg_trigger t JOIN pg_catalog.pg_class c ON c.oid = t.tgrelid
		JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = current_schema() AND NOT t.tgisinternal ORDER BY t.tgname`
)

func postgresqlDDL(ctx context.Context, db Queryer) (string, []schema.Skipped, error) {
	var got [6][][]string
	for i, q := range []string{pgTables, pgColumns, pgConstraints, pgIndexes, pgRoutines, pgTriggers} {
		list, err := rows(ctx, db, q)
		if err != nil {
			return "", nil, err
		}
		got[i] = list
	}
	text, skipped := postgresqlScript(got[0], got[1], got[2], got[3])
	for _, r := range got[4] {
		skipped = append(skipped, schema.Skipped{Kind: "function", Name: r[0]})
	}
	for _, r := range got[5] {
		skipped = append(skipped, schema.Skipped{Kind: "trigger", Name: r[0]})
	}
	return text, skipped, nil
}

// postgresqlScript składa z wierszy katalogu skrypt w postaci, jaką daje pg_dump; czyta go potem sqlread.
func postgresqlScript(tables, columns, constraints, indexes [][]string) (string, []schema.Skipped) {
	q := func(name string) string { return ddl.Quote(schema.PostgreSQL, name) }
	var b strings.Builder
	var skipped []schema.Skipped
	base := map[string]bool{}
	for _, t := range tables {
		name, kind, child := t[0], t[1], t[2] == "true" || t[2] == "t"
		switch {
		case kind == "v":
			skipped = append(skipped, schema.Skipped{Kind: "view", Name: name})
		case kind == "m":
			skipped = append(skipped, schema.Skipped{Kind: "materialized view", Name: name})
		case kind == "S":
			skipped = append(skipped, schema.Skipped{Kind: "sequence", Name: name})
		case child:
			skipped = append(skipped, schema.Skipped{Kind: "table", Name: name})
		default:
			base[name] = true
		}
	}
	byTable := map[string][]string{}
	for _, c := range columns {
		table, name, typ, notNull, def, identity, generated := c[0], c[1], c[2], c[3] == "true" || c[3] == "t", c[4], c[5], c[6]
		line := "    " + q(name) + " " + typ
		switch {
		case generated == "s":
			line += " GENERATED ALWAYS AS (" + def + ") STORED"
		case identity == "a":
			line += " GENERATED ALWAYS AS IDENTITY"
		case identity == "d":
			line += " GENERATED BY DEFAULT AS IDENTITY"
		case def != "":
			line += " DEFAULT " + def
		}
		if notNull {
			line += " NOT NULL"
		}
		if len(c) > 7 && c[7] != "" { // porównanie inne niż domyślne dla typu
			line += " COLLATE " + q(c[7])
		}
		byTable[table] = append(byTable[table], line)
	}
	for _, t := range tables {
		if base[t[0]] {
			b.WriteString("CREATE TABLE " + q(t[0]) + " (\n" + strings.Join(byTable[t[0]], ",\n") + "\n);\n")
		}
	}
	for _, c := range constraints {
		if base[c[0]] {
			b.WriteString("ALTER TABLE ONLY " + q(c[0]) + " ADD CONSTRAINT " + q(c[1]) + " " + c[2] + ";\n")
		}
	}
	for _, x := range indexes {
		b.WriteString(x[0] + ";\n")
	}
	return b.String(), skipped
}
