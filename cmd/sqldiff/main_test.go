package main

import (
	"bytes"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const pairs = "../../testdata/pairs/"

func sqldiff(t *testing.T, args ...string) (code int, out, errOut string) {
	t.Helper()
	var o, e bytes.Buffer
	code = run(args, &o, &e)
	return code, o.String(), e.String()
}

func golden(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(pairs + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func database(t *testing.T, script string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "app db.sqlite")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(script); err != nil {
		t.Fatal(err)
	}
	return path
}

// TestFiles: dwa skrypty dają to samo co biblioteka (wzorce par), w każdej postaci wyniku.
// REQ: CMD-001
func TestFiles(t *testing.T) {
	old, new := pairs+"12-shop/old.sql", pairs+"12-shop/new.sql"
	for _, c := range []struct {
		args   []string
		golden string
	}{
		{[]string{"-engine", "postgresql"}, "12-shop/alter.postgresql.sql"},
		{[]string{"-engine", "mysql", "-destructive"}, "12-shop/alter-all.mysql.sql"},
		{[]string{}, "12-shop/alter.sqlite.sql"},
		{[]string{"-format", "list", "-engine", "pg"}, "12-shop/changes.postgresql.txt"},
		{[]string{"-format", "report", "-engine", "sqlite"}, "12-shop/report.sqlite.xml"},
	} {
		code, out, errOut := sqldiff(t, append(c.args, old, new)...)
		if code != 1 || !matches(out, golden(t, c.golden)) {
			t.Errorf("%v: status %d, stderr %q, output differs from %s:\n%s", c.args, code, errOut, c.golden, out)
		}
	}
	if code, out, _ := sqldiff(t, old, old); code != 0 || strings.TrimSpace(out) != "" {
		t.Errorf("the same file twice: status %d, %q", code, out)
	}
	target := filepath.Join(t.TempDir(), "out.sql")
	if code, out, _ := sqldiff(t, "-o", target, "-engine", "postgresql", old, new); code != 1 || out != "" {
		t.Errorf("-o: status %d, %q", code, out)
	}
	if data, _ := os.ReadFile(target); string(data) != golden(t, "12-shop/alter.postgresql.sql") {
		t.Error("-o wrote something else")
	}
}

// TestDatabase: żywa baza SQLite (jako sqlite:ścieżka i jako sam plik) kontra skrypt; baza nie jest zmieniana,
// a plik, którego nie ma, nie powstaje.
// REQ: CMD-002
func TestDatabase(t *testing.T) {
	path := database(t, golden(t, "12-shop/old.sql"))
	before, _ := os.ReadFile(path)
	want := golden(t, "12-shop/alter.sqlite.sql")
	for _, source := range []string{"sqlite:" + path, path} {
		code, out, errOut := sqldiff(t, source, pairs+"12-shop/new.sql")
		if code != 1 || out != want {
			t.Errorf("%s: status %d, stderr %q:\n%s", source, code, errOut, out)
		}
	}
	if code, out, _ := sqldiff(t, path, pairs+"12-shop/old.sql"); code != 0 || strings.TrimSpace(out) != "" {
		t.Errorf("a database and its own script: status %d, %q", code, out)
	}
	if code, out, _ := sqldiff(t, "-format", "list", path, database(t, golden(t, "12-shop/new.sql"))); code != 1 || !matches(out, golden(t, "12-shop/changes.sqlite.txt")) {
		t.Errorf("two databases: status %d:\n%s", code, out)
	}
	if after, _ := os.ReadFile(path); !bytes.Equal(before, after) {
		t.Error("the database file changed")
	}
	missing := filepath.Join(t.TempDir(), "none.db")
	if code, _, errOut := sqldiff(t, "sqlite:"+missing, pairs+"12-shop/new.sql"); code != 2 || errOut == "" {
		t.Errorf("a missing database: status %d, %q", code, errOut)
	}
	if _, err := os.Stat(missing); err == nil {
		t.Error("a missing database file was created")
	}
}

// TestFailures: złe wywołanie kończy się statusem 2 i komunikatem, a hasło z adresu bazy nie trafia do
// komunikatu.
// REQ: CMD-003
func TestFailures(t *testing.T) {
	old := pairs + "12-shop/old.sql"
	for _, args := range [][]string{
		{}, {old}, {old, old, old},
		{"-format", "pdf", old, old},
		{"-engine", "oracle", old, old},
		{"-dialect", "oracle", old, old},
		{old, "no-such-file.sql"},
		{"-no-such-flag", old, old},
	} {
		if code, out, errOut := sqldiff(t, args...); code != 2 || errOut == "" || out != "" {
			t.Errorf("%v: status %d, stdout %q, stderr %q", args, code, out, errOut)
		}
	}
	for in, want := range map[string]string{
		"postgres://user:secret@host:5432/db":   "postgres://user:***@host:5432/db",
		"mysql:user:secret@tcp(127.0.0.1:1)/db": "mysql:user:***@tcp(127.0.0.1:1)/db",
		"mysql:user@tcp(127.0.0.1:1)/db":        "mysql:user@tcp(127.0.0.1:1)/db",
		"sqlite:/tmp/a.db":                      "sqlite:/tmp/a.db",
		"postgres://user:p@ss:w@host/db":        "postgres://user:***@host/db",
	} {
		if got := redact(in); got != want {
			t.Errorf("redact(%q) = %q, want %q", in, got, want)
		}
	}
}

// matches: wynik równy wzorcowi; lista zmian ma we wzorcach biblioteki dodatkowe wiersze (uzasadnienia), więc
// dla niej każdy wiersz wyniku musi być we wzorcu, w tej samej kolejności.
func matches(out, want string) bool {
	if out == want {
		return true
	}
	if out == "" || !strings.Contains(want, "change.") || strings.Contains(out, "<report") || strings.Contains(out, ";\n") {
		return false
	}
	rest := want
	for _, line := range strings.Split(strings.TrimRight(out, "\n"), "\n") {
		i := strings.Index(rest, line)
		if i < 0 {
			return false
		}
		rest = rest[i+len(line):]
	}
	return true
}
