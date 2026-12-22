package schema

import (
	"strings"
	"testing"
)

func sample() *Schema {
	return &Schema{Tables: []*Table{
		{
			Name: "Customers",
			Columns: []*Column{
				{Name: "Id", Type: Type{Kind: Integer}, NotNull: true, Auto: true},
				{Name: "Code", Type: Type{Kind: Text}, NotNull: true},
				{Name: "Name", Type: Type{Kind: Text, Length: 80}, NotNull: true, Default: &Default{Kind: DefaultText, Text: "?"}},
			},
			PrimaryKey: &Key{Columns: []string{"Id"}},
			Uniques:    []*Key{{Columns: []string{"Code"}}},
		},
		{
			Name: "Orders",
			Columns: []*Column{
				{Name: "Id", Type: Type{Kind: Integer}, NotNull: true, Auto: true},
				{Name: "Customer", Type: Type{Kind: Integer}, NotNull: true},
				{Name: "Total", Type: Type{Kind: Decimal, Precision: 12, Scale: 2}},
				{Name: "Paid", Type: Type{Kind: Boolean}, NotNull: true, Default: &Default{Kind: DefaultBool, Text: "false"}},
				{Name: "Made", Type: Type{Kind: DateTime}, Default: &Default{Kind: DefaultNow}},
				{Name: "Day", Type: Type{Kind: Date}},
			},
			PrimaryKey:  &Key{Columns: []string{"Id"}},
			ForeignKeys: []*ForeignKey{{Columns: []string{"Customer"}, RefTable: "customers", OnDelete: "cascade"}},
			Checks:      []*Check{{Name: "ck_total", Expr: "Total >= 0"}},
			Indexes:     []*Index{{Name: "ix_day", Columns: []string{"Day"}}},
		},
	}}
}

// TestBuildInCode: model da się zbudować w kodzie i sprawdzić; nazwy porównujemy bez wielkości liter.
// REQ: MOD-001
func TestBuildInCode(t *testing.T) {
	s := sample()
	if errs := Validate(s); len(errs) != 0 {
		t.Fatalf("a correct schema has problems: %v", errs)
	}
	if s.Table("ORDERS") == nil || s.Table("orders").Column("customer") == nil || s.Table("orders").Index("IX_DAY") == nil {
		t.Error("names are not found without regard to case")
	}
	if got := strings.Join(s.RefColumns(s.Tables[1].ForeignKeys[0]), ","); got != "Id" {
		t.Errorf("a foreign key that names only the table points to %q, want the primary key", got)
	}
	if !s.Keyed(s.Tables[0], "id") || !s.Keyed(s.Tables[0], "Code") || s.Keyed(s.Tables[0], "Name") || !s.Keyed(s.Tables[1], "Day") {
		t.Error("Keyed is wrong")
	}
}

// TestValidate: każda niespójność ma stały kod.
// REQ: MOD-001
func TestValidate(t *testing.T) {
	cases := []struct {
		code   string
		change func(*Schema)
	}{
		{ErrNoName, func(s *Schema) { s.Tables[0].Name = " " }},
		{ErrNoName, func(s *Schema) { s.Tables[0].Columns[0].Name = "" }},
		{ErrNoName, func(s *Schema) { s.Tables[1].Indexes[0].Name = "" }},
		{ErrDuplicateTable, func(s *Schema) { s.Tables[1].Name = "CUSTOMERS" }},
		{ErrDuplicateColumn, func(s *Schema) { s.Tables[0].Columns[1].Name = "ID" }},
		{ErrDuplicateIndex, func(s *Schema) {
			s.Tables[1].Indexes = append(s.Tables[1].Indexes, &Index{Name: "IX_DAY", Columns: []string{"Id"}})
		}},
		{ErrNoColumns, func(s *Schema) { s.Tables[0].Columns = nil; s.Tables[0].PrimaryKey = nil; s.Tables[0].Uniques = nil }},
		{ErrNoColumns, func(s *Schema) { s.Tables[0].PrimaryKey.Columns = nil }},
		{ErrUnknownColumn, func(s *Schema) { s.Tables[0].Uniques[0].Columns = []string{"Missing"} }},
		{ErrUnknownColumn, func(s *Schema) { s.Tables[1].ForeignKeys[0].RefColumns = []string{"Missing"} }},
		{ErrUnknownTable, func(s *Schema) { s.Tables[1].ForeignKeys[0].RefTable = "Missing" }},
		{ErrForeignKey, func(s *Schema) { s.Tables[1].ForeignKeys[0].RefColumns = []string{"Id", "Code"} }},
		{ErrAuto, func(s *Schema) { s.Tables[1].Columns[1].Auto = true }},
		{ErrUnknownEngine, func(s *Schema) { s.Engine = "oracle" }},
	}
	for i, c := range cases {
		s := sample()
		c.change(s)
		errs := Validate(s)
		found := false
		for _, e := range errs {
			found = found || e.Code == c.code
			if e.Error() == "" || !strings.HasPrefix(e.Error(), e.Code+": ") {
				t.Errorf("case %d: error text %q", i, e.Error())
			}
		}
		if !found {
			t.Errorf("case %d: no %s in %v", i, c.code, errs)
		}
	}
}

// TestParseNative: różne zapisy jednego typu dają ten sam zapis kanoniczny i opis neutralny.
// REQ: MOD-002
func TestParseNative(t *testing.T) {
	cases := []struct {
		engine Engine
		text   string
		native string
		desc   string
	}{
		{PostgreSQL, "INT", "integer", "integer32"},
		{PostgreSQL, "int4", "integer", "integer32"},
		{PostgreSQL, "serial", "integer", "integer32"},
		{PostgreSQL, "BIGSERIAL", "bigint", "integer64"},
		{PostgreSQL, "VARCHAR ( 50 )", "character varying(50)", "text(50)"},
		{PostgreSQL, "character  varying(50)", "character varying(50)", "text(50)"},
		{PostgreSQL, "varchar", "character varying", "text"},
		{PostgreSQL, "char", "character(1)", "text(1)"},
		{PostgreSQL, "bpchar(3)", "character(3)", "text(3)"},
		{PostgreSQL, "DECIMAL(10, 2)", "numeric(10,2)", "decimal(10,2)"},
		{PostgreSQL, "numeric(10)", "numeric(10,0)", "decimal(10,0)"},
		{PostgreSQL, "numeric", "numeric", "decimal"},
		{PostgreSQL, "timestamp", "timestamp without time zone", "datetime"},
		{PostgreSQL, "timestamp(3) without time zone", "timestamp(3) without time zone", "datetime"},
		{PostgreSQL, "timestamptz", "timestamp with time zone", "datetime"},
		{PostgreSQL, "TIME", "time without time zone", "time"},
		{PostgreSQL, "float8", "double precision", "float64"},
		{PostgreSQL, "float(10)", "real", "float32"},
		{PostgreSQL, "bool", "boolean", "boolean"},
		{PostgreSQL, "bytea", "bytea", "binary"},
		{PostgreSQL, "INTEGER[]", "integer[]", "other integer[]"},
		{PostgreSQL, "jsonb", "jsonb", "other jsonb"},
		{MySQL, "INT(11)", "int", "integer32"},
		{MySQL, "integer unsigned", "int unsigned", "integer32"},
		{MySQL, "int(10) unsigned zerofill", "int unsigned zerofill", "integer32"},
		{MySQL, "TINYINT(1)", "tinyint(1)", "boolean"},
		{MySQL, "boolean", "tinyint(1)", "boolean"},
		{MySQL, "tinyint(4)", "tinyint", "integer8"},
		{MySQL, "NUMERIC", "decimal(10,0)", "decimal(10,0)"},
		{MySQL, "decimal(12,2)", "decimal(12,2)", "decimal(12,2)"},
		{MySQL, "varchar(255)", "varchar(255)", "text(255)"},
		{MySQL, "CHAR", "char(1)", "text(1)"},
		{MySQL, "longtext", "longtext", "text"},
		{MySQL, "datetime(6)", "datetime(6)", "datetime"},
		{MySQL, "DOUBLE PRECISION", "double", "float64"},
		{MySQL, "enum('a b', 'C')", "enum('a b','C')", "other enum('a b','C')"},
		{MySQL, "varbinary(16)", "varbinary(16)", "binary(16)"},
		{MySQL, "blob", "blob", "binary"},
		{SQLite, "INTEGER", "integer", "integer"},
		{SQLite, "UNSIGNED BIG INT", "unsigned big int", "integer64"},
		{SQLite, "NVARCHAR(160)", "nvarchar(160)", "text(160)"},
		{SQLite, "NUMERIC(10,2)", "numeric(10,2)", "decimal(10,2)"},
		{SQLite, "DATETIME", "datetime", "datetime"},
		{SQLite, "", "", "other"},
		{SQLite, "BLOB", "blob", "binary"},
		{SQLite, "DOUBLE PRECISION", "double precision", "float"},
	}
	for _, c := range cases {
		got := ParseNative(c.engine, c.text)
		if got.Native != c.native || got.String() != c.desc {
			t.Errorf("%s %q: native %q, %q; want %q, %q", c.engine, c.text, got.Native, got.String(), c.native, c.desc)
		}
		if again := ParseNative(c.engine, got.Native); again != got {
			t.Errorf("%s %q: the canonical form %q reads as %+v, not %+v", c.engine, c.text, got.Native, again, got)
		}
	}
	// wrogie wejście: bez paniki
	for _, text := range []string{"(", ")", "((((", "x(1,", "'", "a('", "[", "x[", "(99999999999999999999)", "\x00(\xff)"} {
		for _, e := range Engines {
			ParseNative(e, text)
		}
	}
}

// TestNeutralRoundTrip: typ neutralny zapisany dla silnika i odczytany z powrotem jest tym samym typem.
// REQ: MOD-003
func TestNeutralRoundTrip(t *testing.T) {
	types := []Type{
		{Kind: Text}, {Kind: Text, Length: 50}, {Kind: Integer}, {Kind: Integer, Bits: 16}, {Kind: Integer, Bits: 32},
		{Kind: Integer, Bits: 64}, {Kind: Decimal}, {Kind: Decimal, Precision: 12, Scale: 2}, {Kind: Float, Bits: 32},
		{Kind: Float, Bits: 64}, {Kind: Boolean}, {Kind: Date}, {Kind: DateTime}, {Kind: Time}, {Kind: Binary},
	}
	for _, e := range Engines {
		for _, want := range types {
			native := NativeFor(e, want, false)
			got := ParseNative(e, native)
			if got.Kind != want.Kind || got.Length != want.Length {
				t.Errorf("%s: %s is written %q and read back as %s", e, want, native, got)
			}
			if want.Precision > 0 && (got.Precision != want.Precision || got.Scale != want.Scale) {
				t.Errorf("%s: %s is written %q and read back as %s", e, want, native, got)
			}
			if !SameType(e, got, ParseNative(e, native)) {
				t.Errorf("%s: %q is not the same type as itself", e, native)
			}
		}
	}
	if got := NativeFor(MySQL, Type{Kind: Text}, true); got != "varchar(255)" {
		t.Errorf("a keyed text column in MySQL is %q", got)
	}
}

// TestSameType: w SQLite liczy się opis neutralny i powinowactwo, na serwerach zapis kanoniczny.
// REQ: MOD-002
func TestSameType(t *testing.T) {
	cases := []struct {
		engine Engine
		a, b   string
		same   bool
	}{
		{SQLite, "INT", "INTEGER", true},
		{SQLite, "VARCHAR(10)", "NVARCHAR(10)", true},
		{SQLite, "VARCHAR(10)", "VARCHAR(20)", false},
		{SQLite, "TEXT", "INTEGER", false},
		{SQLite, "DATETIME", "TIMESTAMP", true},
		{SQLite, "DATETIME", "DATE", false},
		{PostgreSQL, "int", "integer", true},
		{PostgreSQL, "int", "bigint", false},
		{PostgreSQL, "varchar(5)", "character varying(5)", true},
		{MySQL, "int(11)", "integer", true},
		{MySQL, "int", "int unsigned", false},
		{MySQL, "bool", "tinyint(1)", true},
	}
	for _, c := range cases {
		if got := SameType(c.engine, ParseNative(c.engine, c.a), ParseNative(c.engine, c.b)); got != c.same {
			t.Errorf("%s: %q and %q: same %v, want %v", c.engine, c.a, c.b, got, c.same)
		}
	}
	if !SameType("", Type{Kind: Integer}, Type{Kind: Integer, Bits: 32}) || SameType("", Type{Kind: Integer, Bits: 16}, Type{Kind: Integer, Bits: 32}) ||
		SameType("", Type{Kind: Text}, Type{Kind: Text, Length: 5}) {
		t.Error("neutral comparison is wrong")
	}
}

// TestResolve: schemat z kodu dostaje typy silnika; schemat innego silnika traci to, co było jego składnią,
// i mówi o tym.
// REQ: MOD-004
func TestResolve(t *testing.T) {
	s := sample()
	my, notes := Resolve(s, MySQL)
	if len(notes) != 0 {
		t.Errorf("notes for a neutral schema: %v", notes)
	}
	if got := my.Table("customers").Column("code").Type.Native; got != "varchar(255)" {
		t.Errorf("a unique text column in MySQL: %q", got)
	}
	if got := my.Table("customers").Column("id").Type.Native; got != "bigint" {
		t.Errorf("an integer without a width in MySQL: %q", got)
	}
	if s.Tables[0].Columns[1].Type.Native != "" || my.Engine != MySQL || s.Engine != "" {
		t.Error("Resolve changed its argument or did not set the engine")
	}
	lite, _ := Resolve(s, SQLite)
	if got := lite.Table("orders").Column("id").Type.Native; got != "integer" {
		t.Errorf("an auto column in SQLite: %q", got)
	}
	// schemat MySQL na PostgreSQL
	src := &Schema{Engine: MySQL, Tables: []*Table{{Name: "t", Options: "ENGINE=InnoDB", Columns: []*Column{
		{Name: "a", Type: ParseNative(MySQL, "int(11)")},
		{Name: "b", Type: ParseNative(MySQL, "enum('x')"), Extra: "COMMENT 'c'"},
		{Name: "c", Type: ParseNative(MySQL, "tinyint(1)")},
	}}}}
	pg, notes := Resolve(src, PostgreSQL)
	col := pg.Tables[0].Columns
	if col[0].Type.Native != "integer" || col[1].Type.Native != "text" || col[2].Type.Native != "boolean" || col[1].Extra != "" || pg.Tables[0].Options != "" {
		t.Errorf("mysql to postgresql: %s", pg)
	}
	if len(notes) != 1 || !strings.Contains(notes[0], "no counterpart") {
		t.Errorf("notes: %v", notes)
	}
	// ten sam silnik: typ rodzimy zostaje
	same, _ := Resolve(src, MySQL)
	if same.Tables[0].Columns[1].Type.Native != "enum('x')" || same.Tables[0].Columns[1].Extra != "COMMENT 'c'" {
		t.Errorf("mysql to mysql: %s", same)
	}
}

// TestStringAndClone: tekst schematu jest stały, a kopia jest niezależna od oryginału.
// REQ: MOD-005
func TestStringAndClone(t *testing.T) {
	s := sample()
	want := `table Customers
  column Id integer not null auto
  column Code text not null
  column Name text(80) not null default '?'
  primary key (Id)
  unique (Code)
table Orders
  column Id integer not null auto
  column Customer integer not null
  column Total decimal(12,2)
  column Paid boolean not null default false
  column Made datetime default current_timestamp
  column Day date
  primary key (Id)
  foreign key (Customer) references customers on delete cascade
  check ck_total (Total >= 0)
  index ix_day (Day)
`
	if got := s.String(); got != want {
		t.Errorf("String:\n%s", got)
	}
	c := s.Clone()
	c.Tables[0].Columns[0].Name = "X"
	c.Tables[0].PrimaryKey.Columns[0] = "X"
	c.Tables[1].ForeignKeys[0].Columns[0] = "X"
	c.Tables[1].Indexes[0].Columns[0] = "X"
	c.Tables[1].Checks[0].Expr = "X"
	c.Tables[0].Columns[2].Default.Text = "X"
	if s.String() != want {
		t.Error("a change in the clone changed the original")
	}
}
