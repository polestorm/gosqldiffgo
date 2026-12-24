package sqlread

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/polestorm/gosqldiffgo/schema"
)

var update = flag.Bool("update", false, "rewrite the golden files")

// golden porównuje tekst z plikiem wzorca; -update zapisuje wzorzec od nowa.
func golden(t *testing.T, path, got string) {
	t.Helper()
	if *update {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v (run the test with -update to write it)", err)
	}
	if w := strings.ReplaceAll(string(want), "\r\n", "\n"); w != got {
		t.Errorf("%s differs from the result; run with -update and review the difference\n%s", path, firstDifference(w, got))
	}
}

func firstDifference(want, got string) string {
	w, g := strings.Split(want, "\n"), strings.Split(got, "\n")
	for i := 0; i < len(w) || i < len(g); i++ {
		a, b := "", ""
		if i < len(w) {
			a = w[i]
		}
		if i < len(g) {
			b = g[i]
		}
		if a != b {
			return fmt.Sprintf("line %d\n want: %s\n  got: %s", i+1, a, b)
		}
	}
	return ""
}

func render(res *Result) string {
	var b strings.Builder
	b.WriteString(res.Schema.String())
	b.WriteString("--- notes\n")
	for _, n := range res.Notes {
		level := "info"
		if n.Warning {
			level = "warning"
		}
		where := n.Table
		if n.Column != "" {
			where += "." + n.Column
		}
		fmt.Fprintf(&b, "%s %s line %d [%s] %s\n", level, n.Code, n.Line, where, n.Text)
	}
	return b.String()
}

var corpus = []struct {
	name   string
	engine schema.Engine
}{
	{"chinook/sqlite", schema.SQLite}, {"chinook/mysql", schema.MySQL}, {"chinook/postgresql", schema.PostgreSQL},
	{"sakila/sqlite", schema.SQLite}, {"sakila/mysql", schema.MySQL}, {"sakila/postgresql", schema.PostgreSQL},
}

// TestCorpus: skrypty Chinook i Sakila w trzech dialektach dają schemat i uwagi zapisane we wzorcach; każda
// rzecz, której czytnik nie przeniósł, jest w uwagach albo na liście pominiętych (K1).
// REQ: READ-001 READ-005
func TestCorpus(t *testing.T) {
	for _, c := range corpus {
		src, err := os.ReadFile("testdata/" + c.name + ".sql")
		if err != nil {
			t.Fatal(err)
		}
		res, err := Read(src, Options{Engine: c.engine})
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		golden(t, "testdata/golden/"+strings.ReplaceAll(c.name, "/", "-")+".txt", render(res))
		for _, n := range res.Notes {
			if n.Code == NoteInvalid {
				t.Errorf("%s: the schema read is not consistent: %s.%s %s", c.name, n.Table, n.Column, n.Text)
			}
		}
		// drugi przebieg daje to samo bajt w bajt
		again, _ := Read(src, Options{Engine: c.engine})
		if render(again) != render(res) {
			t.Errorf("%s: two runs differ", c.name)
		}
	}
}

// TestCorpusShape: ten sam schemat w trzech dialektach daje tyle samo tabel, kolumn, kluczy głównych i obcych.
// REQ: READ-001
func TestCorpusShape(t *testing.T) {
	shape := func(name string, engine schema.Engine) string {
		src, _ := os.ReadFile("testdata/" + name + ".sql")
		res, err := Read(src, Options{Engine: engine})
		if err != nil {
			t.Fatal(err)
		}
		cols, keys, fks := 0, 0, 0
		for _, tb := range res.Schema.Tables {
			cols += len(tb.Columns)
			fks += len(tb.ForeignKeys)
			if tb.PrimaryKey != nil {
				keys += len(tb.PrimaryKey.Columns)
			}
		}
		return fmt.Sprintf("%d tables, %d columns, %d key columns, %d foreign keys", len(res.Schema.Tables), cols, keys, fks)
	}
	want := shape("chinook/sqlite", schema.SQLite)
	if want != "11 tables, 64 columns, 12 key columns, 11 foreign keys" {
		t.Errorf("chinook/sqlite: %s", want)
	}
	for _, c := range corpus[1:3] {
		if got := shape(c.name, c.engine); got != want {
			t.Errorf("%s: %s, want %s", c.name, got, want)
		}
	}
	if a, b := shape("sakila/sqlite", schema.SQLite), shape("sakila/mysql", schema.MySQL); a != b {
		t.Errorf("sakila: sqlite gives %s, mysql gives %s", a, b)
	}
}

// TestDetect: silnik rozpoznany po tym, co pisze tylko on.
// REQ: READ-002
func TestDetect(t *testing.T) {
	for _, c := range corpus {
		if c.name == "sakila/sqlite" {
			continue // ten skrypt nie ma niczego, co pisze tylko SQLite
		}
		src, _ := os.ReadFile("testdata/" + c.name + ".sql")
		if got := Detect(src); got != c.engine {
			t.Errorf("%s: detected %q", c.name, got)
		}
	}
	res, err := Read([]byte("create table t (a int);"), Options{})
	if err != nil || res.Schema.Engine != schema.SQLite || len(res.Warnings()) != 1 || res.Warnings()[0].Code != NoteAssumed {
		t.Errorf("a script that tells nothing: engine %q, warnings %v, error %v", res.Schema.Engine, res.Warnings(), err)
	}
	if _, err := Read(nil, Options{Engine: "oracle"}); !hasCode(err, ErrEngine) {
		t.Errorf("unknown engine: %v", err)
	}
}

func hasCode(err error, code string) bool {
	var e *Error
	return errors.As(err, &e) && e.Code == code
}

// TestForms: zapisy, które czytnik ma przyjąć, każdy z oczekiwanym schematem.
// REQ: READ-003
func TestForms(t *testing.T) {
	cases := []struct {
		name   string
		engine schema.Engine
		src    string
		want   string
	}{
		{"inline constraints", schema.SQLite, `
			CREATE TABLE IF NOT EXISTS "Order" (
			  Id INTEGER PRIMARY KEY AUTOINCREMENT,
			  Customer INT NOT NULL REFERENCES Customer(Id) ON DELETE CASCADE ON UPDATE SET NULL,
			  Code VARCHAR(10) UNIQUE COLLATE NOCASE,
			  Total DECIMAL(12,2) DEFAULT 0 CHECK (Total >= 0),
			  Paid BOOLEAN NOT NULL DEFAULT 1,
			  Made DATETIME DEFAULT CURRENT_TIMESTAMP,
			  Note,
			  Twice AS (Total * 2) STORED,
			  CONSTRAINT ck CHECK (Code <> '')
			) STRICT;`,
			`engine sqlite
table Order
  column Id integer [integer] not null auto(autoincrement)
  column Customer integer [int] not null
  column Code text(10) [varchar(10)] collate NOCASE
  column Total decimal(12,2) [decimal(12,2)] default 0
  column Paid boolean [boolean] not null default true
  column Made datetime [datetime] default current_timestamp
  column Note other
  column Twice other generated extra AS (Total * 2) STORED
  primary key (Id)
  unique (Code)
  foreign key (Customer) references Customer (Id) on delete cascade on update set null
  check (Total >= 0)
  check ck (Code <> '')
  options STRICT
`},
		{"mysql table", schema.MySQL, "CREATE TABLE `t` (\n" +
			"  `id` int(11) unsigned NOT NULL AUTO_INCREMENT,\n" +
			"  `name` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL DEFAULT '' COMMENT 'the name',\n" +
			"  `flag` tinyint(1) DEFAULT '0',\n" +
			"  `kind` enum('a','b') NOT NULL DEFAULT 'a',\n" +
			"  `changed` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,\n" +
			"  `other_id` bigint DEFAULT NULL,\n" +
			"  PRIMARY KEY (`id`),\n" +
			"  UNIQUE KEY `uq_name` (`name`),\n" +
			"  KEY `ix_other` (`other_id`),\n" +
			"  KEY `ix_prefix` (`name`(10)),\n" +
			"  FULLTEXT KEY `ft` (`name`),\n" +
			"  CONSTRAINT `fk_other` FOREIGN KEY (`other_id`) REFERENCES `other` (`id`) ON DELETE SET NULL,\n" +
			"  CONSTRAINT `ck` CHECK ((`flag` in (0,1)))\n" +
			") ENGINE=InnoDB AUTO_INCREMENT=17 DEFAULT CHARSET=utf8mb4;\n" +
			"CREATE TABLE other (id BIGINT PRIMARY KEY);",
			"engine mysql\n" +
				"table t\n" +
				"  column id integer32 [int unsigned] not null auto\n" +
				"  column name text(50) [varchar(50)] not null default '' collate utf8mb4_bin extra CHARACTER SET utf8mb4 COMMENT 'the name'\n" +
				"  column flag boolean [tinyint(1)] default false\n" +
				"  column kind other enum('a','b') not null default 'a'\n" +
				"  column changed datetime [timestamp] not null default current_timestamp extra ON UPDATE CURRENT_TIMESTAMP\n" +
				"  column other_id integer64 [bigint]\n" +
				"  primary key (id)\n" +
				"  unique uq_name (name)\n" +
				"  foreign key fk_other (other_id) references other (id) on delete set null\n" +
				"  check ck ((`flag` in (0,1)))\n" +
				"  index ix_other (other_id)\n" +
				"  index ix_prefix (`name`(10))\n" +
				"  index ft (name) using fulltext\n" +
				"  options ENGINE=InnoDB DEFAULT CHARSET=utf8mb4\n" +
				"table other\n" +
				"  column id integer64 [bigint] not null\n" +
				"  primary key (id)\n"},
		{"postgresql dump", schema.PostgreSQL, `
			CREATE TABLE public.Item (
			    id integer NOT NULL,
			    "Name" character varying(40) DEFAULT 'none'::character varying NOT NULL,
			    price numeric(10,2) DEFAULT 0.00,
			    made timestamp(3) without time zone DEFAULT now(),
			    tags text[],
			    kind public.item_kind,
			    n bigint GENERATED ALWAYS AS IDENTITY
			);
			CREATE SEQUENCE public.item_id_seq START WITH 1;
			ALTER TABLE ONLY public.item ALTER COLUMN id SET DEFAULT nextval('public.item_id_seq'::regclass);
			ALTER TABLE ONLY public.item ADD CONSTRAINT item_pkey PRIMARY KEY (id);
			ALTER TABLE ONLY public.item ADD CONSTRAINT item_name_key UNIQUE ("Name");
			ALTER TABLE ONLY public.item ADD CONSTRAINT item_self FOREIGN KEY (n) REFERENCES public.item(id) ON UPDATE CASCADE DEFERRABLE INITIALLY DEFERRED;
			CREATE UNIQUE INDEX item_lower ON public.item USING btree (lower(("Name")::text)) WHERE (price > 0);
			CREATE INDEX item_gin ON public.item USING gin (tags);
			COPY public.item (id, "Name") FROM stdin;
1	create table trap (a int);
\.
			CREATE VIEW v AS SELECT 1;`,
			`engine postgresql
table item
  column id integer32 [integer] not null auto(serial)
  column Name text(40) [character varying(40)] not null default 'none'
  column price decimal(10,2) [numeric(10,2)] default 0.00
  column made datetime [timestamp(3) without time zone] default current_timestamp
  column tags other text[]
  column kind other item_kind
  column n integer64 [bigint] auto(always)
  primary key item_pkey (id)
  unique item_name_key (Name)
  foreign key item_self (n) references item (id) on update cascade
  index item_lower (lower(("Name")::text)) unique WHERE (price > 0)
  index item_gin (tags) using gin
skipped sequence item_id_seq
skipped view v
`},
		{"alter and drop", schema.MySQL, `
			CREATE TABLE gone (a int);
			CREATE TABLE t (id int NOT NULL, a varchar(5));
			ALTER TABLE t ADD PRIMARY KEY (id), ADD KEY ix_a (a), ADD COLUMN b date NOT NULL, MODIFY id bigint NOT NULL AUTO_INCREMENT;
			ALTER TABLE t ADD CONSTRAINT u UNIQUE (a, b);
			DROP TABLE IF EXISTS gone, missing;`,
			`engine mysql
table t
  column id integer64 [bigint] not null auto
  column a text(5) [varchar(5)]
  column b date [date] not null
  primary key (id)
  unique u (a, b)
  index ix_a (a)
`},
		{"routines do not leak statements", schema.SQLite, `
			CREATE TABLE t (a INTEGER PRIMARY KEY, b TEXT);
			CREATE TRIGGER trg AFTER UPDATE ON t BEGIN
			  UPDATE t SET b = CASE WHEN a > 1 THEN 'x' ELSE 'y' END;
			  DROP TABLE t;
			END;
			CREATE INDEX ix ON t (b);`,
			`engine sqlite
table t
  column a integer [integer] not null auto
  column b text [text]
  primary key (a)
  index ix (b)
  attached trigger trg
skipped trigger trg
`},
		{"mysql delimiter", schema.MySQL, "CREATE TABLE t (a int);\nDELIMITER //\nCREATE PROCEDURE p() BEGIN DROP TABLE t; CREATE TABLE u (a int); END//\nDELIMITER ;\nCREATE TABLE v (a int);",
			"engine mysql\ntable t\n  column a integer32 [int]\ntable v\n  column a integer32 [int]\nskipped procedure p\n"},
	}
	for _, c := range cases {
		res, err := Read([]byte(c.src), Options{Engine: c.engine})
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		if got := res.Schema.String(); got != c.want {
			t.Errorf("%s:\n%s\n%s", c.name, got, firstDifference(c.want, got))
		}
	}
}

// TestNotes: to, czego czytnik nie stosuje, daje ostrzeżenie, a nie cichą różnicę.
// REQ: READ-005
func TestNotes(t *testing.T) {
	cases := []struct{ src, code string }{
		{"create table t (a int); create table t (b int);", NoteDuplicate},
		{"create table t (a int); alter table t drop column a;", NoteUnsupported},
		{"create table t (a int); alter table t rename to u;", NoteUnsupported},
		{"create table t as select 1;", NoteSkipped},
		{"create table t (a int, foreign key (a) references nowhere (id));", NoteInvalid},
		{"create table t (a int frobnicate);", NoteSkipped},
		{"create index ix on missing (a);", NoteSkipped},
	}
	for _, c := range cases {
		res, err := Read([]byte(c.src), Options{Engine: schema.PostgreSQL})
		if err != nil {
			t.Errorf("%s: %v", c.src, err)
			continue
		}
		found := false
		for _, n := range res.Warnings() {
			found = found || n.Code == c.code
		}
		if !found {
			t.Errorf("%s: no warning %s in %v", c.src, c.code, res.Notes)
		}
	}
	res, _ := Read([]byte("insert into t values (1); update t set a = 1; create table t (a int);"), Options{Engine: schema.SQLite})
	if res.Data != 2 || len(res.Warnings()) != 0 {
		t.Errorf("data statements: %d, warnings %v", res.Data, res.Warnings())
	}
}

// TestErrors: wejście, którego nie da się przeczytać bez zgadywania, daje błąd ze stałym kodem.
// REQ: READ-004
func TestErrors(t *testing.T) {
	cases := []struct {
		src  string
		opts Options
		code string
	}{
		{"create table t (a int", Options{}, ErrSyntax},
		{"create table (a int);", Options{}, ErrSyntax},
		{"create table t (a int,, b int);", Options{}, ErrSyntax},
		{"create table t (, a int);", Options{}, ErrSyntax},
		{"create table t ((a) int);", Options{}, ErrSyntax},
		{"create table t (a int);", Options{MaxBytes: 5}, ErrTooLarge},
		{"create table t (a int); create table u (a int);", Options{MaxTables: 1}, ErrLimit},
		{"create table t (a int, b int, c int);", Options{MaxColumns: 2}, ErrLimit},
	}
	for _, c := range cases {
		c.opts.Engine = schema.SQLite
		if c.code == ErrTooLarge {
			c.opts.Engine = ""
		}
		res, err := Read([]byte(c.src), c.opts)
		if !hasCode(err, c.code) || res != nil {
			t.Errorf("%s: error %v, want %s", c.src, err, c.code)
		}
	}
}

// TestParseDefault: wartości domyślne tak, jak podają je silniki.
// REQ: READ-003
func TestParseDefault(t *testing.T) {
	cases := []struct {
		engine schema.Engine
		kind   schema.Kind
		text   string
		want   string
		auto   bool
	}{
		{schema.PostgreSQL, schema.Text, "'a''b'::character varying", "'a''b'", false},
		{schema.PostgreSQL, schema.Integer, "nextval('s_id_seq'::regclass)", "", true},
		{schema.PostgreSQL, schema.Decimal, "(-1.5)", "-1.5", false},
		{schema.PostgreSQL, schema.DateTime, "LOCALTIMESTAMP(0)", "current_timestamp", false},
		{schema.PostgreSQL, schema.Boolean, "true", "true", false},
		{schema.PostgreSQL, schema.Text, "NULL::character varying", "", false},
		{schema.MySQL, schema.Boolean, "1", "true", false},
		{schema.MySQL, schema.DateTime, "CURRENT_TIMESTAMP", "current_timestamp", false},
		{schema.SQLite, schema.Date, "CURRENT_DATE", "current_date", false},
		{schema.SQLite, schema.Integer, "(1 + 2)", "expression (1 + 2)", false},
		{schema.SQLite, schema.Text, "", "", false},
	}
	for _, c := range cases {
		d, auto := ParseDefault(c.engine, c.kind, c.text)
		got := ""
		if d != nil {
			got = d.Describe()
		}
		if got != c.want || auto != c.auto {
			t.Errorf("%s %q: %q auto %v, want %q auto %v", c.engine, c.text, got, auto, c.want, c.auto)
		}
	}
}

// FuzzRead: dowolne wejście kończy się wynikiem albo błędem z kodem, bez paniki, a wynik jest powtarzalny.
// REQ: SAFE-003
func FuzzRead(f *testing.F) {
	for _, c := range corpus {
		src, _ := os.ReadFile("testdata/" + c.name + ".sql")
		if len(src) > 6000 {
			src = src[:6000]
		}
		f.Add(src, uint8(0))
	}
	f.Add([]byte("create table t (a int primary key, b text default 'x' references u(a) on delete cascade, check (a>0));"), uint8(1))
	f.Add([]byte("create table t ([a] int, `b` int, \"c\" int); create unique index x on t (a) where a > 0; alter table t add d int;"), uint8(2))
	f.Add([]byte("DELIMITER //\ncreate trigger t begin end//"), uint8(2))
	f.Add([]byte("create table \"t\"\"x\" (\"a\"\"b\" int, `c``d` int, check (\"a\"\"b\" > 0)); create index \"i\"\"\" on \"t\"\"x\" (\"a\"\"b\");"), uint8(1))
	f.Add([]byte("copy t from stdin;\n1\n\\.\n$a$ x $a$ [[[[ ((((("), uint8(3))
	f.Fuzz(func(t *testing.T, src []byte, which uint8) {
		engine := append([]schema.Engine{""}, schema.Engines...)[int(which)%4]
		res, err := Read(src, Options{Engine: engine, MaxBytes: 1 << 20})
		if err != nil {
			var e *Error
			if !errors.As(err, &e) || e.Code == "" {
				t.Fatalf("an error without a code: %v", err)
			}
			return
		}
		again, err := Read(src, Options{Engine: engine, MaxBytes: 1 << 20})
		if err != nil || render(again) != render(res) {
			t.Fatal("two runs differ")
		}
	})
}

// TestQuotedNames: podwojony znak cudzysłowu wewnątrz nazwy to jeden znak nazwy, w każdym miejscu, w którym
// stoi nazwa (zgłoszenie goslogicgo z 2026-12-24: "a""b" było czytane jako kolumna a typu b).
// REQ: READ-003
func TestQuotedNames(t *testing.T) {
	for _, c := range []struct {
		engine schema.Engine
		src    string
		table  string
		column string
	}{
		{schema.PostgreSQL, `CREATE TABLE "t""x" (id integer PRIMARY KEY, "a""b" integer, c integer, CHECK ("a""b" > 0));
CREATE TABLE u (id integer PRIMARY KEY, r integer REFERENCES "t""x" (id), UNIQUE (r));
CREATE INDEX "i""x" ON "t""x" ("a""b");`, `t"x`, `a"b`},
		{schema.SQLite, `CREATE TABLE "t""x" (id integer PRIMARY KEY, "a""b" integer, c integer, CHECK ("a""b" > 0));
CREATE TABLE u (id integer PRIMARY KEY, r integer REFERENCES "t""x" (id), UNIQUE (r));
CREATE INDEX "i""x" ON "t""x" ("a""b");`, `t"x`, `a"b`},
		{schema.SQLite, "CREATE TABLE `t``x` (id integer PRIMARY KEY, `a``b` integer, c integer, CHECK (`a``b` > 0));\n" +
			"CREATE TABLE u (id integer PRIMARY KEY, r integer REFERENCES `t``x` (id), UNIQUE (r));\n" +
			"CREATE INDEX `i``x` ON `t``x` (`a``b`);", "t`x", "a`b"},
		{schema.MySQL, "CREATE TABLE `t``x` (id int PRIMARY KEY, `a``b` int, c int, CHECK (`a``b` > 0));\n" +
			"CREATE TABLE u (id int PRIMARY KEY, r int, UNIQUE (r), FOREIGN KEY (r) REFERENCES `t``x` (id));\n" +
			"CREATE INDEX `i``x` ON `t``x` (`a``b`);", "t`x", "a`b"},
	} {
		res, err := Read([]byte(c.src), Options{Engine: c.engine})
		if err != nil {
			t.Fatalf("%s: %v", c.engine, err)
		}
		for _, n := range res.Warnings() {
			t.Errorf("%s: %s", c.engine, n.Text)
		}
		tab := res.Schema.Table(c.table)
		if tab == nil {
			t.Fatalf("%s: no table %s in\n%s", c.engine, c.table, res.Schema)
		}
		if len(tab.Columns) != 3 || tab.Columns[1].Name != c.column || tab.Columns[1].Type.Kind != schema.Integer {
			t.Errorf("%s: columns read as\n%s", c.engine, res.Schema)
		}
		if len(tab.Indexes) != 1 || tab.Indexes[0].Name != c.table[:0]+"i"+c.table[1:] || len(tab.Indexes[0].Columns) != 1 || tab.Indexes[0].Columns[0] != c.column {
			t.Errorf("%s: index read as\n%s", c.engine, res.Schema)
		}
		u := res.Schema.Table("u")
		if u == nil || len(u.ForeignKeys) != 1 || u.ForeignKeys[0].RefTable != c.table {
			t.Errorf("%s: foreign key read as\n%s", c.engine, res.Schema)
		}
	}
}
