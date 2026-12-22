package schema

import (
	"fmt"
	"strings"
)

// Error codes of package schema.
const (
	ErrNoName          = "schema.no-name"          // a table, column or index without a name
	ErrDuplicateTable  = "schema.duplicate-table"  // two tables with the same name
	ErrDuplicateColumn = "schema.duplicate-column" // two columns of a table with the same name
	ErrDuplicateIndex  = "schema.duplicate-index"  // two indexes of a table with the same name
	ErrNoColumns       = "schema.no-columns"       // a table without columns, or a key or index without columns
	ErrUnknownColumn   = "schema.unknown-column"   // a key, constraint or index names a column the table does not have
	ErrUnknownTable    = "schema.unknown-table"    // a foreign key points to a table that is not in the schema
	ErrForeignKey      = "schema.foreign-key"      // a foreign key with a different number of columns on its two sides
	ErrAuto            = "schema.auto"             // more than one column of a table is numbered by the database
	ErrUnknownEngine   = "schema.unknown-engine"   // an engine outside Engines
)

// Error is a problem found in a schema. Code is stable; Message is English text for a developer.
type Error struct {
	Code    string
	Table   string
	Object  string // the column, constraint or index, when the problem is about one
	Message string
}

// Error returns the code and the message.
func (e *Error) Error() string {
	where := e.Table
	if e.Object != "" {
		where += "." + e.Object
	}
	if where != "" {
		where = " (" + where + ")"
	}
	return e.Code + ": " + e.Message + where
}

// Validate checks that the schema is consistent: names are present and not repeated, keys, constraints and
// indexes name columns that exist, foreign keys point to tables of the schema. It returns every problem found,
// in the order of the schema; a schema read by sqlread or livedb may still have problems when the source had them
// (a foreign key to a table the script does not create).
func Validate(s *Schema) []*Error {
	var out []*Error
	add := func(code, table, object, format string, args ...any) {
		out = append(out, &Error{code, table, object, fmt.Sprintf(format, args...)})
	}
	if s.Engine != "" {
		if _, ok := ParseEngine(string(s.Engine)); !ok {
			add(ErrUnknownEngine, "", "", "unknown engine %q", string(s.Engine))
		}
	}
	seen := map[string]bool{}
	for _, t := range s.Tables {
		if strings.TrimSpace(t.Name) == "" {
			add(ErrNoName, "", "", "a table has no name")
			continue
		}
		if seen[Fold(t.Name)] {
			add(ErrDuplicateTable, t.Name, "", "the table is defined twice")
		}
		seen[Fold(t.Name)] = true
		if len(t.Columns) == 0 {
			add(ErrNoColumns, t.Name, "", "the table has no columns")
		}
		cols := map[string]bool{}
		autos := 0
		for _, c := range t.Columns {
			if strings.TrimSpace(c.Name) == "" {
				add(ErrNoName, t.Name, "", "a column has no name")
				continue
			}
			if cols[Fold(c.Name)] {
				add(ErrDuplicateColumn, t.Name, c.Name, "the column is defined twice")
			}
			cols[Fold(c.Name)] = true
			if c.Auto {
				autos++
			}
		}
		if autos > 1 {
			add(ErrAuto, t.Name, "", "%d columns are numbered by the database; an engine allows one", autos)
		}
		list := func(what, name string, columns []string) {
			if len(columns) == 0 {
				add(ErrNoColumns, t.Name, name, "%s has no columns", what)
			}
			for _, c := range columns {
				if !cols[Fold(c)] {
					add(ErrUnknownColumn, t.Name, c, "%s names a column the table does not have", what)
				}
			}
		}
		if t.PrimaryKey != nil {
			list("the primary key", t.PrimaryKey.Name, t.PrimaryKey.Columns)
		}
		for _, u := range t.Uniques {
			list("a unique constraint", u.Name, u.Columns)
		}
		idx := map[string]bool{}
		for _, x := range t.Indexes {
			if strings.TrimSpace(x.Name) == "" {
				add(ErrNoName, t.Name, "", "an index has no name")
			} else if idx[Fold(x.Name)] {
				add(ErrDuplicateIndex, t.Name, x.Name, "the index is defined twice")
			}
			idx[Fold(x.Name)] = true
			if x.Expr == "" || len(x.Columns) > 0 {
				list("the index "+x.Name, x.Name, x.Columns)
			}
		}
		for _, f := range t.ForeignKeys {
			list("a foreign key", f.Name, f.Columns)
			target := s.Table(f.RefTable)
			if target == nil {
				add(ErrUnknownTable, t.Name, f.Name, "a foreign key points to the table %s, which is not in the schema", f.RefTable)
				continue
			}
			ref := s.RefColumns(f)
			if len(ref) != len(f.Columns) {
				add(ErrForeignKey, t.Name, f.Name, "a foreign key has %d columns and points to %d", len(f.Columns), len(ref))
			}
			for _, c := range ref {
				if target.Column(c) == nil {
					add(ErrUnknownColumn, target.Name, c, "a foreign key of %s points to a column the table does not have", t.Name)
				}
			}
		}
	}
	return out
}
