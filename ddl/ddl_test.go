package ddl

import (
	"errors"
	"strings"
	"testing"

	"github.com/polestorm/gosqldiffgo/diff"
	"github.com/polestorm/gosqldiffgo/internal/testkit"
	"github.com/polestorm/gosqldiffgo/schema"
	"github.com/polestorm/gosqldiffgo/sqlread"
)

// TestPairs: każda para wzorców daje dla każdego silnika skrypt zapisany we wzorcu (zmiany niszczące jako
// komentarz) i drugi, w którym są dozwolone; dwa przebiegi dają to samo.
// REQ: DDL-001 DDL-002 DDL-006
func TestPairs(t *testing.T) {
	for _, p := range testkit.Pairs(t, "../testdata/pairs") {
		for _, e := range schema.Engines {
			res := diff.Compare(p.Old, p.New, diff.Options{Engine: e})
			for _, v := range []struct {
				file string
				opts Options
			}{{"alter", Options{}}, {"alter-all", Options{Destructive: true}}} {
				sc, err := Alter(res, v.opts)
				if err != nil {
					t.Fatal(err)
				}
				got := sc.String()
				testkit.Golden(t, p.Dir+"/"+v.file+"."+string(e)+".sql", got)
				again, _ := Alter(diff.Compare(p.Old, p.New, diff.Options{Engine: e}), v.opts)
				if again.String() != got {
					t.Errorf("%s %s: two runs differ", p.Name, e)
				}
			}
		}
	}
}

// TestCreate: skrypty korpusu zapisane na nowo dla każdego z trzech silników (wzorce w testdata/create).
// Odczytany z powrotem zapis daje ten sam schemat.
// REQ: DDL-003
func TestCreate(t *testing.T) {
	for _, c := range testkit.CorpusFiles {
		s := testkit.Corpus(t, "../sqlread/testdata", c.Name, c.Engine)
		for _, e := range schema.Engines {
			sc := Create(s, e)
			name := strings.ReplaceAll(c.Name, "/", "-") + "." + string(e) + ".sql"
			testkit.Golden(t, "testdata/create/"+name, sc.String())
			back, err := sqlread.Read([]byte(sc.String()), sqlread.Options{Engine: e})
			if err != nil {
				t.Errorf("%s: %v", name, err)
				continue
			}
			for _, n := range back.Warnings() {
				t.Errorf("%s: the reader warns about our own output: %s", name, n.Text)
			}
			want, _ := schema.Resolve(s, e)
			if res := diff.Compare(want, back.Schema, diff.Options{Engine: e}); len(res.Changes) != 0 {
				t.Errorf("%s: read back, the output differs from the schema:\n%s", name, res)
			}
		}
	}
}

func read(t *testing.T, e schema.Engine, src string) *schema.Schema {
	t.Helper()
	res, err := sqlread.Read([]byte(src), sqlread.Options{Engine: e})
	if err != nil {
		t.Fatal(err)
	}
	return res.Schema
}

func alter(t *testing.T, e schema.Engine, old, new string, opts Options) string {
	t.Helper()
	sc, err := Alter(diff.Compare(read(t, e, old), read(t, e, new), diff.Options{}), opts)
	if err != nil {
		t.Fatal(err)
	}
	return sc.String()
}

func expect(t *testing.T, name, got string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if no, found := strings.CutPrefix(p, "!"); found {
			if strings.Contains(got, no) {
				t.Errorf("%s: the script must not have %q:\n%s", name, no, got)
			}
		} else if !strings.Contains(got, p) {
			t.Errorf("%s: the script has no %q:\n%s", name, p, got)
		}
	}
}

// TestOptions: zmiany niszczące są komentarzem, chyba że wywołujący na nie pozwoli; SafeOnly zostawia tylko
// bezpieczne; bez silnika skryptu nie ma.
// REQ: DDL-002
func TestOptions(t *testing.T) {
	old := `create table t (id int primary key, a varchar(10), b int); create table gone (id int);`
	new := `create table t (id int primary key, a varchar(10) not null, c int);`
	for _, e := range schema.Engines {
		def := alter(t, e, old, new, Options{})
		expect(t, string(e)+" default", def, "not executed: destructive changes are not allowed", "-- destructive change.table-drop gone", "!\nDROP TABLE "+Quote(e, "gone"))
		all := alter(t, e, old, new, Options{Destructive: true})
		expect(t, string(e)+" destructive", all, "\nDROP TABLE "+Quote(e, "gone"), "!not executed")
		safe := alter(t, e, old, new, Options{SafeOnly: true, Destructive: true})
		expect(t, string(e)+" safe only", safe, "not executed: data changes are not allowed", "not executed: destructive changes are not allowed", "!\nDROP TABLE "+Quote(e, "gone"))
	}
	res := diff.Compare(&schema.Schema{}, &schema.Schema{Tables: []*schema.Table{{Name: "t", Columns: []*schema.Column{{Name: "a"}}}}}, diff.Options{})
	var e *Error
	if _, err := Alter(res, Options{}); !errors.As(err, &e) || e.Code != ErrNoEngine {
		t.Errorf("no engine: %v", err)
	}
	sc, _ := Alter(diff.Compare(nil, nil, diff.Options{Engine: schema.SQLite}), Options{})
	if !sc.Empty() || sc.String() != "" || sc.Disabled() != 0 {
		t.Errorf("nothing to do: %q", sc.String())
	}
}

// TestServerForms: zapisy właściwe dla PostgreSQL i MySQL: nazwy ograniczeń ze starego schematu, nazwy
// przyjęte, gdy stary ich nie podaje, klucz obcy zdejmowany na czas zmiany typu, jedna zmiana na tabelę w MySQL,
// numerowanie przez bazę, nazwy tak, jak ma je baza.
// REQ: DDL-001
func TestServerForms(t *testing.T) {
	pgOld := `create table "Parent" (id integer primary key, code varchar(5) constraint parent_code_key unique);
		create table child (id integer constraint child_pk primary key, parent_code varchar(5),
			n integer, old_default integer default 1,
			constraint child_parent foreign key (parent_code) references "Parent" (code),
			constraint child_n check (n > 0));
		create index child_n_idx on child (n);`
	pgNew := `create table parent (id integer primary key, code varchar(9) unique);
		create table child (id bigint generated by default as identity, parent_code varchar(9), n text,
			old_default integer, primary key (id, n),
			foreign key (parent_code) references parent (code) on delete cascade);`
	pg := alter(t, schema.PostgreSQL, pgOld, pgNew, Options{Destructive: true})
	expect(t, "postgresql", pg,
		"BEGIN;", "COMMIT;",
		`ALTER TABLE "child" DROP CONSTRAINT "child_parent";`,
		`ALTER TABLE "child" DROP CONSTRAINT "child_n";`,
		`ALTER TABLE "child" DROP CONSTRAINT "child_pk";`,
		`DROP INDEX "child_n_idx";`,
		`ALTER TABLE "Parent" ALTER COLUMN "code" TYPE CHARACTER VARYING(9);`,
		`ALTER TABLE "child" ALTER COLUMN "n" TYPE TEXT USING "n"::TEXT;`,
		`ALTER TABLE "child" ALTER COLUMN "id" ADD GENERATED BY DEFAULT AS IDENTITY;`,
		`ALTER TABLE "child" ALTER COLUMN "old_default" DROP DEFAULT;`,
		`ALTER TABLE "child" ADD PRIMARY KEY ("id", "n");`,
		`ALTER TABLE "child" ADD FOREIGN KEY ("parent_code") REFERENCES "Parent" ("code") ON DELETE CASCADE;`,
		"!assumes the name")
	// stary schemat bez nazw: nazwy domyślne silnika i uwaga
	bare := alter(t, schema.PostgreSQL, `create table t (id int primary key, a int unique, b int references t (id), check (a > 0));`,
		`create table t (id int, a int, b int);`, Options{})
	expect(t, "postgresql default names", bare, `DROP CONSTRAINT "t_pkey"`, `DROP CONSTRAINT "t_a_key"`, `DROP CONSTRAINT "t_b_fkey"`, `DROP CONSTRAINT "t_check"`,
		"note: the old schema does not name the primary key of t; the script assumes the name t_pkey")

	myOld := "create table parent (id int primary key, code varchar(5), unique key code (code));" +
		"create table child (id int not null, parent_code varchar(5), n int, stamp timestamp not null default current_timestamp on update current_timestamp," +
		" primary key (id), key ix_n (n), constraint child_parent foreign key (parent_code) references parent (code), constraint child_n check (n > 0));"
	myNew := "create table parent (id int primary key, code varchar(9), unique key code (code));" +
		"create table child (id bigint not null auto_increment, parent_code varchar(9), n varchar(20), stamp timestamp null default current_timestamp," +
		" extra int not null default 0, primary key (id), key ix_n (n, id), constraint child_parent foreign key (parent_code) references parent (code));"
	my := alter(t, schema.MySQL, myOld, myNew, Options{Destructive: true})
	expect(t, "mysql", my,
		"note: MySQL ends the transaction", "!BEGIN",
		"ALTER TABLE `child` DROP FOREIGN KEY `child_parent`;",
		"ALTER TABLE `parent`\n  MODIFY COLUMN `code` VARCHAR(9);",
		"ALTER TABLE `child`\n  DROP CHECK `child_n`,\n  DROP INDEX `ix_n`,\n  ADD COLUMN `extra` INT NOT NULL DEFAULT 0,\n  MODIFY COLUMN `id` BIGINT NOT NULL AUTO_INCREMENT,",
		"MODIFY COLUMN `n` VARCHAR(20),",
		// atrybut spoza modelu zostaje, bo nowy schemat nic o nim nie mówi
		"MODIFY COLUMN `stamp` TIMESTAMP DEFAULT CURRENT_TIMESTAMP on update current_timestamp,",
		"ADD INDEX `ix_n` (`n`, `id`);",
		"ALTER TABLE `child` ADD CONSTRAINT `child_parent` FOREIGN KEY (`parent_code`) REFERENCES `parent` (`code`);")
	myBare := alter(t, schema.MySQL, "create table t (id int primary key, a int unique, b int, foreign key (b) references t (id), check (a > 0));",
		"create table t (id int, a int, b int);", Options{})
	expect(t, "mysql default names", myBare, "DROP FOREIGN KEY `t_ibfk_1`", "DROP INDEX `a`", "DROP CHECK `t_chk_1`", "DROP PRIMARY KEY")
}

// TestCollation: zmiana porównania kolumny jest zmianą klasy data i ma polecenie w każdym silniku; z
// KeepCollation nowy schemat, który o porównaniu milczy, zostawia je, także gdy kolumna jest przepisywana.
// REQ: DIFF-008
func TestCollation(t *testing.T) {
	forms := []struct {
		engine   schema.Engine
		old, new string
		parts    []string
	}{
		{schema.PostgreSQL, `create table t (a text collate "C", b text collate "C", c text);`, `create table t (a text collate "POSIX", b text, c text collate "C");`,
			[]string{`ALTER TABLE "t" ALTER COLUMN "a" TYPE TEXT COLLATE "POSIX";`, `ALTER COLUMN "b" TYPE TEXT COLLATE "default";`, `ALTER COLUMN "c" TYPE TEXT COLLATE "C";`,
				"data change.column-collation t.a: C -> POSIX", "t.b: C -> the default collation"}},
		{schema.MySQL, "create table t (a varchar(9) collate utf8mb4_bin, b varchar(9) collate utf8mb4_bin, c varchar(9)) collate=utf8mb4_bin;",
			"create table t (a varchar(9) collate utf8mb4_polish_ci, b varchar(9), c varchar(9)) collate=utf8mb4_bin;",
			[]string{"MODIFY COLUMN `a` VARCHAR(9) COLLATE utf8mb4_polish_ci;", "!`b`", "!`c`"}},
		{schema.SQLite, `create table t (a text collate nocase, b text);`, `create table t (a text, b text collate rtrim);`,
			[]string{"gosqldiff_new_t", `"a" TEXT,`, `"b" TEXT COLLATE rtrim`}},
	}
	for _, f := range forms {
		expect(t, string(f.engine), alter(t, f.engine, f.old, f.new, Options{SQLiteVersion: "3.53.0"}), f.parts...)
	}
	read := func(src string) *schema.Schema {
		res, err := sqlread.Read([]byte(src), sqlread.Options{Engine: schema.MySQL})
		if err != nil {
			t.Fatal(err)
		}
		return res.Schema
	}
	old := read("create table t (a varchar(9) collate utf8mb4_bin, b varchar(9) collate utf8mb4_bin);")
	new := read("create table t (a varchar(20), b varchar(9) collate utf8mb4_polish_ci);")
	res := diff.Compare(old, new, diff.Options{KeepCollation: true})
	if len(res.Changes) != 2 || res.Changes[0].Code != diff.ColumnType || res.Changes[1].Code != diff.ColumnCollation {
		t.Fatalf("KeepCollation: want a type change of a and a collation change of b, got:\n%s", res)
	}
	sc, err := Alter(res, Options{})
	if err != nil {
		t.Fatal(err)
	}
	expect(t, "KeepCollation", sc.String(), "MODIFY COLUMN `a` VARCHAR(20) COLLATE utf8mb4_bin", "MODIFY COLUMN `b` VARCHAR(9) COLLATE utf8mb4_polish_ci")
	if left := diff.Compare(res.Patch(nil), new, diff.Options{KeepCollation: true}); len(left.Changes) != 0 {
		t.Errorf("KeepCollation: the patched schema differs:\n%s", left)
	}
}

// TestSQLiteForms: SQLite dostaje ALTER TABLE tam, gdzie wystarcza, a przebudowę tam, gdzie nie.
// REQ: DDL-004 DDL-007
func TestSQLiteForms(t *testing.T) {
	base := `create table t (id integer primary key, a text, b text, c integer);`
	cases := []struct {
		name, new string
		parts     []string
	}{
		{"add a plain column", `create table t (id integer primary key, a text, b text, c integer, d text default 'x');`,
			[]string{`ALTER TABLE "t" ADD COLUMN "d" TEXT DEFAULT 'x';`, "!gosqldiff_new", "!PRAGMA"}},
		{"add a column with the time as default", `create table t (id integer primary key, a text, b text, c integer, d datetime default current_timestamp);`,
			[]string{"gosqldiff_new_t", "PRAGMA foreign_keys=OFF;", "PRAGMA foreign_key_check;", "PRAGMA foreign_keys=ON;"}},
		{"add a required column with a default", `create table t (id integer primary key, a text, b text, c integer, d integer not null default 0);`,
			[]string{`ADD COLUMN "d" INTEGER NOT NULL DEFAULT 0;`, "!gosqldiff_new"}},
		{"drop a free column", `create table t (id integer primary key, a text, b text);`,
			[]string{`ALTER TABLE "t" DROP COLUMN "c";`, "!gosqldiff_new"}},
		{"index only", base + `create index ix on t (a);`, []string{`CREATE INDEX "ix" ON "t" ("a");`, "!gosqldiff_new", "!PRAGMA"}},
		{"not null", `create table t (id integer primary key, a text not null, b text, c integer);`, []string{"gosqldiff_new_t", `INSERT INTO "gosqldiff_new_t" ("id", "a", "b", "c")`}},
		{"unique", `create table t (id integer primary key, a text unique, b text, c integer);`, []string{"gosqldiff_new_t"}},
		{"foreign key", `create table t (id integer primary key, a text, b text, c integer references t (id));`, []string{"gosqldiff_new_t", `FOREIGN KEY ("c") REFERENCES "t" ("id")`}},
		{"type", `create table t (id integer primary key, a text, b text, c text);`, []string{"gosqldiff_new_t"}},
	}
	for _, c := range cases {
		expect(t, c.name, alter(t, schema.SQLite, base, c.new, Options{Destructive: true, SQLiteVersion: "3.35.0"}), c.parts...)
	}
	// wersja silnika rozstrzyga, co da się zmienić w miejscu (DDL-007)
	versions := []struct {
		name, old, new, version string
		parts                   []string
	}{
		{"drop a column, version unknown", base, `create table t (id integer primary key, a text, b text);`, "",
			[]string{"gosqldiff_new_t", "the version of SQLite is not given"}},
		{"drop a column, 3.34", base, `create table t (id integer primary key, a text, b text);`, "3.34.1",
			[]string{"gosqldiff_new_t", "written for SQLite 3.34.1"}},
		{"drop a column, 3.35", base, `create table t (id integer primary key, a text, b text);`, "3.35.0",
			[]string{`ALTER TABLE "t" DROP COLUMN "c";`, "!gosqldiff_new", "!-- note"}},
		{"not null, 3.52", base, `create table t (id integer primary key, a text not null, b text, c integer);`, "3.52.9",
			[]string{"gosqldiff_new_t"}},
		{"not null, 3.53", base, `create table t (id integer primary key, a text not null, b text, c integer);`, "3.53.0",
			[]string{`ALTER TABLE "t" ALTER COLUMN "a" SET NOT NULL;`, "!gosqldiff_new", "!PRAGMA"}},
		{"nullable, 3.53", `create table t (id integer primary key, a text not null);`, `create table t (id integer primary key, a text);`, "3.53.3",
			[]string{`ALTER TABLE "t" ALTER COLUMN "a" DROP NOT NULL;`, "!gosqldiff_new"}},
		{"add a check, 3.53", base, base[:len(base)-2] + `, constraint pos check (c > 0));`, "3.53.0",
			[]string{`ALTER TABLE "t" ADD CONSTRAINT "pos" CHECK (c > 0);`, "!gosqldiff_new"}},
		{"add a check without a name, 4.0", base, base[:len(base)-2] + `, check (c > 0));`, "4.0.0",
			[]string{`ALTER TABLE "t" ADD CHECK (c > 0);`, "!gosqldiff_new"}},
		{"drop a named check, 3.53", base[:len(base)-2] + `, constraint pos check (c > 0));`, base, "3.53.0",
			[]string{`ALTER TABLE "t" DROP CONSTRAINT "pos";`, "!gosqldiff_new"}},
		{"drop a check without a name, 3.53", base[:len(base)-2] + `, check (c > 0));`, base, "3.53.0",
			[]string{"gosqldiff_new_t"}},
		{"type, 3.53", base, `create table t (id integer primary key, a text, b text, c text);`, "3.53.0", []string{"gosqldiff_new_t"}},
	}
	for _, c := range versions {
		expect(t, c.name, alter(t, schema.SQLite, c.old, c.new, Options{Destructive: true, SQLiteVersion: c.version}), c.parts...)
	}
	// kolumna, do której coś się odwołuje, wymaga przebudowy
	for _, old := range []string{
		`create table t (id integer primary key, a text, b text, c integer unique);`,
		`create table t (id integer primary key, a text, b text, c integer check (c > 0));`,
		`create table t (id integer primary key, a text, b text, c integer references t (id));`,
		`create table t (id integer primary key, a text, b text, c integer, d as (c + 1));`,
		`create table t (id integer primary key, a text, b text, c integer); create trigger tr after insert on t begin update t set c = 1; end;`,
	} {
		got := alter(t, schema.SQLite, old, strings.Replace(strings.Replace(strings.Replace(strings.Replace(old, ", c integer unique", "", 1),
			", c integer check (c > 0)", "", 1), ", c integer references t (id)", "", 1), ", c integer", "", 1), Options{Destructive: true})
		expect(t, old, got, "gosqldiff_new_t")
	}
	// nazwa tabeli tymczasowej nie zderza się z istniejącą
	got := alter(t, schema.SQLite, base+`create table gosqldiff_new_t (x int);`,
		`create table t (id integer primary key, a text not null, b text, c integer); create table gosqldiff_new_t (x int);`, Options{})
	expect(t, "temporary name", got, `CREATE TABLE "gosqldiff_new_t_" (`)
}
