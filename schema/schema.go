// Package schema is the model of a database schema that the other packages of gosqldiffgo read, compare and
// write: tables, columns, keys, constraints and indexes, for SQLite, MySQL and PostgreSQL.
//
// A schema is plain data. It can be read from a script (package sqlread), from a live database (package livedb)
// or built in code:
//
//	s := &schema.Schema{Tables: []*schema.Table{{
//		Name: "Products",
//		Columns: []*schema.Column{
//			{Name: "Id", Type: schema.Type{Kind: schema.Integer}, NotNull: true, Auto: true},
//			{Name: "Name", Type: schema.Type{Kind: schema.Text}, NotNull: true},
//		},
//		PrimaryKey: &schema.Key{Columns: []string{"Id"}},
//	}}}
//
// Names are compared without regard to the case of ASCII letters, on every engine.
package schema

import (
	"fmt"
	"strings"
)

// Engine names a database engine.
type Engine string

// The engines the library knows.
const (
	SQLite     Engine = "sqlite"
	MySQL      Engine = "mysql"
	PostgreSQL Engine = "postgresql"
)

// Engines lists the engines in a fixed order.
var Engines = []Engine{SQLite, MySQL, PostgreSQL}

// ParseEngine returns the engine with the given name ("sqlite", "mysql", "postgresql"; also "postgres", "pg",
// "sqlite3" and "mariadb" is not one of them) and whether the name is known.
func ParseEngine(name string) (Engine, bool) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "sqlite", "sqlite3":
		return SQLite, true
	case "mysql":
		return MySQL, true
	case "postgresql", "postgres", "pg", "pgx":
		return PostgreSQL, true
	}
	return "", false
}

// Kind is the engine-neutral kind of a column type.
type Kind int

// The neutral kinds. Other is every type the library has no neutral name for (enum, json, uuid, arrays, …);
// such a column keeps its native spelling.
const (
	Other Kind = iota
	Text
	Integer
	Decimal
	Float
	Boolean
	Date
	DateTime
	Time
	Binary
)

var kindNames = [...]string{"other", "text", "integer", "decimal", "float", "boolean", "date", "datetime", "time", "binary"}

// String returns the neutral name of the kind.
func (k Kind) String() string {
	if k < 0 || int(k) >= len(kindNames) {
		return "other"
	}
	return kindNames[k]
}

// Type is the type of a column: the neutral description and, when the schema comes from an engine, the native
// spelling in canonical form (see ParseNative).
type Type struct {
	Kind      Kind
	Length    int    // Text and Binary: the longest value; 0 means no limit
	Precision int    // Decimal: digits in all; 0 means not given
	Scale     int    // Decimal: digits after the point
	Bits      int    // Integer and Float: the width in bits; 0 means not given
	Native    string // the engine's own spelling in canonical form; empty in a schema built in code
}

// String writes the neutral description of the type, e.g. "text(50)", "decimal(10,2)", "integer".
func (t Type) String() string {
	switch {
	case t.Kind == Other && t.Native != "":
		return "other " + t.Native
	case (t.Kind == Text || t.Kind == Binary) && t.Length > 0:
		return fmt.Sprintf("%s(%d)", t.Kind, t.Length)
	case t.Kind == Decimal && t.Precision > 0:
		return fmt.Sprintf("decimal(%d,%d)", t.Precision, t.Scale)
	case (t.Kind == Integer || t.Kind == Float) && t.Bits > 0:
		return fmt.Sprintf("%s%d", t.Kind, t.Bits)
	}
	return t.Kind.String()
}

// The kinds of a default value.
const (
	DefaultNumber     = "number"            // Text holds the number as written, e.g. "0", "-1.5"
	DefaultText       = "text"              // Text holds the value without quotes
	DefaultBool       = "bool"              // Text is "true" or "false"
	DefaultNow        = "current_timestamp" // the moment of the insert
	DefaultToday      = "current_date"
	DefaultTime       = "current_time"
	DefaultExpression = "expression" // Text holds the expression as written for the engine of the schema
)

// Default is the default value of a column. A column without a default, or with the default NULL, has none.
type Default struct {
	Kind string // one of the Default… constants
	Text string
}

// Column is a column of a table.
type Column struct {
	Name    string
	Type    Type
	NotNull bool // written NOT NULL, or part of the primary key
	Default *Default
	// Auto says that the database gives the value: AUTO_INCREMENT in MySQL, an identity column or serial in
	// PostgreSQL, INTEGER PRIMARY KEY in SQLite.
	Auto bool
	// AutoNative keeps how the script spelled it where engines have several ways ("autoincrement" in SQLite,
	// "always" or "serial" in PostgreSQL). It is written back, not compared.
	AutoNative string
	// Generated marks a computed column; its expression is in Extra. Its values are never copied.
	Generated bool
	// Collation is the name of the collation written with COLLATE; empty means the default of the column
	// (of its type, table or database). It is compared without regard to case. Collations are named
	// differently in every engine, so Resolve drops it when the schema is carried over to another engine.
	Collation string
	// Extra holds attributes outside the model in the syntax of the schema's engine (CHARACTER SET, COMMENT,
	// ON UPDATE, GENERATED ALWAYS AS …). It is written back when the column is created or rewritten for the
	// same engine and is not compared.
	Extra string
}

// Key is a primary key or a unique constraint.
type Key struct {
	Name    string // the name of the constraint; empty when the source gave none
	Columns []string
}

// ForeignKey is a foreign key constraint.
type ForeignKey struct {
	Name       string
	Columns    []string
	RefTable   string
	RefColumns []string // empty when the source names only the table: its primary key is meant
	OnDelete   string   // "", "cascade", "restrict", "set null", "set default"; "" is the engine's default (no action)
	OnUpdate   string
}

// Check is a check constraint. The expression is kept as written for the engine of the schema.
type Check struct {
	Name string
	Expr string
}

// Index is an index made with CREATE INDEX (or KEY inside a MySQL table).
type Index struct {
	Name    string
	Columns []string
	Unique  bool
	// Expr is the key list in parentheses as written, set instead of Columns when the list is not a plain list
	// of column names (an expression, a prefix length, a descending column, an operator class).
	Expr string
	// Using is the access method or the kind of index when it is not the engine's default: "hash", "gist",
	// "fulltext", "spatial".
	Using string
	// Extra is what follows the key list (a WHERE condition), in the engine's syntax.
	Extra string
}

// Attached is an object that lives with a table and that the library does not compare but must not lose when it
// rebuilds the table: a SQLite trigger. SQL is the complete statement that creates it.
type Attached struct {
	Kind string // "trigger"
	Name string
	SQL  string
}

// Table is a table.
type Table struct {
	Name        string
	Columns     []*Column
	PrimaryKey  *Key
	Uniques     []*Key
	ForeignKeys []*ForeignKey
	Checks      []*Check
	Indexes     []*Index
	// Options holds what follows the closing parenthesis of CREATE TABLE in the engine's syntax (WITHOUT ROWID,
	// STRICT, ENGINE=…). Written back for the same engine, not compared.
	Options  string
	Attached []*Attached
}

// Skipped names an object of the source that the model does not hold (a view, a trigger, a function, …).
type Skipped struct {
	Kind string // "view", "trigger", "function", "procedure", "sequence", "type", …
	Name string
}

// Schema is a set of tables.
type Schema struct {
	// Engine is the engine the schema was written for or read from; empty for a schema built in code from
	// neutral types.
	Engine  Engine
	Tables  []*Table
	Skipped []Skipped
}

// Fold returns the form of a name used for comparison: ASCII letters in lower case.
func Fold(name string) string {
	for i := 0; i < len(name); i++ {
		if c := name[i]; c >= 'A' && c <= 'Z' {
			b := []byte(name)
			for j := i; j < len(b); j++ {
				if b[j] >= 'A' && b[j] <= 'Z' {
					b[j] += 'a' - 'A'
				}
			}
			return string(b)
		}
	}
	return name
}

// SameName reports whether two names are the same for the library.
func SameName(a, b string) bool { return Fold(a) == Fold(b) }

// SameColumns reports whether two column lists name the same columns in the same order.
func SameColumns(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !SameName(a[i], b[i]) {
			return false
		}
	}
	return true
}

// Table returns the table with the given name, or nil.
func (s *Schema) Table(name string) *Table {
	if s == nil {
		return nil
	}
	f := Fold(name)
	for _, t := range s.Tables {
		if Fold(t.Name) == f {
			return t
		}
	}
	return nil
}

// Column returns the column with the given name, or nil.
func (t *Table) Column(name string) *Column {
	f := Fold(name)
	for _, c := range t.Columns {
		if Fold(c.Name) == f {
			return c
		}
	}
	return nil
}

// Index returns the index with the given name, or nil.
func (t *Table) Index(name string) *Index {
	f := Fold(name)
	for _, x := range t.Indexes {
		if Fold(x.Name) == f {
			return x
		}
	}
	return nil
}

// InPrimaryKey reports whether the column is part of the primary key.
func (t *Table) InPrimaryKey(column string) bool {
	return t.PrimaryKey != nil && contains(t.PrimaryKey.Columns, column)
}

func contains(list []string, name string) bool {
	f := Fold(name)
	for _, n := range list {
		if Fold(n) == f {
			return true
		}
	}
	return false
}

// Keyed reports whether the column is part of the primary key, a unique constraint, an index or a foreign key
// of its table, or is pointed to by a foreign key of any table of the schema. MySQL needs a length for a text
// column that is keyed.
func (s *Schema) Keyed(t *Table, column string) bool {
	if t.InPrimaryKey(column) {
		return true
	}
	for _, u := range t.Uniques {
		if contains(u.Columns, column) {
			return true
		}
	}
	for _, x := range t.Indexes {
		if contains(x.Columns, column) {
			return true
		}
	}
	for _, f := range t.ForeignKeys {
		if contains(f.Columns, column) {
			return true
		}
	}
	for _, other := range s.Tables {
		for _, f := range other.ForeignKeys {
			if SameName(f.RefTable, t.Name) && contains(s.RefColumns(f), column) {
				return true
			}
		}
	}
	return false
}

// RefColumns returns the columns a foreign key points to: the ones it names or, when it names none, the
// primary key of the table it points to. It returns nil when that table is not in the schema or has no key.
func (s *Schema) RefColumns(f *ForeignKey) []string {
	if len(f.RefColumns) > 0 {
		return f.RefColumns
	}
	if t := s.Table(f.RefTable); t != nil && t.PrimaryKey != nil {
		return t.PrimaryKey.Columns
	}
	return nil
}

// Clone returns a deep copy of the schema.
func (s *Schema) Clone() *Schema {
	if s == nil {
		return nil
	}
	out := &Schema{Engine: s.Engine, Skipped: append([]Skipped(nil), s.Skipped...)}
	for _, t := range s.Tables {
		out.Tables = append(out.Tables, t.Clone())
	}
	return out
}

// Clone returns a deep copy of the table.
func (t *Table) Clone() *Table {
	out := &Table{Name: t.Name, Options: t.Options}
	for _, c := range t.Columns {
		out.Columns = append(out.Columns, c.Clone())
	}
	out.PrimaryKey = t.PrimaryKey.Clone()
	for _, u := range t.Uniques {
		out.Uniques = append(out.Uniques, u.Clone())
	}
	for _, f := range t.ForeignKeys {
		c := *f
		c.Columns = append([]string(nil), f.Columns...)
		c.RefColumns = append([]string(nil), f.RefColumns...)
		out.ForeignKeys = append(out.ForeignKeys, &c)
	}
	for _, k := range t.Checks {
		c := *k
		out.Checks = append(out.Checks, &c)
	}
	for _, x := range t.Indexes {
		c := *x
		c.Columns = append([]string(nil), x.Columns...)
		out.Indexes = append(out.Indexes, &c)
	}
	for _, a := range t.Attached {
		c := *a
		out.Attached = append(out.Attached, &c)
	}
	return out
}

// Clone returns a copy of the column.
func (c *Column) Clone() *Column {
	out := *c
	if c.Default != nil {
		d := *c.Default
		out.Default = &d
	}
	return &out
}

// Clone returns a copy of the key; a nil key gives nil.
func (k *Key) Clone() *Key {
	if k == nil {
		return nil
	}
	return &Key{Name: k.Name, Columns: append([]string(nil), k.Columns...)}
}
