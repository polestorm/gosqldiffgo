// Package diff compares two schemas and lists the changes that turn the old one into the new one. Every change
// has a stable code and a class that says what it can do to the data: safe, data or destructive.
//
//	res := diff.Compare(old, new, diff.Options{Engine: schema.PostgreSQL})
//	if res.Class() == diff.Safe { … the changes can be applied without a person … }
//
// A renamed table or column is reported as one removed and one added: the library does not guess. When exactly
// one column of a type disappears from a table and one of the same type appears, both changes carry a hint.
package diff

import (
	"fmt"
	"strings"

	"github.com/polestorm/gosqldiffgo/schema"
)

// Class says what a change can do to the data already in the database.
type Class int

// The classes, from the mildest.
const (
	// Safe: nothing is lost and the change cannot fail because of the data (a new table, a new column that may
	// be empty or has a default, a new index, a dropped constraint).
	Safe Class = iota
	// Data: whether the change succeeds depends on the rows in the table (NOT NULL on an existing column, a new
	// unique, check or foreign key, a narrower number).
	Data
	// Destructive: data is lost (a dropped table or column, shortened text, a type change without a sure
	// conversion).
	Destructive
)

// String returns "safe", "data" or "destructive".
func (c Class) String() string {
	switch c {
	case Safe:
		return "safe"
	case Data:
		return "data"
	}
	return "destructive"
}

// The codes of changes.
const (
	TableAdd         = "change.table-add"
	TableDrop        = "change.table-drop"
	ColumnAdd        = "change.column-add"
	ColumnDrop       = "change.column-drop"
	ColumnType       = "change.column-type"
	ColumnNotNull    = "change.column-not-null" // the column may no longer be empty
	ColumnNullable   = "change.column-nullable" // the column may now be empty
	ColumnDefault    = "change.column-default"
	ColumnAuto       = "change.column-auto"      // numbering by the database switched on or off
	ColumnCollation  = "change.column-collation" // text of the column is compared and sorted by other rules
	ColumnGenerated  = "change.column-generated" // an ordinary column became a computed one, or the reverse
	PrimaryKeyAdd    = "change.primary-key-add"
	PrimaryKeyDrop   = "change.primary-key-drop"
	PrimaryKeyChange = "change.primary-key-change"
	UniqueAdd        = "change.unique-add"
	UniqueDrop       = "change.unique-drop"
	CheckAdd         = "change.check-add"
	CheckDrop        = "change.check-drop"
	ForeignKeyAdd    = "change.foreign-key-add"
	ForeignKeyDrop   = "change.foreign-key-drop"
	ForeignKeyChange = "change.foreign-key-change" // the same columns and target, another ON DELETE or ON UPDATE
	IndexAdd         = "change.index-add"
	IndexDrop        = "change.index-drop"
	IndexChange      = "change.index-change"
)

// Change is one difference between the old schema and the new one.
type Change struct {
	Code  string
	Class Class
	Table string
	// Object is what the change is about inside the table: the name of the column, or of the index, or the
	// description of the key or constraint. Empty for a change of a whole table.
	Object string
	Old    string // the old definition in the notation of schema.Schema.String; empty when there was none
	New    string // the new definition; empty when there is none
	Reason string // why the change has its class
	// Rename is a hint, never acted on: for a removed column or table the name of the added one that has the
	// same definition, and the reverse. Set only when the pair is the only one of its kind.
	Rename string

	// The parts of the two schemas the change is about, for the packages that write scripts and reports.
	OldTable, NewTable   *schema.Table
	OldColumn, NewColumn *schema.Column
	OldKey, NewKey       *schema.Key // primary key or unique constraint
	OldFK, NewFK         *schema.ForeignKey
	OldCheck, NewCheck   *schema.Check
	OldIndex, NewIndex   *schema.Index
}

// String writes the change as one line: "data change.column-not-null Orders.Total: … -> …".
func (c *Change) String() string {
	where := c.Table
	if c.Object != "" {
		where += "." + c.Object
	}
	out := c.Class.String() + " " + c.Code + " " + where
	switch {
	case c.Old != "" && c.New != "":
		out += ": " + c.Old + " -> " + c.New
	case c.New != "":
		out += ": " + c.New
	case c.Old != "":
		out += ": " + c.Old
	}
	if c.Rename != "" {
		out += " (possibly renamed: " + c.Rename + ")"
	}
	return out
}

// Options says how to compare.
type Options struct {
	// Engine is the engine the comparison is for. Types are compared as that engine sees them. Empty means the
	// engine of the new schema or, when it has none, of the old one; when neither has one, the neutral
	// descriptions of types are compared.
	Engine schema.Engine
	// CheckByName takes a check constraint that has the same name in both schemas as unchanged, without
	// comparing the conditions. Use it when one side is read from a live MySQL or PostgreSQL database: those
	// engines store a condition rewritten, so the text of a script never matches it exactly.
	CheckByName bool
	// KeepCollation takes a column for which the new schema names no collation as keeping the collation it
	// has in the old one, and Result.New then carries that collation. Use it when the new schema is built in
	// code or comes from a source that does not know collations; without it an empty collation means the
	// default one, and the script sets it.
	KeepCollation bool
}

// Result is the outcome of a comparison.
type Result struct {
	Engine   schema.Engine // the engine the comparison was made for; may be empty
	Old, New *schema.Schema
	Changes  []*Change
	// Notes say what could not be carried over to the engine of the comparison (from schema.Resolve), first
	// for the old schema, then for the new one.
	Notes []string
}

// Class returns the highest class among the changes; Safe when there are none.
func (r *Result) Class() Class {
	top := Safe
	for _, c := range r.Changes {
		top = max(top, c.Class)
	}
	return top
}

// Count returns the number of changes of a class.
func (r *Result) Count(class Class) int {
	n := 0
	for _, c := range r.Changes {
		if c.Class == class {
			n++
		}
	}
	return n
}

// String writes the changes one per line, in the order of the result.
func (r *Result) String() string {
	var b strings.Builder
	for _, c := range r.Changes {
		b.WriteString(c.String() + "\n")
	}
	return b.String()
}

// Compare lists the changes that turn old into new. A nil schema is an empty one. The schemas are not changed;
// Result.Old and Result.New are copies with the types of the engine of the comparison.
func Compare(old, new *schema.Schema, opts Options) *Result {
	if old == nil {
		old = &schema.Schema{}
	}
	if new == nil {
		new = &schema.Schema{}
	}
	engine := opts.Engine
	if engine == "" {
		engine = new.Engine
	}
	if engine == "" {
		engine = old.Engine
	}
	res := &Result{Engine: engine}
	if engine != "" {
		var n1, n2 []string
		res.Old, n1 = schema.Resolve(old, engine)
		res.New, n2 = schema.Resolve(new, engine)
		for _, n := range n1 {
			res.Notes = append(res.Notes, "old schema: "+n)
		}
		for _, n := range n2 {
			res.Notes = append(res.Notes, "new schema: "+n)
		}
	} else {
		res.Old, res.New = old.Clone(), new.Clone()
	}
	c := &comparer{res: res, engine: engine, opts: opts}
	c.run()
	return res
}

type comparer struct {
	res    *Result
	engine schema.Engine
	opts   Options
}

func (c *comparer) add(ch *Change) *Change {
	c.res.Changes = append(c.res.Changes, ch)
	return ch
}

func (c *comparer) run() {
	old, new := c.res.Old, c.res.New
	var added, dropped []*Change
	for _, t := range new.Tables {
		o := old.Table(t.Name)
		if o == nil {
			added = append(added, c.add(&Change{Code: TableAdd, Class: Safe, Table: t.Name, NewTable: t,
				New: fmt.Sprintf("%d columns", len(t.Columns)), Reason: "a new table holds no data yet"}))
			continue
		}
		c.table(o, t)
	}
	for _, t := range old.Tables {
		if new.Table(t.Name) == nil {
			dropped = append(dropped, c.add(&Change{Code: TableDrop, Class: Destructive, Table: t.Name, OldTable: t,
				Old: fmt.Sprintf("%d columns", len(t.Columns)), Reason: "the rows of the table are lost"}))
		}
	}
	// możliwe przemianowanie tabeli: jedna znika, jedna dochodzi, te same kolumny
	if len(added) == 1 && len(dropped) == 1 && c.sameColumns(dropped[0].OldTable, added[0].NewTable) {
		added[0].Rename, dropped[0].Rename = dropped[0].Table, added[0].Table
	}
}

func (c *comparer) sameColumns(a, b *schema.Table) bool {
	if len(a.Columns) != len(b.Columns) {
		return false
	}
	for _, x := range a.Columns {
		y := b.Column(x.Name)
		if y == nil || !schema.SameType(c.engine, x.Type, y.Type) {
			return false
		}
	}
	return true
}

func (c *comparer) table(o, n *schema.Table) {
	base := func(code string, class Class, object, reason string) *Change {
		return c.add(&Change{Code: code, Class: class, Table: n.Name, Object: object, Reason: reason, OldTable: o, NewTable: n})
	}
	// kolumny
	var added, dropped []*Change
	for _, col := range n.Columns {
		if o.Column(col.Name) != nil {
			continue
		}
		class, reason := Safe, "existing rows get the default value or stay empty"
		if col.NotNull && col.Default == nil && !col.Auto && !col.Generated {
			class, reason = Data, "the column may not be empty and has no default, so the change fails when the table has rows"
		}
		ch := base(ColumnAdd, class, col.Name, reason)
		ch.NewColumn, ch.New = col, col.Describe()
		added = append(added, ch)
	}
	for _, col := range o.Columns {
		if n.Column(col.Name) != nil {
			continue
		}
		ch := base(ColumnDrop, Destructive, col.Name, "the values of the column are lost")
		ch.OldColumn, ch.Old = col, col.Describe()
		dropped = append(dropped, ch)
	}
	if len(added) == 1 && len(dropped) == 1 && schema.SameType(c.engine, added[0].NewColumn.Type, dropped[0].OldColumn.Type) {
		added[0].Rename, dropped[0].Rename = dropped[0].Object, added[0].Object
	}
	for _, nc := range n.Columns {
		oc := o.Column(nc.Name)
		if oc == nil {
			continue
		}
		column := func(code string, class Class, reason, was, is string) {
			ch := base(code, class, nc.Name, reason)
			ch.OldColumn, ch.NewColumn, ch.Old, ch.New = oc, nc, was, is
		}
		if oc.Generated != nc.Generated {
			if nc.Generated {
				column(ColumnGenerated, Destructive, "the stored values are replaced by computed ones", oc.Describe(), nc.Describe())
			} else {
				column(ColumnGenerated, Data, "the column is made again as an ordinary one and starts empty", oc.Describe(), nc.Describe())
			}
			continue
		}
		if !schema.SameType(c.engine, oc.Type, nc.Type) {
			class, reason := TypeChange(oc.Type, nc.Type)
			column(ColumnType, class, reason, typeText(oc.Type), typeText(nc.Type))
		}
		if oc.NotNull != nc.NotNull {
			if nc.NotNull {
				column(ColumnNotNull, Data, "the change fails when a row has no value in the column", "nullable", "not null")
			} else {
				column(ColumnNullable, Safe, "every value that was allowed is still allowed", "not null", "nullable")
			}
		}
		if !SameDefault(oc.Default, nc.Default) {
			column(ColumnDefault, Safe, "a default value concerns only new rows", describeDefault(oc.Default), describeDefault(nc.Default))
		}
		if c.opts.KeepCollation && nc.Collation == "" {
			nc.Collation = oc.Collation
		}
		if !strings.EqualFold(oc.Collation, nc.Collation) {
			name := func(s string) string {
				if s == "" {
					return "the default collation"
				}
				return s
			}
			column(ColumnCollation, Data, "text is compared and sorted by other rules: a unique rule may now fail, and indexes on the column are built again", name(oc.Collation), name(nc.Collation))
		}
		if oc.Auto != nc.Auto {
			if nc.Auto {
				column(ColumnAuto, Data, "the database starts numbering; numbers already in the column may collide with new ones", "not numbered", "numbered by the database")
			} else {
				column(ColumnAuto, Safe, "the values stay; new rows must bring their own", "numbered by the database", "not numbered")
			}
		}
	}
	// klucz główny
	switch {
	case o.PrimaryKey == nil && n.PrimaryKey != nil:
		ch := base(PrimaryKeyAdd, Data, "", "the change fails when two rows have the same key or a key column is empty")
		ch.NewKey, ch.New = n.PrimaryKey, "("+strings.Join(n.PrimaryKey.Columns, ", ")+")"
	case o.PrimaryKey != nil && n.PrimaryKey == nil:
		ch := base(PrimaryKeyDrop, Safe, "", "the rows stay; only the rule is removed")
		ch.OldKey, ch.Old = o.PrimaryKey, "("+strings.Join(o.PrimaryKey.Columns, ", ")+")"
	case o.PrimaryKey != nil && !schema.SameColumns(o.PrimaryKey.Columns, n.PrimaryKey.Columns):
		ch := base(PrimaryKeyChange, Data, "", "the change fails when two rows have the same new key or a key column is empty")
		ch.OldKey, ch.NewKey = o.PrimaryKey, n.PrimaryKey
		ch.Old, ch.New = "("+strings.Join(o.PrimaryKey.Columns, ", ")+")", "("+strings.Join(n.PrimaryKey.Columns, ", ")+")"
	}
	// unique: ograniczenie i zwykły indeks unikalny na tych samych kolumnach to dla porównania to samo
	oldU, newU := uniques(o), uniques(n)
	for _, u := range oldU {
		if findUnique(newU, u.columns) == nil {
			ch := base(UniqueDrop, Safe, "("+strings.Join(u.columns, ", ")+")", "the rows stay; only the rule is removed")
			ch.OldKey, ch.OldIndex, ch.Old = u.key, u.index, u.describe()
		}
	}
	for _, u := range newU {
		if findUnique(oldU, u.columns) == nil {
			ch := base(UniqueAdd, Data, "("+strings.Join(u.columns, ", ")+")", "the change fails when two rows have the same values")
			ch.NewKey, ch.NewIndex, ch.New = u.key, u.index, u.describe()
		}
	}
	// check
	usedOld := make([]bool, len(o.Checks))
	var newChecks []*schema.Check
	for _, nk := range n.Checks {
		found := false
		for i, ok := range o.Checks {
			if usedOld[i] {
				continue
			}
			if NormalizeExpr(ok.Expr) == NormalizeExpr(nk.Expr) ||
				c.opts.CheckByName && nk.Name != "" && schema.SameName(ok.Name, nk.Name) {
				usedOld[i], found = true, true
				break
			}
		}
		if !found {
			newChecks = append(newChecks, nk)
		}
	}
	for i, ok := range o.Checks {
		if !usedOld[i] {
			ch := base(CheckDrop, Safe, checkObject(ok), "the rows stay; only the rule is removed")
			ch.OldCheck, ch.Old = ok, ok.Describe()
		}
	}
	for _, nk := range newChecks {
		ch := base(CheckAdd, Data, checkObject(nk), "the change fails when a row does not meet the condition")
		ch.NewCheck, ch.New = nk, nk.Describe()
	}
	// klucze obce: te same kolumny i cel to ten sam klucz
	usedFK := make([]bool, len(o.ForeignKeys))
	var newFKs []*schema.ForeignKey
	for _, nf := range n.ForeignKeys {
		found := false
		for i, of := range o.ForeignKeys {
			if usedFK[i] || !schema.SameColumns(of.Columns, nf.Columns) || !schema.SameName(of.RefTable, nf.RefTable) ||
				!sameTarget(c.oldTarget(of), c.res.New.RefColumns(nf)) {
				continue
			}
			usedFK[i], found = true, true
			if action(of.OnDelete) != action(nf.OnDelete) || action(of.OnUpdate) != action(nf.OnUpdate) {
				ch := base(ForeignKeyChange, Data, fkObject(nf), "the key is dropped and made again, and the database checks every row again")
				ch.OldFK, ch.NewFK, ch.Old, ch.New = of, nf, of.Describe(), nf.Describe()
			}
			break
		}
		if !found {
			newFKs = append(newFKs, nf)
		}
	}
	for i, of := range o.ForeignKeys {
		if !usedFK[i] {
			ch := base(ForeignKeyDrop, Safe, fkObject(of), "the rows stay; only the rule is removed")
			ch.OldFK, ch.Old = of, of.Describe()
		}
	}
	for _, nf := range newFKs {
		ch := base(ForeignKeyAdd, Data, fkObject(nf), "the change fails when a row points to a record that does not exist")
		ch.NewFK, ch.New = nf, nf.Describe()
	}
	// indeksy (poza zwykłymi unikalnymi, które są wyżej): tożsamość to nazwa
	for _, ox := range o.Indexes {
		if plainUnique(ox) {
			continue
		}
		nx := n.Index(ox.Name)
		if nx == nil && c.engine == schema.MySQL && backsForeignKey(n, ox) {
			// MySQL sam zakłada indeks pod klucz obcy i nie pozwala go usunąć, póki klucz jest
			continue
		}
		if nx == nil || plainUnique(nx) {
			ch := base(IndexDrop, Safe, ox.Name, "an index holds no data of its own")
			ch.OldIndex, ch.Old = ox, ox.Describe()
		}
	}
	for _, nx := range n.Indexes {
		if plainUnique(nx) {
			continue
		}
		ox := o.Index(nx.Name)
		if ox != nil && plainUnique(ox) {
			ox = nil
		}
		class, reason := Safe, "an index holds no data of its own"
		if nx.Unique {
			class, reason = Data, "the change fails when two rows have the same values"
		}
		switch {
		case ox == nil:
			ch := base(IndexAdd, class, nx.Name, reason)
			ch.NewIndex, ch.New = nx, nx.Describe()
		case !sameIndex(ox, nx):
			if ox.Unique && nx.Unique && schema.SameColumns(ox.Columns, nx.Columns) && NormalizeExpr(ox.Expr) == NormalizeExpr(nx.Expr) && NormalizeExpr(ox.Extra) == NormalizeExpr(nx.Extra) {
				class, reason = Safe, "an index holds no data of its own"
			}
			ch := base(IndexChange, class, nx.Name, reason)
			ch.OldIndex, ch.NewIndex, ch.Old, ch.New = ox, nx, ox.Describe(), nx.Describe()
		}
	}
}

func typeText(t schema.Type) string {
	if t.Native != "" && t.Kind != schema.Other {
		return t.String() + " [" + t.Native + "]"
	}
	return t.String()
}

func describeDefault(d *schema.Default) string {
	if d == nil {
		return "no default"
	}
	return d.Describe()
}

func checkObject(k *schema.Check) string {
	if k.Name != "" {
		return k.Name
	}
	return "(" + k.Expr + ")"
}

func fkObject(f *schema.ForeignKey) string {
	return "(" + strings.Join(f.Columns, ", ") + ") -> " + f.RefTable
}

// action sprowadza akcję klucza obcego do postaci porównywalnej: brak akcji to „no action”.
func action(a string) string {
	a = strings.ToLower(strings.TrimSpace(a))
	if a == "no action" {
		return ""
	}
	return a
}

// unique to jednoznaczność na liście kolumn: ograniczenie albo zwykły indeks unikalny.
type unique struct {
	columns []string
	key     *schema.Key
	index   *schema.Index
}

func (u unique) describe() string {
	if u.key != nil {
		return u.key.Describe()
	}
	return "index " + u.index.Describe()
}

// plainUnique: indeks unikalny na samych kolumnach, bez warunku; znaczy to samo co ograniczenie unique.
func plainUnique(x *schema.Index) bool {
	return x.Unique && x.Expr == "" && x.Extra == "" && len(x.Columns) > 0
}

func uniques(t *schema.Table) []unique {
	var out []unique
	for _, k := range t.Uniques {
		if findUnique(out, k.Columns) == nil {
			out = append(out, unique{columns: k.Columns, key: k})
		}
	}
	for _, x := range t.Indexes {
		if plainUnique(x) && findUnique(out, x.Columns) == nil {
			out = append(out, unique{columns: x.Columns, index: x})
		}
	}
	return out
}

func findUnique(list []unique, columns []string) *unique {
	for i := range list {
		if schema.SameColumns(list[i].columns, columns) {
			return &list[i]
		}
	}
	return nil
}

func sameIndex(a, b *schema.Index) bool {
	return a.Unique == b.Unique && schema.SameColumns(a.Columns, b.Columns) && strings.EqualFold(a.Using, b.Using) &&
		NormalizeExpr(a.Expr) == NormalizeExpr(b.Expr) && NormalizeExpr(a.Extra) == NormalizeExpr(b.Extra)
}

// SameDefault reports whether two default values are the same: the same kind and, for a number, the same
// number ("1.0" and "1"); for an expression the same text after NormalizeExpr. The moment of the insert is one
// value however the engine spells it.
func SameDefault(a, b *schema.Default) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	if a.Kind != b.Kind {
		return false
	}
	switch a.Kind {
	case schema.DefaultNow, schema.DefaultToday, schema.DefaultTime:
		return true
	case schema.DefaultNumber:
		return number(a.Text) == number(b.Text)
	case schema.DefaultExpression:
		return NormalizeExpr(a.Text) == NormalizeExpr(b.Text)
	case schema.DefaultBool:
		return strings.EqualFold(a.Text, b.Text)
	}
	return a.Text == b.Text
}

// number sprowadza zapis liczby do postaci porównywalnej: bez plusa, zer wiodących i zer po przecinku.
func number(s string) string {
	s = strings.TrimSpace(s)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimLeft(s, "+-")
	whole, frac, _ := strings.Cut(s, ".")
	whole = strings.TrimLeft(whole, "0")
	frac = strings.TrimRight(frac, "0")
	if whole == "" {
		whole = "0"
	}
	out := whole
	if frac != "" {
		out += "." + frac
	}
	if neg && out != "0" {
		out = "-" + out
	}
	return out
}

// NormalizeExpr brings the text of a condition or expression to the form in which two spellings of one
// expression are most likely equal: lower case outside quoted text, no spaces, no parentheses, no quotes around
// names, no PostgreSQL casts. It is a way to recognise the same text, not to understand it: two conditions
// that differ only in how they are grouped compare as equal.
func NormalizeExpr(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '\'':
			j := i + 1
			for j < len(s) {
				if s[j] == '\'' {
					if j+1 < len(s) && s[j+1] == '\'' {
						j += 2
						continue
					}
					break
				}
				j++
			}
			b.WriteString(s[i:min(j+1, len(s))])
			i = j
		case c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' || c == '(' || c == ')' || c == '"' || c == '`' || c == '[' || c == ']':
		case c == ':' && i+1 < len(s) && s[i+1] == ':':
			// rzutowanie: nazwa typu do pierwszego znaku, który do niej nie należy
			j := i + 2
			for j < len(s) && (isWord(s[j]) || s[j] == ' ' && j+1 < len(s) && isWord(s[j+1]) && castWord(s[j+1:])) {
				j++
			}
			if j < len(s) && s[j] == '(' { // (10,2)
				k := j + 1
				for k < len(s) && (s[k] >= '0' && s[k] <= '9' || s[k] == ',' || s[k] == ' ') {
					k++
				}
				if k < len(s) && s[k] == ')' {
					j = k + 1
				}
			}
			i = j - 1
		case c == '_' && (i == 0 || !isWord(s[i-1])) && introducer(s[i:]) > 0:
			// MySQL oddaje napisy z nazwą zestawu znaków: _utf8mb4'x'
			i += introducer(s[i:]) - 1
		case c == '~' && i+1 < len(s) && s[i+1] == '~':
			// PostgreSQL oddaje like jako ~~
			b.WriteString("like")
			i++
		case c == '!' && strings.HasPrefix(s[i:], "!~~"):
			b.WriteString("notlike")
			i += 2
		case c == '=' && loose(s, i+1, "anyarray") > 0:
			// PostgreSQL oddaje in (...) jako = ANY (ARRAY[...])
			b.WriteString("in")
			i = loose(s, i+1, "anyarray") - 1
		case c == '<' && strings.HasPrefix(s[i:], "<>") && loose(s, i+2, "allarray") > 0:
			b.WriteString("notin")
			i = loose(s, i+2, "allarray") - 1
		case c >= 'A' && c <= 'Z':
			b.WriteByte(c + 'a' - 'A')
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

// introducer: długość nazwy zestawu znaków stojącej tuż przed napisem (_utf8mb4'…'), zero, gdy to nie ona.
func introducer(s string) int {
	j := 1
	for j < len(s) && isWord(s[j]) {
		j++
	}
	if j > 1 && j < len(s) && s[j] == '\'' {
		return j
	}
	return 0
}

// loose: indeks za słowem word czytanym od i z pominięciem odstępów i nawiasów; zero, gdy go tam nie ma.
func loose(s string, i int, word string) int {
	k := 0
	for i < len(s) && k < len(word) {
		c := s[i]
		switch {
		case c == ' ' || c == '(' || c == '[':
		case c|0x20 == word[k]:
			k++
		default:
			return 0
		}
		i++
	}
	if k < len(word) {
		return 0
	}
	return i
}

func isWord(c byte) bool {
	return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= 0x80
}

// castWord: drugie i dalsze słowa nazw typów PostgreSQL (character varying, timestamp without time zone).
func castWord(s string) bool {
	for _, w := range []string{"varying", "precision", "without", "with", "time", "zone"} {
		if len(s) >= len(w) && strings.EqualFold(s[:len(w)], w) && (len(s) == len(w) || !isWord(s[len(w)])) {
			return true
		}
	}
	return false
}

// backsForeignKey: indeks nieunikalny na dokładnie tych kolumnach, na których tabela ma klucz obcy.
func backsForeignKey(t *schema.Table, x *schema.Index) bool {
	if x.Unique || x.Expr != "" {
		return false
	}
	for _, f := range t.ForeignKeys {
		if schema.SameColumns(f.Columns, x.Columns) {
			return true
		}
	}
	return false
}

// oldTarget: cel starego klucza obcego. Klucz bez kolumn wskazuje klucz główny tabeli, a po zmianie będzie
// to klucz główny z nowego schematu (tabela powstaje, dostaje klucz albo zmienia go), więc liczy się tamten.
// Stary schemat rozstrzyga tylko wtedy, gdy nowy tej tabeli nie ma.
func (c *comparer) oldTarget(f *schema.ForeignKey) []string {
	if len(f.RefColumns) == 0 && c.res.New.Table(f.RefTable) != nil {
		return c.res.New.RefColumns(f)
	}
	return c.res.Old.RefColumns(f)
}

// sameTarget: te same kolumny celu klucza obcego. Klucz, który kolumn nie podaje i wskazuje na tabelę spoza
// schematu albo bez klucza głównego, nie mówi, na co wskazuje: wtedy rozstrzygają kolumny i tabela.
func sameTarget(a, b []string) bool {
	return len(a) == 0 || len(b) == 0 || schema.SameColumns(a, b)
}
