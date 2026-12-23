// Command compare runs gosqldiffgo and other schema tools on the same task and writes what each of them did.
//
// The task: a database holds the old schema of a pair from testdata/pairs (with its rows), a second database
// holds the new schema. Every candidate is asked to change the first database into the second, with destructive
// changes allowed. The judge then asks the engine's own catalogue about both databases and compares the
// answers; it uses no code of any candidate. See docs/methodology.md.
//
// The other tools are run as programs found in PATH. Their source code is never read (docs/provenance.md).
package main

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
	_ "modernc.org/sqlite"

	"github.com/polestorm/gosqldiffgo/ddl"
	"github.com/polestorm/gosqldiffgo/diff"
	"github.com/polestorm/gosqldiffgo/livedb"
	"github.com/polestorm/gosqldiffgo/schema"
	"github.com/polestorm/gosqldiffgo/sqlread"
)

const prefix = "sqldiff_test_" // every database this program makes or drops has this prefix

var ctx = context.Background()

// target names one database of one engine in every form a candidate may need.
type target struct {
	engine schema.Engine
	name   string // database name, or the path of the SQLite file
	host   string
	port   string
	user   string
	pass   string
}

func (t target) open() (*sql.DB, error) {
	switch t.engine {
	case schema.SQLite:
		db, err := sql.Open("sqlite", "file:"+t.name+"?_pragma=foreign_keys(1)")
		if err == nil {
			db.SetMaxOpenConns(1)
		}
		return db, err
	case schema.MySQL:
		cfg := mysql.NewConfig()
		cfg.User, cfg.Passwd, cfg.Net, cfg.Addr, cfg.DBName = t.user, t.pass, "tcp", t.host+":"+t.port, t.name
		return sql.Open("mysql", cfg.FormatDSN())
	}
	return sql.Open("pgx", t.url("postgres"))
}

// url gives the database as a URL with the given scheme (atlas and pgx read this form).
func (t target) url(scheme string) string {
	switch t.engine {
	case schema.SQLite:
		return "sqlite://" + t.name + "?_fk=1"
	case schema.MySQL:
		u := url.URL{Scheme: scheme, Host: t.host + ":" + t.port, Path: "/" + t.name}
		u.User = url.UserPassword(t.user, t.pass)
		if t.pass == "" {
			u.User = url.User(t.user)
		}
		return u.String()
	}
	u := url.URL{Scheme: scheme, Host: t.host + ":" + t.port, Path: "/" + t.name, RawQuery: "sslmode=disable"}
	u.User = url.UserPassword(t.user, t.pass)
	if t.pass == "" {
		u.User = url.User(t.user)
	}
	return u.String()
}

// server is one engine: how to make and drop the databases of a run.
type server struct {
	engine schema.Engine
	admin  *sql.DB
	base   target
	dir    string // SQLite: the directory of the files
}

func (s *server) fresh(name string) (target, error) {
	t := s.base
	if !strings.HasPrefix(name, prefix) {
		return t, fmt.Errorf("a database of this program must be named %s…", prefix)
	}
	if s.engine == schema.SQLite {
		t.name = filepath.Join(s.dir, name+".db")
		os.Remove(t.name)
		return t, nil
	}
	t.name = name
	if err := s.drop(name); err != nil {
		return t, err
	}
	_, err := s.admin.ExecContext(ctx, "CREATE DATABASE "+ddl.Quote(s.engine, name))
	return t, err
}

func (s *server) drop(name string) error {
	if !strings.HasPrefix(name, prefix) {
		return fmt.Errorf("a database of this program must be named %s…", prefix)
	}
	switch s.engine {
	case schema.SQLite:
		os.Remove(filepath.Join(s.dir, name+".db"))
		return nil
	case schema.PostgreSQL:
		_, err := s.admin.ExecContext(ctx, "DROP DATABASE IF EXISTS "+ddl.Quote(s.engine, name)+" WITH (FORCE)")
		return err
	}
	_, err := s.admin.ExecContext(ctx, "DROP DATABASE IF EXISTS "+ddl.Quote(s.engine, name))
	return err
}

// candidate changes database a into the schema of database b and returns what it printed.
type candidate struct {
	name    string
	engines []schema.Engine
	run     func(s *server, a, b target, work string) (string, error)
}

func tool(work string, stdin string, name string, args ...string) (string, error) {
	c, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(c, name, args...)
	cmd.Dir = work
	cmd.Stdin = strings.NewReader(stdin)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	err := cmd.Run()
	return out.String(), err
}

func sqldefArgs(t target) (string, []string) {
	switch t.engine {
	case schema.SQLite:
		return "sqlite3def", []string{t.name}
	case schema.MySQL:
		args := []string{"-u", t.user, "-h", t.host, "-P", t.port}
		if t.pass != "" {
			args = append(args, "-p", t.pass)
		}
		return "mysqldef", append(args, t.name)
	}
	args := []string{"-U", t.user, "-h", t.host, "-p", t.port}
	if t.pass != "" {
		args = append(args, "-W", t.pass)
	}
	return "psqldef", append(args, t.name)
}

var migraPath = flag.String("migra", "migra", "the migra program (a Python tool; docs/methodology.md says how it was installed)")

var candidates = []candidate{
	{"gosqldiffgo", schema.Engines, func(s *server, a, b target, work string) (string, error) {
		da, err := a.open()
		if err != nil {
			return "", err
		}
		defer da.Close()
		db, err := b.open()
		if err != nil {
			return "", err
		}
		defer db.Close()
		old, err := livedb.Read(ctx, da, s.engine)
		if err != nil {
			return "", err
		}
		want, err := livedb.Read(ctx, db, s.engine)
		if err != nil {
			return "", err
		}
		opts := ddl.Options{Destructive: true}
		if s.engine == schema.SQLite {
			opts.SQLiteVersion, _ = livedb.Version(ctx, da, s.engine)
		}
		sc, err := ddl.Alter(diff.Compare(old.Schema, want.Schema, diff.Options{Engine: s.engine}), opts)
		if err != nil {
			return "", err
		}
		return sc.String(), livedb.ApplyDB(ctx, da, sc)
	}},
	{"atlas", schema.Engines, func(s *server, a, b target, work string) (string, error) {
		scheme := map[schema.Engine]string{schema.MySQL: "mysql", schema.PostgreSQL: "postgres"}[s.engine]
		ua, ub := a.url(scheme), b.url(scheme)
		if s.engine == schema.PostgreSQL {
			ua, ub = ua+"&search_path=public", ub+"&search_path=public"
		}
		return tool(work, "", "atlas", "schema", "apply", "--url", ua, "--to", ub, "--auto-approve", "--skip-lock")
	}},
	{"sqldef", schema.Engines, func(s *server, a, b target, work string) (string, error) {
		name, args := sqldefArgs(b)
		desired, err := tool(work, "", name, append(args, "--export")...)
		if err != nil {
			return desired, err
		}
		name, args = sqldefArgs(a)
		out, err := tool(work, desired, name, append(args, "--apply", "--enable-drop")...)
		return out, err
	}},
	{"migra", []schema.Engine{schema.PostgreSQL}, func(s *server, a, b target, work string) (string, error) {
		// migra tylko pisze skrypt (kod wyjścia 2 znaczy „są różnice”); wykonujemy go sami jednym poleceniem
		out, err := tool(work, "", *migraPath, "--unsafe", "--schema", "public", a.url("postgresql+psycopg2"), b.url("postgresql+psycopg2"))
		var exit *exec.ExitError
		if err != nil && !(errors.As(err, &exit) && exit.ExitCode() == 2) {
			return out, err
		}
		script := out
		if i := strings.Index(script, "\n"); strings.Contains(script, "pkg_resources") && i >= 0 {
			// ostrzeżenie Pythona o przestarzałym module stoi przed skryptem
			script = script[strings.LastIndex(script, "pkg_resource_stream")+len("pkg_resource_stream"):]
		}
		if strings.TrimSpace(script) == "" {
			return out, nil
		}
		db, err := a.open()
		if err != nil {
			return out, err
		}
		defer db.Close()
		_, err = db.ExecContext(ctx, script)
		return out, err
	}},
	{"skeema", []schema.Engine{schema.MySQL}, func(s *server, a, b target, work string) (string, error) {
		dir := filepath.Join(work, "skeema")
		os.RemoveAll(dir)
		conn := []string{"-h", b.host, "-P", b.port, "-u", b.user}
		if b.pass != "" {
			conn = append(conn, "-p"+b.pass)
		}
		out, err := tool(work, "", "skeema", append([]string{"init", "-d", dir, "--schema", b.name}, conn...)...)
		if err != nil {
			return out, err
		}
		file := filepath.Join(dir, ".skeema")
		cfg, err := os.ReadFile(file)
		if err != nil {
			return out, err
		}
		if err := os.WriteFile(file, bytes.ReplaceAll(cfg, []byte("schema="+b.name), []byte("schema="+a.name)), 0o644); err != nil {
			return out, err
		}
		args := []string{"push", "--allow-unsafe", "--temp-schema", prefix + "skeema_tmp"}
		if b.pass != "" {
			args = append(args, "-p"+b.pass)
		}
		push, err := tool(dir, "", "skeema", args...)
		return out + push, err
	}},
}

// fingerprint asks the engine's catalogue what the database holds. Left out, for every candidate alike: names
// of constraints and indexes and the order of columns (a candidate is free in them), the length in the
// declared type of a SQLite column (SQLite ignores it), and the spelling of a numeric default (1.0 and 1).
func fingerprint(t target) ([]string, error) {
	db, err := t.open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	var out []string
	query := func(label, q string, args ...any) error {
		rows, err := db.QueryContext(ctx, q, args...)
		if err != nil {
			return fmt.Errorf("%s: %w", label, err)
		}
		defer rows.Close()
		cols, _ := rows.Columns()
		for rows.Next() {
			vals := make([]sql.NullString, len(cols))
			ptrs := make([]any, len(cols))
			for i := range vals {
				ptrs[i] = &vals[i]
			}
			if err := rows.Scan(ptrs...); err != nil {
				return err
			}
			parts := []string{label}
			for _, v := range vals {
				if v.Valid {
					// 1.0 i 1 to ta sama wartość domyślna; silniki trzymają ją tak, jak była zapisana
					if f, err := strconv.ParseFloat(v.String, 64); err == nil && label == "column" && strings.Contains(v.String, ".") {
						v.String = strconv.FormatFloat(f, 'f', -1, 64)
					}
					parts = append(parts, v.String)
				} else {
					parts = append(parts, "<null>")
				}
			}
			out = append(out, strings.Join(parts, " | "))
		}
		return rows.Err()
	}
	switch t.engine {
	case schema.MySQL:
		for _, q := range [][2]string{
			{"column", `SELECT table_name, column_name, column_type, is_nullable, column_default, extra, collation_name
				FROM information_schema.columns WHERE table_schema = ?`},
			{"index", `SELECT table_name, non_unique, GROUP_CONCAT(column_name ORDER BY seq_in_index), index_name = 'PRIMARY'
				FROM information_schema.statistics WHERE table_schema = ? GROUP BY table_name, index_name, non_unique`},
			{"foreign key", `SELECT k.table_name, GROUP_CONCAT(k.column_name ORDER BY k.ordinal_position), k.referenced_table_name,
				GROUP_CONCAT(k.referenced_column_name ORDER BY k.ordinal_position), r.update_rule, r.delete_rule
				FROM information_schema.key_column_usage k JOIN information_schema.referential_constraints r
				ON r.constraint_schema = k.constraint_schema AND r.constraint_name = k.constraint_name
				WHERE k.table_schema = ? AND k.referenced_table_name IS NOT NULL GROUP BY k.table_name, k.constraint_name, k.referenced_table_name, r.update_rule, r.delete_rule`},
			{"check", `SELECT t.table_name, c.check_clause FROM information_schema.check_constraints c
				JOIN information_schema.table_constraints t ON t.constraint_schema = c.constraint_schema AND t.constraint_name = c.constraint_name
				WHERE c.constraint_schema = ?`},
		} {
			if err := query(q[0], q[1], t.name); err != nil {
				return nil, err
			}
		}
	case schema.PostgreSQL:
		for _, q := range [][2]string{
			{"column", `SELECT table_name, column_name, data_type, udt_name, character_maximum_length, numeric_precision, numeric_scale,
				is_nullable, column_default, is_identity, identity_generation, collation_name
				FROM information_schema.columns WHERE table_schema = 'public'`},
			{"constraint", `SELECT c.relname, pg_get_constraintdef(con.oid) FROM pg_constraint con JOIN pg_class c ON c.oid = con.conrelid
				JOIN pg_namespace n ON n.oid = c.relnamespace WHERE n.nspname = 'public' AND con.contype IN ('p', 'u', 'f', 'c')`},
			{"index", `SELECT c.relname, regexp_replace(pg_get_indexdef(i.indexrelid), ' INDEX .* ON ', ' INDEX ON ')
				FROM pg_index i JOIN pg_class c ON c.oid = i.indrelid JOIN pg_namespace n ON n.oid = c.relnamespace
				WHERE n.nspname = 'public' AND NOT EXISTS (SELECT 1 FROM pg_constraint con WHERE con.conindid = i.indexrelid)`},
		} {
			if err := query(q[0], q[1]); err != nil {
				return nil, err
			}
		}
	default:
		for _, q := range [][2]string{
			{"column", `SELECT m.name, p.name, CASE WHEN instr(p.type, '(') > 0 THEN trim(substr(lower(p.type), 1, instr(p.type, '(') - 1)) ELSE lower(p.type) END,
				p."notnull", p.dflt_value, p.pk FROM sqlite_master m, pragma_table_info(m.name) p
				WHERE m.type = 'table' AND m.name NOT LIKE 'sqlite_%'`},
			{"index", `SELECT m.name, l."unique", l.partial, (SELECT group_concat(name) FROM (SELECT name FROM pragma_index_info(l.name) ORDER BY seqno))
				FROM sqlite_master m, pragma_index_list(m.name) l WHERE m.type = 'table' AND m.name NOT LIKE 'sqlite_%'`},
			{"foreign key", `SELECT m.name, f."table", group_concat(f."from"), group_concat(f."to"), f.on_update, f.on_delete
				FROM sqlite_master m, pragma_foreign_key_list(m.name) f WHERE m.type = 'table' AND m.name NOT LIKE 'sqlite_%' GROUP BY m.name, f.id`},
		} {
			if err := query(q[0], q[1]); err != nil {
				return nil, err
			}
		}
		// warunki check SQLite trzyma tylko w tekście definicji tabeli
		rows, err := db.QueryContext(ctx, `SELECT name, sql FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%'`)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var name, text string
			if err := rows.Scan(&name, &text); err != nil {
				return nil, err
			}
			for _, c := range checks(text) {
				out = append(out, "check | "+name+" | "+c)
			}
		}
	}
	sort.Strings(out)
	return out, nil
}

var checkStart = regexp.MustCompile(`(?i)\bCHECK\s*\(`)

// checks returns the conditions of the CHECK constraints in the text of a SQLite table, without spaces, quotes
// and case.
func checks(text string) []string {
	var out []string
	for _, loc := range checkStart.FindAllStringIndex(text, -1) {
		depth, end := 1, loc[1]
		for end < len(text) && depth > 0 {
			switch text[end] {
			case '(':
				depth++
			case ')':
				depth--
			}
			end++
		}
		c := strings.ToLower(text[loc[1]:max(end-1, loc[1])])
		c = strings.NewReplacer(" ", "", "\n", "", "\t", "", `"`, "", "`", "", "(", "", ")", "").Replace(c)
		out = append(out, c)
	}
	return out
}

func counts(t target, tables []string) (map[string]int, error) {
	db, err := t.open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	out := map[string]int{}
	for _, name := range tables {
		var n int
		if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+ddl.Quote(t.engine, name)).Scan(&n); err != nil {
			continue // the table is gone
		}
		out[name] = n
	}
	return out, nil
}

// build makes a database from a schema of the pair, written for the engine by ddl.Create, and loads the rows.
func build(t target, s *schema.Schema, rows string) error {
	db, err := t.open()
	if err != nil {
		return err
	}
	defer db.Close()
	if err := livedb.ApplyDB(ctx, db, ddl.Create(s, t.engine)); err != nil {
		return err
	}
	for _, st := range strings.Split(rows, ";\n") {
		if strings.TrimSpace(st) == "" {
			continue
		}
		if _, err := db.ExecContext(ctx, st); err != nil {
			return fmt.Errorf("rows: %w", err)
		}
	}
	return nil
}

func readPair(dir string) (old, new *schema.Schema, rows string, err error) {
	read := func(name string) (*schema.Schema, error) {
		src, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return nil, err
		}
		res, err := sqlread.Read(src, sqlread.Options{})
		if err != nil {
			return nil, err
		}
		return res.Schema, nil
	}
	if old, err = read("old.sql"); err != nil {
		return
	}
	if new, err = read("new.sql"); err != nil {
		return
	}
	data, _ := os.ReadFile(filepath.Join(dir, "data.sql"))
	return old, new, string(data), nil
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	lines := strings.Split(s, "\n")
	last := strings.TrimSpace(lines[len(lines)-1])
	if len(last) > 160 {
		last = last[:160] + "…"
	}
	return last
}

func main() {
	pairsDir := flag.String("pairs", "../../testdata/pairs", "the directory of the pairs")
	mysqlDSN := flag.String("mysql", os.Getenv("SQLDIFF_TEST_MYSQL"), "MySQL server as a driver DSN, e.g. root@tcp(127.0.0.1:3306)/")
	pgURL := flag.String("postgres", os.Getenv("SQLDIFF_TEST_POSTGRES"), "PostgreSQL server as a URL, e.g. postgres://user@127.0.0.1:5432/postgres")
	verbose := flag.Bool("v", false, "print what every candidate printed")
	only := flag.String("only", "", "run only this candidate")
	skip := flag.String("skip", "13-same", "pairs to leave out, separated by commas (13-same is one schema spelled in two ways: whether upper and lower case names are one name is a matter of definition, not of correctness)")
	flag.Parse()

	work, err := os.MkdirTemp("", "sqldiff-compare-")
	if err != nil {
		fatal(err)
	}
	defer os.RemoveAll(work)
	servers := []*server{{engine: schema.SQLite, dir: work, base: target{engine: schema.SQLite}}}
	if *mysqlDSN != "" {
		cfg, err := mysql.ParseDSN(*mysqlDSN)
		if err != nil {
			fatal(err)
		}
		admin, err := sql.Open("mysql", *mysqlDSN)
		if err != nil {
			fatal(err)
		}
		host, port, _ := strings.Cut(cfg.Addr, ":")
		servers = append(servers, &server{engine: schema.MySQL, admin: admin, base: target{engine: schema.MySQL, host: host, port: port, user: cfg.User, pass: cfg.Passwd}})
	}
	if *pgURL != "" {
		u, err := url.Parse(*pgURL)
		if err != nil {
			fatal(err)
		}
		admin, err := sql.Open("pgx", *pgURL)
		if err != nil {
			fatal(err)
		}
		pass, _ := u.User.Password()
		servers = append(servers, &server{engine: schema.PostgreSQL, admin: admin, base: target{engine: schema.PostgreSQL, host: u.Hostname(), port: u.Port(), user: u.User.Username(), pass: pass}})
	}
	entries, err := os.ReadDir(*pairsDir)
	if err != nil {
		fatal(err)
	}
	type key struct{ candidate, engine, rows string }
	reached, total := map[key]int{}, map[key]int{}
	nameA, nameB := fmt.Sprintf("%s%d_a", prefix, os.Getpid()), fmt.Sprintf("%s%d_b", prefix, os.Getpid())
	fmt.Println("# candidate | engine | pair | rows | outcome | detail")
	for _, s := range servers {
		for _, e := range entries {
			if !e.IsDir() || strings.Contains(","+*skip+",", ","+e.Name()+",") {
				continue
			}
			old, new, rows, err := readPair(filepath.Join(*pairsDir, e.Name()))
			if err != nil {
				fatal(err)
			}
			b, err := s.fresh(nameB)
			if err != nil {
				fatal(err)
			}
			if err := build(b, new, ""); err != nil {
				fatal(fmt.Errorf("%s %s: the new schema: %w", s.engine, e.Name(), err))
			}
			want, err := fingerprint(b)
			if err != nil {
				fatal(err)
			}
			var tables []string
			for _, t := range old.Tables {
				tables = append(tables, t.Name)
			}
			for _, c := range candidates {
				if *only != "" && c.name != *only {
					continue
				}
				supported := false
				for _, eng := range c.engines {
					supported = supported || eng == s.engine
				}
				if !supported {
					continue
				}
				for _, withRows := range []string{"empty", "rows"} {
					data := ""
					if withRows == "rows" {
						if rows == "" {
							continue
						}
						data = rows
					}
					a, err := s.fresh(nameA)
					if err != nil {
						fatal(err)
					}
					if err := build(a, old, data); err != nil {
						fatal(fmt.Errorf("%s %s: the old schema: %w", s.engine, e.Name(), err))
					}
					before, _ := counts(a, tables)
					out, runErr := c.run(s, a, b, work)
					got, err := fingerprint(a)
					if err != nil {
						fatal(err)
					}
					after, _ := counts(a, tables)
					outcome, detail := "reached", ""
					if d := difference(want, got); len(d) > 0 {
						outcome, detail = "differs", fmt.Sprintf("%d line(s), first: %s", len(d), d[0])
						if runErr != nil {
							outcome, detail = "failed", firstLine(out+"\n"+runErr.Error())
						}
					} else {
						for name, n := range after {
							if before[name] != n {
								outcome, detail = "rows lost", fmt.Sprintf("%s: %d -> %d", name, before[name], n)
							}
						}
					}
					k := key{c.name, string(s.engine), withRows}
					total[k]++
					if outcome == "reached" {
						reached[k]++
					}
					fmt.Printf("%s | %s | %s | %s | %s | %s\n", c.name, s.engine, e.Name(), withRows, outcome, detail)
					if *verbose {
						fmt.Println(indent(out))
					}
				}
			}
		}
		s.drop(nameA)
		s.drop(nameB)
		if s.engine == schema.MySQL {
			s.drop(prefix + "skeema_tmp")
		}
	}
	fmt.Println("\n# summary: candidate | engine | rows | reached / tasks")
	var keys []key
	for k := range total {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		a, b := keys[i], keys[j]
		return a.candidate+a.engine+a.rows < b.candidate+b.engine+b.rows
	})
	for _, k := range keys {
		fmt.Printf("%s | %s | %s | %d / %d\n", k.candidate, k.engine, k.rows, reached[k], total[k])
	}
}

// difference lists the lines that only one of the two fingerprints has.
func difference(want, got []string) []string {
	in := map[string]int{}
	for _, l := range want {
		in[l]++
	}
	var out []string
	for _, l := range got {
		if in[l] > 0 {
			in[l]--
		} else {
			out = append(out, "unexpected: "+l)
		}
	}
	for _, l := range want {
		if in[l] > 0 {
			in[l]--
			out = append(out, "missing: "+l)
		}
	}
	return out
}

func indent(s string) string {
	return "    " + strings.ReplaceAll(strings.TrimRight(s, "\n"), "\n", "\n    ")
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "compare:", err)
	os.Exit(1)
}
