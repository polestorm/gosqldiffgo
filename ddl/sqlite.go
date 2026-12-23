package ddl

import (
	"strings"

	"github.com/polestorm/gosqldiffgo/diff"
	"github.com/polestorm/gosqldiffgo/schema"
)

// SQLite zmienia tabelę poleceniem ALTER TABLE tylko w kilku przypadkach (https://www.sqlite.org/lang_altertable.html,
// stan sprawdzony 2026-12-23): dodanie kolumny z ograniczeniami opisanymi w rozdziale 4 i usunięcie kolumny, do
// której nic się nie odwołuje (rozdział 5). Wszystko inne robimy procedurą z rozdziału 8: nowa tabela, kopia
// danych, usunięcie starej, zmiana nazwy, odtworzenie indeksów i wyzwalaczy, przy wyłączonych kluczach obcych.
// ALTER COLUMN … SET/DROP NOT NULL (od 3.53.0) nie jest używane: przebudowa działa na każdej wersji.

// addable mówi, czy kolumnę da się dodać poleceniem ALTER TABLE … ADD COLUMN.
func addable(c *schema.Column) bool {
	if c.Generated || c.Auto || c.NotNull && c.Default == nil {
		return false
	}
	if c.Default == nil {
		return true
	}
	switch c.Default.Kind {
	case schema.DefaultNumber, schema.DefaultText, schema.DefaultBool:
		return true
	}
	return false
}

// mentions mówi, czy w tekście stoi nazwa jako osobne słowo, bez względu na wielkość liter.
func mentions(text, name string) bool {
	text, name = strings.ToLower(text), strings.ToLower(name)
	if name == "" {
		return false
	}
	for from := 0; ; {
		i := strings.Index(text[from:], name)
		if i < 0 {
			return false
		}
		i += from
		end := i + len(name)
		word := func(c byte) bool { return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 0x80 }
		if (i == 0 || !word(text[i-1])) && (end == len(text) || !word(text[end])) {
			return true
		}
		from = i + 1
	}
}

// droppable mówi, czy kolumnę starej tabeli da się usunąć poleceniem ALTER TABLE … DROP COLUMN: nie należy do
// klucza, unique, indeksu ani klucza obcego i nie wspomina jej check, kolumna liczona ani wyzwalacz. keep to
// indeksy, które zostają po zmianie.
func droppable(t *schema.Table, name string, keep func(*schema.Index) bool) bool {
	if t.InPrimaryKey(name) {
		return false
	}
	has := func(list []string) bool {
		for _, c := range list {
			if schema.SameName(c, name) {
				return true
			}
		}
		return false
	}
	for _, u := range t.Uniques {
		if has(u.Columns) {
			return false
		}
	}
	for _, x := range t.Indexes {
		if keep(x) && (has(x.Columns) || mentions(x.Expr, name) || mentions(x.Extra, name)) {
			return false
		}
	}
	for _, f := range t.ForeignKeys {
		if has(f.Columns) {
			return false
		}
	}
	for _, k := range t.Checks {
		if mentions(k.Expr, name) {
			return false
		}
	}
	for _, c := range t.Columns {
		if !schema.SameName(c.Name, name) && c.Generated && mentions(c.Extra, name) {
			return false
		}
	}
	for _, a := range t.Attached {
		if mentions(a.SQL, name) {
			return false
		}
	}
	return true
}

func (p *plan) sqlite() {
	w, sc, res := p.w, p.sc, p.res
	var body []Statement
	swap := func(fn func()) { // polecenia z fn trafiają do body, nie wprost do skryptu
		saved := sc.Statements
		sc.Statements = nil
		fn()
		body = append(body, sc.Statements...)
		sc.Statements = saved
	}
	rebuilt := false
	swap(func() {
		for _, ch := range res.Changes {
			if ch.Code != diff.TableAdd {
				continue
			}
			p.emit(ch, w.createTable(ch.NewTable, ch.NewTable.Name, true))
			for _, x := range ch.NewTable.Indexes {
				p.emit(ch, w.createIndex(ch.NewTable.Name, x))
			}
			for _, a := range ch.NewTable.Attached {
				p.emit(ch, a.SQL)
			}
		}
		for _, t := range res.New.Tables {
			old := res.Old.Table(t.Name)
			if old == nil {
				continue
			}
			var mine []*diff.Change
			for _, ch := range res.Changes {
				if schema.SameName(ch.Table, t.Name) && ch.Code != diff.TableAdd && ch.Code != diff.TableDrop {
					mine = append(mine, ch)
				}
			}
			if len(mine) == 0 {
				continue
			}
			if p.sqliteTable(old, t, mine) {
				rebuilt = true
			}
		}
		for _, ch := range res.Changes {
			if ch.Code == diff.TableDrop {
				p.emit(ch, "DROP TABLE "+w.q(ch.OldTable.Name))
			}
		}
	})
	if rebuilt {
		sc.add(Statement{SQL: "PRAGMA foreign_keys=OFF", Kind: Pragma,
			Comment: "tables are rebuilt: foreign keys are switched off for the transaction and checked before it ends"})
		// bez tego RENAME odmawia, gdy widok odwołuje się do tabeli, której przez chwilę nie ma, i przepisuje
		// odwołania w wyzwalaczach i widokach na nazwę tymczasową
		sc.add(Statement{SQL: "PRAGMA legacy_alter_table=ON", Kind: Pragma,
			Comment: "views and triggers that name a rebuilt table are left as they are while the table is replaced"})
	}
	if p.older {
		if p.opts.SQLiteVersion == "" {
			sc.note("the version of SQLite is not given: tables are rebuilt where only a newer version changes them in place (DROP COLUMN from 3.35.0; NOT NULL and CHECK from 3.53.0)")
		} else {
			sc.note("written for SQLite " + p.opts.SQLiteVersion + ": tables are rebuilt where only a newer version changes them in place (DROP COLUMN from 3.35.0; NOT NULL and CHECK from 3.53.0)")
		}
	}
	sc.add(Statement{SQL: "BEGIN", Kind: Begin})
	sc.Statements = append(sc.Statements, body...)
	if rebuilt {
		sc.add(Statement{SQL: "PRAGMA foreign_key_check", Kind: Verify,
			Comment: "this query must return no rows; a row is a broken foreign key, and then the transaction must be rolled back"})
	}
	sc.add(Statement{SQL: "COMMIT", Kind: Commit})
	if rebuilt {
		sc.add(Statement{SQL: "PRAGMA legacy_alter_table=OFF", Kind: Pragma})
		sc.add(Statement{SQL: "PRAGMA foreign_keys=ON", Kind: Pragma})
		sc.note("the script switches foreign keys off before its transaction and on after it; leave the last line out when the connection works with foreign keys off")
	}
}

// sqliteTable pisze zmiany jednej tabeli i mówi, czy tabela jest przebudowywana.
func (p *plan) sqliteTable(old, new *schema.Table, mine []*diff.Change) (rebuild bool) {
	w := p.w
	dropped := map[string]bool{} // indeksy, które ta zmiana usuwa albo zakłada od nowa
	for _, ch := range mine {
		if p.enabled(ch) && ch.OldIndex != nil && (ch.Code == diff.IndexDrop || ch.Code == diff.IndexChange || ch.Code == diff.UniqueDrop) {
			dropped[schema.Fold(ch.OldIndex.Name)] = true
		}
	}
	keep := func(x *schema.Index) bool { return !dropped[schema.Fold(x.Name)] }
	since := func(major, minor int) bool { // to, co umie dopiero dana wersja SQLite
		if p.opts.sqliteAtLeast(major, minor) {
			return true
		}
		p.older = true
		return false
	}
	simple := func(ch *diff.Change) bool {
		switch ch.Code {
		case diff.IndexAdd, diff.IndexDrop, diff.IndexChange:
			return true
		case diff.UniqueAdd:
			return ch.NewIndex != nil
		case diff.UniqueDrop:
			return ch.OldIndex != nil
		case diff.ColumnAdd:
			return addable(ch.NewColumn)
		case diff.ColumnDrop:
			return droppable(old, ch.OldColumn.Name, keep) && since(3, 35)
		case diff.ColumnNotNull, diff.ColumnNullable:
			return since(3, 53)
		case diff.CheckAdd:
			return since(3, 53)
		case diff.CheckDrop:
			return ch.OldCheck.Name != "" && since(3, 53)
		}
		return false
	}
	all := true
	for _, ch := range mine {
		if p.enabled(ch) {
			rebuild = rebuild || !simple(ch)
		} else {
			all = false
		}
	}
	table := "ALTER TABLE " + w.q(old.Name) + " "
	if !rebuild {
		for _, ch := range mine {
			if ch.OldIndex != nil && (ch.Code == diff.IndexDrop || ch.Code == diff.IndexChange || ch.Code == diff.UniqueDrop) {
				p.emit(ch, "DROP INDEX "+w.q(ch.OldIndex.Name))
			}
		}
		for _, ch := range mine {
			switch {
			case ch.Code == diff.ColumnDrop && simple(ch):
				p.emit(ch, table+"DROP COLUMN "+w.q(ch.OldColumn.Name))
			case ch.Code == diff.ColumnAdd && simple(ch):
				p.emit(ch, table+"ADD COLUMN "+w.column(new, ch.NewColumn))
			case !simple(ch):
				p.emit(ch, "") // zmiana niedozwolona, która wymagałaby przebudowy tabeli
			}
		}
		for _, ch := range mine {
			if !simple(ch) {
				continue
			}
			column := table + "ALTER COLUMN " + w.q(ch.Object) + " "
			switch ch.Code {
			case diff.ColumnNotNull:
				p.emit(ch, column+"SET NOT NULL")
			case diff.ColumnNullable:
				p.emit(ch, column+"DROP NOT NULL")
			case diff.CheckDrop:
				p.emit(ch, table+"DROP CONSTRAINT "+w.q(ch.OldCheck.Name))
			case diff.CheckAdd:
				name := ""
				if ch.NewCheck.Name != "" {
					name = "CONSTRAINT " + w.q(ch.NewCheck.Name) + " "
				}
				p.emit(ch, table+"ADD "+name+"CHECK ("+ch.NewCheck.Expr+")")
			}
		}
		for _, ch := range mine {
			if ch.NewIndex != nil && (ch.Code == diff.IndexAdd || ch.Code == diff.IndexChange || ch.Code == diff.UniqueAdd) {
				p.emit(ch, p.index(old.Name, ch.NewIndex))
			}
		}
		return false
	}
	// tabela po zmianach dozwolonych
	var eff *schema.Table
	if all {
		eff = new.Clone()
		for i, c := range eff.Columns {
			eff.Columns[i] = inherit(old.Column(c.Name), c)
		}
		if eff.Options == "" {
			eff.Options = old.Options
		}
	} else {
		eff = old.Clone()
		for _, ch := range mine {
			if p.enabled(ch) {
				diff.PatchTable(eff, ch)
			}
		}
	}
	attached := append([]*schema.Attached(nil), new.Attached...)
	for _, a := range old.Attached {
		found := false
		for _, b := range new.Attached {
			found = found || schema.SameName(a.Name, b.Name)
		}
		if !found {
			attached = append(attached, a)
		}
	}
	for _, c := range eff.Columns {
		if o := old.Column(c.Name); o != nil && o.Extra != c.Extra {
			p.sc.note("column " + old.Name + "." + c.Name + ": attributes outside the model change from \"" + o.Extra + "\" to \"" + c.Extra + "\"")
		}
	}
	tmp := "gosqldiff_new_" + old.Name
	for p.res.Old.Table(tmp) != nil || p.res.New.Table(tmp) != nil {
		tmp += "_"
	}
	var lines []string
	var done []*diff.Change
	class := diff.Safe
	for _, ch := range mine {
		if !p.enabled(ch) {
			continue
		}
		done = append(done, ch)
		lines = append(lines, ch.String())
		class = max(class, ch.Class)
		p.commented[ch] = true
	}
	lines = append(lines, "SQLite cannot make this change with ALTER TABLE: the table is built anew and its rows are copied")
	add := func(sql, comment string) {
		p.sc.add(Statement{SQL: sql, Class: class, Changes: done, Comment: comment})
	}
	add(w.createTable(eff, tmp, true), strings.Join(lines, "\n"))
	var into, from []string
	for _, c := range eff.Columns {
		if o := old.Column(c.Name); o != nil && !c.Generated {
			into = append(into, w.q(c.Name))
			from = append(from, w.q(o.Name))
		}
	}
	if len(into) > 0 {
		add("INSERT INTO "+w.q(tmp)+" ("+strings.Join(into, ", ")+")\n  SELECT "+strings.Join(from, ", ")+" FROM "+w.q(old.Name), "")
	}
	add("DROP TABLE "+w.q(old.Name), "")
	add("ALTER TABLE "+w.q(tmp)+" RENAME TO "+w.q(old.Name), "")
	for _, x := range eff.Indexes {
		add(w.createIndex(old.Name, x), "")
	}
	for _, a := range attached {
		add(a.SQL, "")
	}
	for _, ch := range mine {
		if !p.enabled(ch) {
			p.emit(ch, "")
		}
	}
	return true
}
