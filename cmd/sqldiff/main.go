// Command sqldiff compares two database schemas and writes the script that turns the first into the second,
// the list of changes, or a report in XML.
//
//	sqldiff [flags] OLD NEW
//
// OLD and NEW are each a script (schema.sql), an SQLite database file, or a live database:
//
//	sqlite:app.db
//	mysql:user:password@tcp(127.0.0.1:3306)/shop
//	postgres://user:password@127.0.0.1:5432/shop
//
// A database is only read: sqldiff never runs the script it writes. The exit status is 0 when the schemas do
// not differ, 1 when they do and 2 when the comparison could not be made.
package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"

	"github.com/polestorm/gosqldiffgo/ddl"
	"github.com/polestorm/gosqldiffgo/diff"
	"github.com/polestorm/gosqldiffgo/livedb"
	"github.com/polestorm/gosqldiffgo/report"
	"github.com/polestorm/gosqldiffgo/schema"
	"github.com/polestorm/gosqldiffgo/sqlread"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
	_ "modernc.org/sqlite"
)

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

const usage = `usage: sqldiff [flags] OLD NEW

OLD and NEW: a script (schema.sql), an SQLite database file, or a database:
  sqlite:PATH    mysql:DSN    postgres://USER:PASSWORD@HOST:PORT/DATABASE
Databases are only read. Exit status: 0 no differences, 1 differences, 2 failure.

`

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("sqldiff", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { fmt.Fprint(stderr, usage); fs.PrintDefaults() }
	format := fs.String("format", "script", "what to write: script, list or report (XML)")
	engineName := fs.String("engine", "", "the engine to compare and write the script for: sqlite, mysql or postgresql (default: the engine of OLD)")
	dialect := fs.String("dialect", "", "the dialect of the scripts given as files, when it should not be detected")
	destructive := fs.Bool("destructive", false, "write destructive changes as statements, not as comments")
	safeOnly := fs.Bool("safe-only", false, "leave only safe changes to execute")
	sqliteVersion := fs.String("sqlite-version", "", "the version of the SQLite library that will run the script (e.g. 3.53.3); newer versions need fewer table rebuilds (default: any version)")
	keepCollation := fs.Bool("keep-collation", false, "a column for which NEW names no collation keeps the one it has in OLD")
	checkByName := fs.Bool("check-by-name", false, "take check constraints with the same name as equal (for live MySQL and PostgreSQL)")
	output := fs.String("o", "", "write to this file instead of the standard output")
	quiet := fs.Bool("q", false, "do not write notes of the reader to the standard error")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	fail := func(err error) int {
		fmt.Fprintln(stderr, "sqldiff:", err)
		return 2
	}
	if fs.NArg() != 2 {
		fs.Usage()
		return 2
	}
	var engine, fileEngine schema.Engine
	var ok bool
	if *engineName != "" {
		if engine, ok = schema.ParseEngine(*engineName); !ok {
			return fail(fmt.Errorf("unknown engine %q", *engineName))
		}
	}
	if *dialect != "" {
		if fileEngine, ok = schema.ParseEngine(*dialect); !ok {
			return fail(fmt.Errorf("unknown dialect %q", *dialect))
		}
	}
	switch *format {
	case "script", "list", "report":
	default:
		return fail(fmt.Errorf("unknown format %q", *format))
	}
	notes := stderr
	if *quiet {
		notes = io.Discard
	}
	ctx := context.Background()
	old, oldLive, err := load(ctx, fs.Arg(0), fileEngine, notes)
	if err != nil {
		return fail(err)
	}
	new, newLive, err := load(ctx, fs.Arg(1), fileEngine, notes)
	if err != nil {
		return fail(err)
	}
	if engine == "" {
		// skrypt wykonuje się na starej stronie, więc to jej silnik rozstrzyga
		switch {
		case oldLive:
			engine = old.Engine
		case old.Engine != "":
			engine = old.Engine
		case newLive:
			engine = new.Engine
		}
	}
	res := diff.Compare(old, new, diff.Options{Engine: engine, CheckByName: *checkByName, KeepCollation: *keepCollation})
	var out []byte
	switch *format {
	case "list":
		out = []byte(res.String())
	default:
		sc, err := ddl.Alter(res, ddl.Options{Destructive: *destructive, SafeOnly: *safeOnly, SQLiteVersion: *sqliteVersion})
		if err != nil {
			return fail(fmt.Errorf("%w; name it with -engine", err))
		}
		if *format == "report" {
			out = report.New(res, sc).XML()
		} else {
			out = []byte(sc.String())
		}
	}
	if *output != "" {
		if err := os.WriteFile(*output, out, 0o644); err != nil {
			return fail(err)
		}
	} else if _, err := stdout.Write(out); err != nil {
		return fail(err)
	}
	if len(res.Changes) > 0 {
		return 1
	}
	return 0
}

// load czyta schemat ze skryptu, z pliku bazy SQLite albo z żywej bazy; live mówi, że to była baza.
func load(ctx context.Context, source string, fileEngine schema.Engine, notes io.Writer) (s *schema.Schema, live bool, err error) {
	driver, dsn, engine := "", "", schema.Engine("")
	switch {
	case strings.HasPrefix(source, "sqlite:"):
		driver, dsn, engine = "sqlite", sqliteDSN(strings.TrimPrefix(source, "sqlite:")), schema.SQLite
	case strings.HasPrefix(source, "mysql:"):
		driver, dsn, engine = "mysql", strings.TrimPrefix(source, "mysql:"), schema.MySQL
	case strings.HasPrefix(source, "postgres://"), strings.HasPrefix(source, "postgresql://"):
		driver, dsn, engine = "pgx", source, schema.PostgreSQL
	default:
		data, err := os.ReadFile(source)
		if err != nil {
			return nil, false, err
		}
		if !strings.HasPrefix(string(data), "SQLite format 3\x00") {
			res, err := sqlread.Read(data, sqlread.Options{Engine: fileEngine})
			if err != nil {
				return nil, false, fmt.Errorf("%s: %w", source, err)
			}
			for _, n := range res.Warnings() {
				where := source
				if n.Line > 0 {
					where = fmt.Sprintf("%s:%d", source, n.Line)
				}
				fmt.Fprintf(notes, "%s: %s: %s\n", where, n.Code, n.Text)
			}
			return res.Schema, false, nil
		}
		driver, dsn, engine = "sqlite", sqliteDSN(source), schema.SQLite
	}
	db, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, true, fmt.Errorf("%s: %w", redact(source), err)
	}
	defer db.Close()
	res, err := livedb.Read(ctx, db, engine)
	if err != nil {
		return nil, true, fmt.Errorf("%s: %w", redact(source), err)
	}
	for _, n := range res.Notes {
		fmt.Fprintf(notes, "%s: %s: %s\n", redact(source), n.Code, n.Text)
	}
	return res.Schema, true, nil
}

// sqliteDSN otwiera plik tylko do odczytu: polecenie niczego w bazie nie zmienia i nie zakłada pliku, którego
// nie ma.
func sqliteDSN(path string) string {
	return (&url.URL{Scheme: "file", Opaque: url.PathEscape(path), RawQuery: "mode=ro"}).String()
}

// redact usuwa hasło z adresu bazy, zanim trafi do komunikatu.
func redact(source string) string {
	at := strings.LastIndex(source, "@")
	if at < 0 {
		return source
	}
	head := source[:at]
	start := strings.Index(head, "://")
	if start >= 0 {
		start += 3
	} else {
		start = strings.Index(head, ":") + 1
	}
	if colon := strings.Index(head[start:], ":"); colon >= 0 {
		return head[:start+colon] + ":***" + source[at:]
	}
	return source
}
