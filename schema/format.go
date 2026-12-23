package schema

import (
	"strings"
)

// String writes the schema as text, one object per line, in the order of the schema. The text is stable: the
// same schema always gives the same bytes. It is meant for people, for tests and for reports, not for parsing.
func (s *Schema) String() string {
	var b strings.Builder
	if s.Engine != "" {
		b.WriteString("engine " + string(s.Engine) + "\n")
	}
	for _, t := range s.Tables {
		b.WriteString("table " + t.Name + "\n")
		for _, c := range t.Columns {
			b.WriteString("  column " + c.Name + " " + c.Describe() + "\n")
		}
		if t.PrimaryKey != nil {
			b.WriteString("  primary key " + t.PrimaryKey.Describe() + "\n")
		}
		for _, u := range t.Uniques {
			b.WriteString("  unique " + u.Describe() + "\n")
		}
		for _, f := range t.ForeignKeys {
			b.WriteString("  foreign key " + f.Describe() + "\n")
		}
		for _, c := range t.Checks {
			b.WriteString("  check " + c.Describe() + "\n")
		}
		for _, x := range t.Indexes {
			b.WriteString("  index " + x.Describe() + "\n")
		}
		if t.Options != "" {
			b.WriteString("  options " + t.Options + "\n")
		}
		for _, a := range t.Attached {
			b.WriteString("  attached " + a.Kind + " " + a.Name + "\n")
		}
	}
	for _, k := range s.Skipped {
		b.WriteString("skipped " + k.Kind + " " + k.Name + "\n")
	}
	return b.String()
}

// Describe writes the definition of the column without its name: "text(50) [varchar(50)] not null default 'x'".
func (c *Column) Describe() string {
	out := c.Type.String()
	if c.Type.Native != "" && c.Type.Kind != Other {
		out += " [" + c.Type.Native + "]"
	}
	if c.NotNull {
		out += " not null"
	}
	if c.Auto {
		out += " auto"
		if c.AutoNative != "" {
			out += "(" + c.AutoNative + ")"
		}
	}
	if c.Default != nil {
		out += " default " + c.Default.Describe()
	}
	if c.Generated {
		out += " generated"
	}
	if c.Collation != "" {
		out += " collate " + c.Collation
	}
	if c.Extra != "" {
		out += " extra " + c.Extra
	}
	return out
}

// Describe writes the default value: "number 0", "text 'abc'", "current_timestamp".
func (d *Default) Describe() string {
	switch d.Kind {
	case DefaultText:
		return "'" + strings.ReplaceAll(d.Text, "'", "''") + "'"
	case DefaultNumber, DefaultBool:
		return d.Text
	case DefaultNow, DefaultToday, DefaultTime:
		return d.Kind
	}
	return "expression " + d.Text
}

// Describe writes the key: "name (a, b)" or "(a, b)".
func (k *Key) Describe() string {
	return named(k.Name, "("+strings.Join(k.Columns, ", ")+")")
}

// Describe writes the foreign key: "name (a) references t (id) on delete cascade".
func (f *ForeignKey) Describe() string {
	out := "(" + strings.Join(f.Columns, ", ") + ") references " + f.RefTable
	if len(f.RefColumns) > 0 {
		out += " (" + strings.Join(f.RefColumns, ", ") + ")"
	}
	if f.OnDelete != "" {
		out += " on delete " + f.OnDelete
	}
	if f.OnUpdate != "" {
		out += " on update " + f.OnUpdate
	}
	return named(f.Name, out)
}

// Describe writes the check: "name (expression)".
func (c *Check) Describe() string { return named(c.Name, "("+c.Expr+")") }

// Describe writes the index: "name (a, b) unique".
func (x *Index) Describe() string {
	out := x.Name + " "
	if x.Expr != "" {
		out += x.Expr
	} else {
		out += "(" + strings.Join(x.Columns, ", ") + ")"
	}
	if x.Unique {
		out += " unique"
	}
	if x.Using != "" {
		out += " using " + x.Using
	}
	if x.Extra != "" {
		out += " " + x.Extra
	}
	return out
}

func named(name, rest string) string {
	if name == "" {
		return rest
	}
	return name + " " + rest
}
