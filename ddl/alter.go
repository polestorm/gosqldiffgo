package ddl

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/polestorm/gosqldiffgo/diff"
	"github.com/polestorm/gosqldiffgo/schema"
)

// Error codes of package ddl.
const (
	ErrNoEngine = "ddl.no-engine" // the comparison was made without an engine, so no script can be written
)

// Error is a failure to write a script.
type Error struct {
	Code    string
	Message string
}

// Error returns the code and the message.
func (e *Error) Error() string { return e.Code + ": " + e.Message }

// Options says which changes a script may carry out. With the zero value the safe changes and the changes
// that depend on the data are executed, and the destructive ones are written as comments.
type Options struct {
	// Destructive allows the changes that lose data (dropped tables and columns, cut text).
	Destructive bool
	// SafeOnly leaves only the changes of class safe; it wins over Destructive.
	SafeOnly bool
	// SQLiteVersion is the version of the SQLite library that will run the script, as sqlite_version() gives
	// it ("3.53.3"). The script then uses what that version can do in place: ALTER TABLE … DROP COLUMN from
	// 3.35.0, and ALTER COLUMN … SET/DROP NOT NULL, ADD CONSTRAINT … CHECK and DROP CONSTRAINT from 3.53.0.
	// Empty means the version is not known: the script rebuilds the table wherever an older library would
	// have to, which works on every version. Other engines ignore it.
	SQLiteVersion string
}

// sqliteAtLeast: czy podana wersja SQLite to co najmniej major.minor; nieznana i nieczytelna to nie.
func (o Options) sqliteAtLeast(major, minor int) bool {
	parts := strings.Split(strings.TrimSpace(o.SQLiteVersion), ".")
	if len(parts) < 2 {
		return false
	}
	a, err1 := strconv.Atoi(parts[0])
	b, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil {
		return false
	}
	return a > major || a == major && b >= minor
}

func (o Options) allows(class diff.Class) bool {
	switch class {
	case diff.Safe:
		return true
	case diff.Data:
		return !o.SafeOnly
	}
	return o.Destructive && !o.SafeOnly
}

// Alter writes the script that changes a database from the old schema of the comparison to the new one, for
// the engine of the comparison. Changes the options do not allow are in the script as comments, so a person
// sees what was left out. For PostgreSQL and SQLite the script is one transaction; MySQL ends a transaction at
// every statement that changes the schema, so its script has none, and a note says so.
func Alter(res *diff.Result, opts Options) (*Script, error) {
	if res.Engine == "" {
		return nil, &Error{ErrNoEngine, "the comparison has no engine; give diff.Options.Engine"}
	}
	p := &plan{res: res, opts: opts, w: writer{res.Engine}, sc: &Script{Engine: res.Engine}, commented: map[*diff.Change]bool{}}
	for _, n := range res.Notes {
		p.sc.note(n)
	}
	if len(res.Changes) == 0 {
		return p.sc, nil
	}
	switch res.Engine {
	case schema.SQLite:
		p.sqlite()
	case schema.MySQL:
		p.mysql()
	default:
		p.postgresql()
	}
	return p.sc, nil
}

type plan struct {
	res       *diff.Result
	opts      Options
	w         writer
	sc        *Script
	commented map[*diff.Change]bool // zmiany, które mają już swój komentarz w skrypcie
	older     bool                  // SQLite: przebudowa tam, gdzie nowsza wersja zmieniłaby tabelę w miejscu
}

func (p *plan) enabled(ch *diff.Change) bool { return p.opts.allows(ch.Class) }

// emit dopisuje polecenie zmiany; pierwsze polecenie zmiany niesie jej opis.
func (p *plan) emit(ch *diff.Change, sql string) {
	st := Statement{SQL: sql, Class: ch.Class, Disabled: !p.enabled(ch), Changes: []*diff.Change{ch}}
	if !p.commented[ch] {
		p.commented[ch] = true
		st.Comment = ch.String()
		if st.Disabled {
			st.Comment += "\nnot executed: " + ch.Class.String() + " changes are not allowed"
		}
	}
	p.sc.add(st)
}

// tname zwraca nazwę tabeli tak, jak ma ją baza: starą, jeśli tabela już jest.
func (p *plan) tname(name string) string {
	if t := p.res.Old.Table(name); t != nil {
		return t.Name
	}
	if t := p.res.New.Table(name); t != nil {
		return t.Name
	}
	return name
}

// cname zwraca nazwę kolumny tak, jak ma ją baza: starą, jeśli kolumna już jest.
func (p *plan) cname(table, column string) string {
	if t := p.res.Old.Table(table); t != nil {
		if c := t.Column(column); c != nil {
			return c.Name
		}
	}
	return column
}

func (p *plan) cols(table string, columns []string) string {
	out := make([]string, len(columns))
	for i, c := range columns {
		out[i] = p.w.q(p.cname(table, c))
	}
	return strings.Join(out, ", ")
}

// fk pisze klucz obcy z nazwami tabel i kolumn, jakie ma baza.
func (p *plan) fk(table string, f *schema.ForeignKey) string {
	g := *f
	g.Columns = nil
	for _, c := range f.Columns {
		g.Columns = append(g.Columns, p.cname(table, c))
	}
	g.RefTable = p.tname(f.RefTable)
	g.RefColumns = nil
	for _, c := range f.RefColumns {
		g.RefColumns = append(g.RefColumns, p.cname(f.RefTable, c))
	}
	return p.w.foreignKey(&g)
}

func (p *plan) index(table string, x *schema.Index) string {
	y := *x
	y.Columns = nil
	for _, c := range x.Columns {
		y.Columns = append(y.Columns, p.cname(table, c))
	}
	return p.w.createIndex(p.tname(table), &y)
}

// bounce to klucz obcy, którego zmiana nie dotyczy, ale który trzeba zdjąć i założyć z powrotem, bo zmienia
// się typ jego kolumny albo klucz, na który wskazuje.
type bounce struct {
	table    *schema.Table // stara tabela
	old, new *schema.ForeignKey
	why      string
}

func (p *plan) bounces() []bounce {
	typed := map[string]bool{} // tabela.kolumna ze zmianą typu
	keyed := map[string]bool{} // tabela(kolumny) z usuwanym albo zmienianym kluczem
	changed := map[*schema.ForeignKey]bool{}
	for _, ch := range p.res.Changes {
		if !p.enabled(ch) {
			continue
		}
		switch ch.Code {
		case diff.ColumnType, diff.ColumnGenerated:
			typed[schema.Fold(ch.Table+"."+ch.Object)] = true
		case diff.PrimaryKeyChange, diff.PrimaryKeyDrop, diff.UniqueDrop:
			cols := []string(nil)
			if ch.OldKey != nil {
				cols = ch.OldKey.Columns
			} else if ch.OldIndex != nil {
				cols = ch.OldIndex.Columns
			}
			keyed[schema.Fold(ch.Table+"("+strings.Join(cols, ",")+")")] = true
		case diff.ForeignKeyDrop, diff.ForeignKeyChange:
			changed[ch.OldFK] = true
		}
	}
	var out []bounce
	for _, t := range p.res.Old.Tables {
		n := p.res.New.Table(t.Name)
		if n == nil {
			continue
		}
		for _, f := range t.ForeignKeys {
			if changed[f] {
				continue
			}
			var g *schema.ForeignKey
			for _, c := range n.ForeignKeys {
				if schema.SameColumns(c.Columns, f.Columns) && schema.SameName(c.RefTable, f.RefTable) {
					g = c
					break
				}
			}
			if g == nil {
				continue
			}
			why := ""
			for _, c := range f.Columns {
				if typed[schema.Fold(t.Name+"."+c)] {
					why = "the type of " + t.Name + "." + c + " changes"
				}
			}
			ref := p.res.Old.RefColumns(f)
			for _, c := range ref {
				if typed[schema.Fold(f.RefTable+"."+c)] {
					why = "the type of " + f.RefTable + "." + c + " changes"
				}
			}
			if keyed[schema.Fold(f.RefTable+"("+strings.Join(ref, ",")+")")] {
				why = "the key of " + f.RefTable + " it points to changes"
			}
			if why != "" {
				out = append(out, bounce{t, f, g, why})
			}
		}
	}
	return out
}

// assumed zwraca nazwę ograniczenia: podaną albo taką, jaką silnik nadaje sam; wtedy skrypt dostaje uwagę.
func (p *plan) assumed(table, given, guess, what string) string {
	if given != "" {
		return given
	}
	p.sc.note(fmt.Sprintf("the old schema does not name %s of %s; the script assumes the name %s, which the engine gives by default: check it", what, table, guess))
	return guess
}

func (p *plan) pgFKName(t *schema.Table, f *schema.ForeignKey) string {
	return p.assumed(t.Name, f.Name, t.Name+"_"+strings.Join(f.Columns, "_")+"_fkey", "a foreign key")
}

func (p *plan) postgresql() {
	w, sc, res := p.w, p.sc, p.res
	alter := func(table string) string { return "ALTER TABLE " + w.q(p.tname(table)) + " " }
	sc.add(Statement{SQL: "BEGIN", Kind: Begin})
	bounces := p.bounces()
	// A: zdjęcie kluczy obcych, potem indeksów i ograniczeń
	for _, ch := range res.Changes {
		if ch.Code == diff.ForeignKeyDrop || ch.Code == diff.ForeignKeyChange {
			p.emit(ch, alter(ch.Table)+"DROP CONSTRAINT "+w.q(p.pgFKName(ch.OldTable, ch.OldFK)))
		}
	}
	for _, b := range bounces {
		sc.add(Statement{SQL: alter(b.table.Name) + "DROP CONSTRAINT " + w.q(p.pgFKName(b.table, b.old)),
			Comment: "the foreign key " + b.old.Describe() + " of " + b.table.Name + " is dropped and made again: " + b.why})
	}
	for _, ch := range res.Changes {
		switch ch.Code {
		case diff.IndexDrop, diff.IndexChange:
			p.emit(ch, "DROP INDEX "+w.q(ch.OldIndex.Name))
		case diff.UniqueDrop:
			if ch.OldIndex != nil {
				p.emit(ch, "DROP INDEX "+w.q(ch.OldIndex.Name))
			} else {
				name := p.assumed(ch.Table, ch.OldKey.Name, ch.OldTable.Name+"_"+strings.Join(ch.OldKey.Columns, "_")+"_key", "a unique constraint")
				p.emit(ch, alter(ch.Table)+"DROP CONSTRAINT "+w.q(name))
			}
		case diff.CheckDrop:
			name := p.assumed(ch.Table, ch.OldCheck.Name, ch.OldTable.Name+"_check", "a check constraint")
			p.emit(ch, alter(ch.Table)+"DROP CONSTRAINT "+w.q(name))
		case diff.PrimaryKeyDrop, diff.PrimaryKeyChange:
			name := p.assumed(ch.Table, ch.OldKey.Name, ch.OldTable.Name+"_pkey", "the primary key")
			p.emit(ch, alter(ch.Table)+"DROP CONSTRAINT "+w.q(name))
		}
	}
	// B: nowe tabele, bez kluczy obcych
	for _, ch := range res.Changes {
		if ch.Code == diff.TableAdd {
			p.emit(ch, w.createTable(ch.NewTable, ch.NewTable.Name, false))
		}
	}
	// C: kolumny
	typeChanged := map[*schema.Column]bool{}
	for _, ch := range res.Changes {
		col := func() string { return "ALTER COLUMN " + w.q(p.cname(ch.Table, ch.Object)) + " " }
		switch ch.Code {
		case diff.ColumnAdd:
			p.emit(ch, alter(ch.Table)+"ADD COLUMN "+w.column(ch.NewTable, ch.NewColumn))
		case diff.ColumnGenerated:
			p.emit(ch, alter(ch.Table)+"DROP COLUMN "+w.q(p.cname(ch.Table, ch.Object)))
			p.emit(ch, alter(ch.Table)+"ADD COLUMN "+w.column(ch.NewTable, ch.NewColumn))
		case diff.ColumnType:
			typeChanged[ch.NewColumn] = true
			if ch.OldColumn.Default != nil {
				p.emit(ch, alter(ch.Table)+col()+"DROP DEFAULT")
			}
			typ := w.typeSQL(ch.NewColumn)
			sql := alter(ch.Table) + col() + "TYPE " + typ
			if ch.OldColumn.Type.Kind != ch.NewColumn.Type.Kind || ch.OldColumn.Type.Kind == schema.Other {
				sql += " USING " + w.q(p.cname(ch.Table, ch.Object)) + "::" + typ
			}
			p.emit(ch, sql)
			if ch.NewColumn.Default != nil && !ch.NewColumn.Auto {
				p.emit(ch, alter(ch.Table)+col()+"SET DEFAULT "+w.defaultSQL(ch.NewColumn))
			}
		case diff.ColumnNotNull:
			p.emit(ch, alter(ch.Table)+col()+"SET NOT NULL")
		case diff.ColumnNullable:
			p.emit(ch, alter(ch.Table)+col()+"DROP NOT NULL")
		case diff.ColumnDefault:
			switch {
			case typeChanged[ch.NewColumn] && p.enabledType(ch):
				// wartość domyślną ustawiła już zmiana typu
				p.emit(ch, "")
			case ch.NewColumn.Default == nil:
				p.emit(ch, alter(ch.Table)+col()+"DROP DEFAULT")
			default:
				p.emit(ch, alter(ch.Table)+col()+"SET DEFAULT "+w.defaultSQL(ch.NewColumn))
			}
		case diff.ColumnCollation:
			to := w.collate(ch.NewColumn)
			if to == "" {
				to = ` COLLATE "default"`
			}
			p.emit(ch, alter(ch.Table)+col()+"TYPE "+w.typeSQL(ch.NewColumn)+to)
		case diff.ColumnAuto:
			switch {
			case ch.NewColumn.Auto && ch.NewColumn.AutoNative == "always":
				p.emit(ch, alter(ch.Table)+col()+"ADD GENERATED ALWAYS AS IDENTITY")
			case ch.NewColumn.Auto:
				p.emit(ch, alter(ch.Table)+col()+"ADD GENERATED BY DEFAULT AS IDENTITY")
			case ch.OldColumn.AutoNative == "serial":
				p.emit(ch, alter(ch.Table)+col()+"DROP DEFAULT")
			default:
				p.emit(ch, alter(ch.Table)+col()+"DROP IDENTITY IF EXISTS")
			}
		}
	}
	for _, ch := range res.Changes {
		if ch.Code == diff.ColumnDrop {
			p.emit(ch, alter(ch.Table)+"DROP COLUMN "+w.q(p.cname(ch.Table, ch.Object)))
		}
	}
	// D: klucze, ograniczenia, indeksy
	for _, ch := range res.Changes {
		switch ch.Code {
		case diff.PrimaryKeyAdd, diff.PrimaryKeyChange:
			p.emit(ch, alter(ch.Table)+"ADD "+constraint(w, ch.NewKey.Name, "PRIMARY KEY ("+p.cols(ch.Table, ch.NewKey.Columns)+")"))
		case diff.UniqueAdd:
			if ch.NewIndex != nil {
				p.emit(ch, p.index(ch.Table, ch.NewIndex))
			} else {
				p.emit(ch, alter(ch.Table)+"ADD "+constraint(w, ch.NewKey.Name, "UNIQUE ("+p.cols(ch.Table, ch.NewKey.Columns)+")"))
			}
		case diff.CheckAdd:
			p.emit(ch, alter(ch.Table)+"ADD "+w.check(ch.NewCheck))
		case diff.IndexAdd, diff.IndexChange:
			p.emit(ch, p.index(ch.Table, ch.NewIndex))
		case diff.TableAdd:
			for _, x := range ch.NewTable.Indexes {
				p.emit(ch, w.createIndex(ch.NewTable.Name, x))
			}
		}
	}
	// F: klucze obce
	for _, ch := range res.Changes {
		switch ch.Code {
		case diff.TableAdd:
			for _, f := range ch.NewTable.ForeignKeys {
				p.emit(ch, alter(ch.Table)+"ADD "+p.fk(ch.Table, f))
			}
		case diff.ForeignKeyAdd, diff.ForeignKeyChange:
			p.emit(ch, alter(ch.Table)+"ADD "+p.fk(ch.Table, ch.NewFK))
		}
	}
	for _, b := range bounces {
		sc.add(Statement{SQL: alter(b.table.Name) + "ADD " + p.fk(b.table.Name, b.new)})
	}
	// G: usuwane tabele
	for _, ch := range res.Changes {
		if ch.Code == diff.TableDrop {
			p.emit(ch, "DROP TABLE "+w.q(ch.OldTable.Name))
		}
	}
	sc.add(Statement{SQL: "COMMIT", Kind: Commit})
}

// enabledType mówi, czy zmiana typu tej samej kolumny jest wykonywana.
func (p *plan) enabledType(def *diff.Change) bool {
	for _, ch := range p.res.Changes {
		if ch.Code == diff.ColumnType && ch.NewColumn == def.NewColumn {
			return p.enabled(ch)
		}
	}
	return false
}

// inherit przenosi na kolumnę nowej definicji atrybuty spoza modelu, o których nowy schemat nic nie mówi.
func inherit(old, new *schema.Column) *schema.Column {
	out := new.Clone()
	if old != nil && out.Extra == "" && !old.Generated && !out.Generated {
		out.Extra = old.Extra
	}
	return out
}

func (p *plan) mysql() {
	w, sc, res := p.w, p.sc, p.res
	sc.note("MySQL ends the transaction at every statement that changes the schema: when a statement fails, the ones before it stay applied")
	alter := func(table string) string { return "ALTER TABLE " + w.q(p.tname(table)) + " " }
	fkName := func(t *schema.Table, f *schema.ForeignKey) string {
		n := 1
		for i, g := range t.ForeignKeys {
			if g == f {
				n = i + 1
			}
		}
		return p.assumed(t.Name, f.Name, fmt.Sprintf("%s_ibfk_%d", t.Name, n), "a foreign key")
	}
	bounces := p.bounces()
	// A: zdjęcie kluczy obcych
	for _, ch := range res.Changes {
		if ch.Code == diff.ForeignKeyDrop || ch.Code == diff.ForeignKeyChange {
			p.emit(ch, alter(ch.Table)+"DROP FOREIGN KEY "+w.q(fkName(ch.OldTable, ch.OldFK)))
		}
	}
	for _, b := range bounces {
		sc.add(Statement{SQL: alter(b.table.Name) + "DROP FOREIGN KEY " + w.q(fkName(b.table, b.old)),
			Comment: "the foreign key " + b.old.Describe() + " of " + b.table.Name + " is dropped and made again: " + b.why})
	}
	// B: nowe tabele z indeksami, bez kluczy obcych
	for _, ch := range res.Changes {
		if ch.Code == diff.TableAdd {
			p.emit(ch, w.createTable(ch.NewTable, ch.NewTable.Name, false))
			for _, x := range ch.NewTable.Indexes {
				p.emit(ch, w.createIndex(ch.NewTable.Name, x))
			}
		}
	}
	// C: jedna zmiana na tabelę; MySQL wykonuje ją w całości albo wcale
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
		var drops, adds, modifies, defaults, columnDrops, keys []string
		var done []*diff.Change
		use := func(ch *diff.Change, list *[]string, clause string) {
			if !p.enabled(ch) {
				p.emit(ch, alter(t.Name)+clause)
				return
			}
			*list = append(*list, clause)
			for _, d := range done {
				if d == ch {
					return
				}
			}
			done = append(done, ch)
		}
		indexClause := func(x *schema.Index) string {
			out := "ADD "
			switch {
			case x.Using == "fulltext" || x.Using == "spatial":
				out += strings.ToUpper(x.Using) + " "
			case x.Unique:
				out += "UNIQUE "
			}
			out += "INDEX " + w.q(x.Name) + " "
			if x.Expr != "" {
				return out + x.Expr
			}
			return out + "(" + p.cols(t.Name, x.Columns) + ")"
		}
		// kolumny, których definicję trzeba napisać od nowa: typ, pustość, numerowanie
		rewritten := map[string]*schema.Column{}
		var order []string
		for _, ch := range mine {
			switch ch.Code {
			case diff.ColumnType, diff.ColumnNotNull, diff.ColumnNullable, diff.ColumnAuto, diff.ColumnCollation, diff.ColumnDefault:
				key := schema.Fold(ch.Object)
				if rewritten[key] == nil {
					c := inherit(ch.OldColumn, ch.OldColumn)
					c.Extra = inherit(ch.OldColumn, ch.NewColumn).Extra
					rewritten[key] = c
					order = append(order, key)
				}
			}
		}
		needModify := map[string]bool{}
		for _, ch := range mine {
			key := schema.Fold(ch.Object)
			switch ch.Code {
			case diff.ColumnType, diff.ColumnNotNull, diff.ColumnNullable, diff.ColumnAuto, diff.ColumnCollation:
				if p.enabled(ch) {
					diff.PatchTable(&schema.Table{Columns: []*schema.Column{rewritten[key]}}, ch)
					needModify[key] = true
				}
			case diff.ColumnDefault:
				if p.enabled(ch) {
					diff.PatchTable(&schema.Table{Columns: []*schema.Column{rewritten[key]}}, ch)
					if d := ch.NewColumn.Default; d != nil && d.Kind != schema.DefaultNumber && d.Kind != schema.DefaultText && d.Kind != schema.DefaultBool {
						// ALTER COLUMN … SET DEFAULT przyjmuje w MySQL tylko stałą; chwilę bieżącą ustawia MODIFY
						needModify[key] = true
					}
				}
			}
		}
		for _, ch := range mine {
			key := schema.Fold(ch.Object)
			name := w.q(p.cname(t.Name, ch.Object))
			switch ch.Code {
			case diff.IndexDrop, diff.IndexChange:
				use(ch, &drops, "DROP INDEX "+w.q(ch.OldIndex.Name))
			case diff.UniqueDrop:
				if ch.OldIndex != nil {
					use(ch, &drops, "DROP INDEX "+w.q(ch.OldIndex.Name))
				} else {
					use(ch, &drops, "DROP INDEX "+w.q(p.assumed(t.Name, ch.OldKey.Name, ch.OldKey.Columns[0], "a unique constraint")))
				}
			case diff.CheckDrop:
				n := 1
				for i, k := range old.Checks {
					if k == ch.OldCheck {
						n = i + 1
					}
				}
				use(ch, &drops, "DROP CHECK "+w.q(p.assumed(t.Name, ch.OldCheck.Name, fmt.Sprintf("%s_chk_%d", old.Name, n), "a check constraint")))
			case diff.PrimaryKeyDrop, diff.PrimaryKeyChange:
				use(ch, &drops, "DROP PRIMARY KEY")
			case diff.ColumnAdd:
				use(ch, &adds, "ADD COLUMN "+w.column(t, ch.NewColumn))
			case diff.ColumnGenerated:
				use(ch, &columnDrops, "DROP COLUMN "+name)
				use(ch, &adds, "ADD COLUMN "+w.column(t, ch.NewColumn))
			case diff.ColumnType, diff.ColumnNotNull, diff.ColumnNullable, diff.ColumnAuto, diff.ColumnCollation:
				if !p.enabled(ch) {
					// zmiana niedozwolona: pokazujemy, jak wyglądałaby kolumna po niej
					c := inherit(ch.OldColumn, ch.NewColumn)
					c.Name = p.cname(t.Name, ch.Object)
					p.emit(ch, alter(t.Name)+"MODIFY COLUMN "+w.column(t, c))
					continue
				}
				clause := "MODIFY COLUMN " + w.column(t, rewritten[key])
				found := false
				for _, m := range modifies {
					found = found || m == clause
				}
				if found {
					use(ch, new([]string), "")
				} else {
					use(ch, &modifies, clause)
				}
			case diff.ColumnDefault:
				switch {
				case needModify[key] && p.enabled(ch):
					// wartość domyślna jest w MODIFY COLUMN: w tym, który już stoi, albo w dopisanym tutaj
					clause := "MODIFY COLUMN " + w.column(t, rewritten[key])
					found := false
					for _, m := range modifies {
						found = found || m == clause
					}
					if found {
						use(ch, new([]string), "")
					} else {
						use(ch, &modifies, clause)
					}
				case ch.NewColumn.Default == nil:
					use(ch, &defaults, "ALTER COLUMN "+name+" DROP DEFAULT")
				default:
					use(ch, &defaults, "ALTER COLUMN "+name+" SET DEFAULT "+w.defaultSQL(ch.NewColumn))
				}
			case diff.ColumnDrop:
				use(ch, &columnDrops, "DROP COLUMN "+name)
			case diff.PrimaryKeyAdd:
				use(ch, &keys, "ADD PRIMARY KEY ("+p.cols(t.Name, ch.NewKey.Columns)+")")
			case diff.UniqueAdd:
				if ch.NewIndex != nil {
					use(ch, &keys, indexClause(ch.NewIndex))
				} else {
					use(ch, &keys, "ADD "+constraint(w, ch.NewKey.Name, "UNIQUE ("+p.cols(t.Name, ch.NewKey.Columns)+")"))
				}
			case diff.CheckAdd:
				use(ch, &keys, "ADD "+w.check(ch.NewCheck))
			case diff.IndexAdd:
				use(ch, &keys, indexClause(ch.NewIndex))
			}
		}
		// drugi przebieg dla zmian, które mają część „dodaj” po części „usuń”
		for _, ch := range mine {
			switch ch.Code {
			case diff.PrimaryKeyChange:
				use(ch, &keys, "ADD PRIMARY KEY ("+p.cols(t.Name, ch.NewKey.Columns)+")")
			case diff.IndexChange:
				use(ch, &keys, indexClause(ch.NewIndex))
			}
		}
		_ = order
		var clauses []string
		for _, list := range [][]string{drops, adds, modifies, defaults, columnDrops, keys} {
			clauses = append(clauses, list...)
		}
		if len(clauses) == 0 {
			continue
		}
		st := Statement{SQL: "ALTER TABLE " + w.q(old.Name) + "\n  " + strings.Join(clauses, ",\n  "), Changes: done}
		var lines []string
		for _, ch := range done {
			st.Class = max(st.Class, ch.Class)
			lines = append(lines, ch.String())
			p.commented[ch] = true
		}
		st.Comment = strings.Join(lines, "\n")
		sc.add(st)
	}
	// D: klucze obce
	for _, ch := range res.Changes {
		switch ch.Code {
		case diff.TableAdd:
			for _, f := range ch.NewTable.ForeignKeys {
				p.emit(ch, alter(ch.Table)+"ADD "+p.fk(ch.Table, f))
			}
		case diff.ForeignKeyAdd, diff.ForeignKeyChange:
			p.emit(ch, alter(ch.Table)+"ADD "+p.fk(ch.Table, ch.NewFK))
		}
	}
	for _, b := range bounces {
		sc.add(Statement{SQL: alter(b.table.Name) + "ADD " + p.fk(b.table.Name, b.new)})
	}
	// E: usuwane tabele
	for _, ch := range res.Changes {
		if ch.Code == diff.TableDrop {
			p.emit(ch, "DROP TABLE "+w.q(ch.OldTable.Name))
		}
	}
}
