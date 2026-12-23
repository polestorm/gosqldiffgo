package diff

import "github.com/polestorm/gosqldiffgo/schema"

// Patch returns the schema the old one becomes when the allowed changes are made and the others are not: a
// copy of Result.Old with every change for which allow returns true applied. With a nil allow every change is
// applied, and the result compares equal to Result.New. A program that makes only the safe changes on its own
// can ask what the database will look like afterwards.
func (r *Result) Patch(allow func(*Change) bool) *schema.Schema {
	out := r.Old.Clone()
	for _, ch := range r.Changes {
		if allow != nil && !allow(ch) {
			continue
		}
		switch ch.Code {
		case TableAdd:
			out.Tables = append(out.Tables, ch.NewTable.Clone())
		case TableDrop:
			for i, t := range out.Tables {
				if schema.SameName(t.Name, ch.Table) {
					out.Tables = append(out.Tables[:i], out.Tables[i+1:]...)
					break
				}
			}
		default:
			if t := out.Table(ch.Table); t != nil {
				PatchTable(t, ch)
			}
		}
	}
	// Zapis typu, który dla silnika znaczy to samo ("INT" i "INTEGER" w SQLite), nie jest zmianą, ale skrypt
	// pisze kolumnę tak, jak ma ją nowy schemat, a w SQLite od zapisu zależy, czy klucz jest numerem wiersza.
	if r.New != nil {
		for _, t := range out.Tables {
			nt := r.New.Table(t.Name)
			if nt == nil {
				continue
			}
			for _, c := range t.Columns {
				if nc := nt.Column(c.Name); nc != nil && schema.SameType(r.Engine, c.Type, nc.Type) {
					c.Type = nc.Type
				}
			}
		}
	}
	return out
}

// PatchTable applies one change of a table (any change but the adding and dropping of a table) to t, which is
// changed in place.
func PatchTable(t *schema.Table, ch *Change) {
	column := func() *schema.Column {
		if ch.NewColumn == nil {
			return nil
		}
		return t.Column(ch.NewColumn.Name)
	}
	switch ch.Code {
	case ColumnAdd:
		if t.Column(ch.NewColumn.Name) == nil {
			t.Columns = append(t.Columns, ch.NewColumn.Clone())
		}
	case ColumnDrop:
		for i, c := range t.Columns {
			if schema.SameName(c.Name, ch.OldColumn.Name) {
				t.Columns = append(t.Columns[:i], t.Columns[i+1:]...)
				break
			}
		}
	case ColumnGenerated:
		for i, c := range t.Columns {
			if schema.SameName(c.Name, ch.NewColumn.Name) {
				t.Columns[i] = ch.NewColumn.Clone()
			}
		}
	case ColumnType:
		if c := column(); c != nil {
			c.Type = ch.NewColumn.Type
		}
	case ColumnNotNull, ColumnNullable:
		if c := column(); c != nil {
			c.NotNull = ch.Code == ColumnNotNull
		}
	case ColumnDefault:
		if c := column(); c != nil {
			c.Default = ch.NewColumn.Clone().Default
		}
	case ColumnCollation:
		if c := column(); c != nil {
			c.Collation = ch.NewColumn.Collation
		}
	case ColumnAuto:
		if c := column(); c != nil {
			c.Auto, c.AutoNative = ch.NewColumn.Auto, ch.NewColumn.AutoNative
			// w SQLite o numerowaniu rozstrzyga zapis typu (INTEGER, a nie INT), choć typy są te same
			c.Type = ch.NewColumn.Type
		}
	case PrimaryKeyAdd, PrimaryKeyChange:
		t.PrimaryKey = ch.NewKey.Clone()
	case PrimaryKeyDrop:
		t.PrimaryKey = nil
	case UniqueAdd:
		if ch.NewKey != nil {
			t.Uniques = append(t.Uniques, ch.NewKey.Clone())
		} else if ch.NewIndex != nil {
			x := *ch.NewIndex
			t.Indexes = append(t.Indexes, &x)
		}
	case UniqueDrop:
		if ch.OldKey != nil {
			// ograniczenia unikalne to zbiór według kolumn: powtórzone znika razem z pierwszym
			kept := t.Uniques[:0:0]
			for _, u := range t.Uniques {
				if !schema.SameColumns(u.Columns, ch.OldKey.Columns) {
					kept = append(kept, u)
				}
			}
			t.Uniques = kept
		} else if ch.OldIndex != nil {
			dropIndex(t, ch.OldIndex.Name)
		}
	case CheckAdd:
		k := *ch.NewCheck
		t.Checks = append(t.Checks, &k)
	case CheckDrop:
		for i, k := range t.Checks {
			if k.Describe() == ch.OldCheck.Describe() {
				t.Checks = append(t.Checks[:i], t.Checks[i+1:]...)
				break
			}
		}
	case ForeignKeyAdd:
		t.ForeignKeys = append(t.ForeignKeys, cloneFK(ch.NewFK))
	case ForeignKeyDrop, ForeignKeyChange:
		for i, f := range t.ForeignKeys {
			if f.Describe() == ch.OldFK.Describe() {
				if ch.Code == ForeignKeyChange {
					t.ForeignKeys[i] = cloneFK(ch.NewFK)
				} else {
					t.ForeignKeys = append(t.ForeignKeys[:i], t.ForeignKeys[i+1:]...)
				}
				break
			}
		}
	case IndexAdd:
		x := *ch.NewIndex
		t.Indexes = append(t.Indexes, &x)
	case IndexDrop:
		dropIndex(t, ch.OldIndex.Name)
	case IndexChange:
		for i, x := range t.Indexes {
			if schema.SameName(x.Name, ch.OldIndex.Name) {
				n := *ch.NewIndex
				t.Indexes[i] = &n
			}
		}
	}
}

func cloneFK(f *schema.ForeignKey) *schema.ForeignKey {
	c := *f
	c.Columns = append([]string(nil), f.Columns...)
	c.RefColumns = append([]string(nil), f.RefColumns...)
	return &c
}

func dropIndex(t *schema.Table, name string) {
	for i, x := range t.Indexes {
		if schema.SameName(x.Name, name) {
			t.Indexes = append(t.Indexes[:i], t.Indexes[i+1:]...)
			return
		}
	}
}
