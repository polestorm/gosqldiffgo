// Package sqlread reads a database script written for SQLite, MySQL or PostgreSQL (CREATE TABLE, CREATE INDEX,
// ALTER TABLE, as a person writes them and as sqlite3 .dump, mysqldump and pg_dump write them) into a
// schema.Schema.
//
// The reader does not execute anything and does not read all of SQL: it takes what the model holds and says in
// Result.Notes what it skipped (views, triggers, functions, data) or could not apply.
package sqlread

import (
	"fmt"
	"sort"
	"strings"

	"github.com/polestorm/gosqldiffgo/schema"
)

// Error codes of package sqlread.
const (
	ErrTooLarge = "sqlread.too-large" // the script is longer than Options.MaxBytes
	ErrSyntax   = "sqlread.syntax"    // a CREATE TABLE statement the reader cannot follow
	ErrLimit    = "sqlread.limit"     // more tables, or more columns in a table, than the limits allow
	ErrEngine   = "sqlread.engine"    // Options.Engine is not one of schema.Engines
)

// Codes of notes.
const (
	NoteSkipped     = "note.skipped"     // a statement or object outside the model, left out
	NoteData        = "note.data"        // statements that carry data; never executed
	NoteUnsupported = "note.unsupported" // a statement that changes the schema in a way the reader does not apply
	NoteAssumed     = "note.assumed"     // the reader had to assume something (the engine)
	NoteDuplicate   = "note.duplicate"   // something defined twice; the first stays
	NoteInvalid     = "note.invalid"     // the script describes a schema that is not consistent
)

// Error is a failure to read a script.
type Error struct {
	Code    string
	Line    int
	Message string
}

// Error returns the code, the line and the message.
func (e *Error) Error() string {
	if e.Line > 0 {
		return fmt.Sprintf("%s: line %d: %s", e.Code, e.Line, e.Message)
	}
	return e.Code + ": " + e.Message
}

// Note says what the reader skipped, assumed or could not apply. A warning means that the schema read may
// differ from the one the script builds.
type Note struct {
	Code    string
	Warning bool
	Line    int // 0 when the note is about the whole script
	Table   string
	Column  string
	Text    string
}

// Options says how to read. The zero value detects the engine and uses the default limits.
type Options struct {
	Engine     schema.Engine // the engine the script is for; empty to detect it
	MaxBytes   int           // the longest script; 0 means 64 MiB
	MaxTables  int           // 0 means 10000
	MaxColumns int           // per table; 0 means 4096
}

// Result is what a script gave.
type Result struct {
	Schema *schema.Schema
	Notes  []Note
	// Data counts the statements that carry data (INSERT, COPY, UPDATE, DELETE); they are not executed.
	Data int
}

// Warnings returns the notes that are warnings.
func (r *Result) Warnings() []Note {
	var out []Note
	for _, n := range r.Notes {
		if n.Warning {
			out = append(out, n)
		}
	}
	return out
}

type reader struct {
	src     string
	engine  schema.Engine
	opts    Options
	res     *Result
	tables  []*schema.Table
	byName  map[string]*schema.Table
	lines   map[*schema.Table]int
	child   map[*schema.Table]string // tabela dziedzicząca albo partycja: powód
	indexes []pendingIndex
	skipped map[string]int
	gone    map[string]bool // tabele pominięte (partycje, dziedziczące)
	toks    []token
	i       int
	err     *Error
}

type pendingIndex struct {
	table string
	index *schema.Index
	line  int
}

// Read reads a script.
func Read(src []byte, opts Options) (*Result, error) {
	if opts.MaxBytes <= 0 {
		opts.MaxBytes = 64 << 20
	}
	if opts.MaxTables <= 0 {
		opts.MaxTables = 10000
	}
	if opts.MaxColumns <= 0 {
		opts.MaxColumns = 4096
	}
	if len(src) > opts.MaxBytes {
		return nil, &Error{ErrTooLarge, 0, fmt.Sprintf("the script has %d bytes; the limit is %d", len(src), opts.MaxBytes)}
	}
	res := &Result{}
	r := &reader{src: strings.TrimPrefix(string(src), "\uFEFF"), opts: opts, res: res, byName: map[string]*schema.Table{},
		lines: map[*schema.Table]int{}, child: map[*schema.Table]string{}, skipped: map[string]int{}, gone: map[string]bool{}}
	switch {
	case opts.Engine != "":
		e, ok := schema.ParseEngine(string(opts.Engine))
		if !ok {
			return nil, &Error{ErrEngine, 0, fmt.Sprintf("unknown engine %q", string(opts.Engine))}
		}
		r.engine = e
	default:
		r.engine = Detect(src)
		if r.engine == "" {
			r.engine = schema.SQLite
			r.note(NoteAssumed, true, 0, "", "", "the engine is not given and nothing in the script tells it; the script is read as sqlite")
		}
	}
	sc := newScanner(r.src, r.engine)
	for {
		st, ok := sc.statement()
		if !ok {
			break
		}
		r.toks, r.i = st, 0
		r.statement()
		if r.err != nil {
			return nil, r.err
		}
	}
	r.finish()
	if r.err != nil {
		return nil, r.err
	}
	return res, nil
}

func (r *reader) note(code string, warning bool, line int, table, column, format string, args ...any) {
	r.res.Notes = append(r.res.Notes, Note{code, warning, line, table, column, fmt.Sprintf(format, args...)})
}

func (r *reader) fail(code string, line int, format string, args ...any) {
	if r.err == nil {
		r.err = &Error{code, line, fmt.Sprintf(format, args...)}
	}
}

func (r *reader) tok() token {
	if r.i < len(r.toks) {
		return r.toks[r.i]
	}
	return token{}
}
func (r *reader) peek(k int) token {
	if r.i+k < len(r.toks) {
		return r.toks[r.i+k]
	}
	return token{}
}
func (r *reader) w(word string) bool { return r.tok().is(word) }
func (r *reader) p(sign string) bool { return r.tok().sign(sign) }
func (r *reader) eat(words ...string) bool {
	for k, word := range words {
		if !r.peek(k).is(word) {
			return false
		}
	}
	r.i += len(words)
	return true
}

// text zwraca kawałek źródła od tokenu from do tokenu to (bez niego), z odstępami ściśniętymi do jednej spacji.
func (r *reader) text(toks []token) string {
	if len(toks) == 0 {
		return ""
	}
	from, to := toks[0].pos, toks[len(toks)-1].end
	if from < 0 || to > len(r.src) || from >= to {
		return "" // znacznik końca polecenia nie ma tekstu
	}
	return squeeze(r.src[from:to])
}

// squeeze zamienia ciągi odstępów poza napisami na jedną spację.
func squeeze(s string) string {
	var b strings.Builder
	quote := byte(0)
	space := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if quote != 0 {
			b.WriteByte(c)
			if c == quote {
				quote = 0
			}
			continue
		}
		if c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' {
			space = b.Len() > 0
			continue
		}
		if space {
			b.WriteByte(' ')
			space = false
		}
		if c == '\'' || c == '"' || c == '`' {
			quote = c
		}
		b.WriteByte(c)
	}
	return b.String()
}

// ident zwraca nazwę z tokenu: PostgreSQL sprowadza nazwę bez cudzysłowu do małych liter.
func (r *reader) ident(t token) string {
	if t.kind == 'w' && r.engine == schema.PostgreSQL {
		return strings.ToLower(t.text)
	}
	return t.text
}

// name czyta nazwę, także z przedrostkiem schematu albo bazy (public.album); zwraca ostatni człon.
func (r *reader) name() (string, bool) {
	t := r.tok()
	if t.kind != 'w' && t.kind != 'q' {
		return "", false
	}
	r.i++
	for r.p(".") && (r.peek(1).kind == 'w' || r.peek(1).kind == 'q') {
		t = r.peek(1)
		r.i += 2
	}
	return r.ident(t), true
}

// group pomija nawias z całą zawartością i zwraca tokeny ze środka; ok mówi, czy nawias się zamknął.
func (r *reader) group() (inside []token, ok bool) {
	if !r.p("(") {
		return nil, false
	}
	depth, start := 0, r.i+1
	for ; r.i < len(r.toks); r.i++ {
		if r.p("(") {
			depth++
		} else if r.p(")") {
			depth--
			if depth == 0 {
				r.i++
				return r.toks[start : r.i-1], true
			}
		}
	}
	return r.toks[start:], false
}

// split dzieli tokeny na części rozdzielone przecinkami poza nawiasami.
func split(body []token) [][]token {
	var parts [][]token
	depth, start := 0, 0
	for i, tk := range body {
		if tk.kind != 'p' {
			continue
		}
		switch tk.text {
		case "(":
			depth++
		case ")":
			depth--
		case ",":
			if depth == 0 {
				parts = append(parts, body[start:i])
				start = i + 1
			}
		}
	}
	return append(parts, body[start:])
}

// columnList czyta listę nazw kolumn z nawiasu; plain mówi, czy to same nazwy (co najwyżej z ASC), bez
// długości przedrostka, kierunku malejącego, klasy operatorów i wyrażeń.
func (r *reader) columnList(body []token) (names []string, plain bool) {
	plain = true
	for _, part := range split(body) {
		if len(part) == 0 {
			plain = false
			continue
		}
		if part[0].kind != 'w' && part[0].kind != 'q' {
			plain = false
			continue
		}
		names = append(names, r.ident(part[0]))
		if len(part) == 2 && part[1].is("asc") {
			continue
		}
		if len(part) > 1 {
			plain = false
		}
	}
	return names, plain && len(names) > 0
}

func (r *reader) statement() {
	first := r.tok()
	line := first.line
	switch {
	case r.w("insert"), r.w("replace"), r.w("copy"), r.w("update"), r.w("delete"):
		r.res.Data++
	case r.w("create"):
		r.i++
		temporary := false
		for r.w("temp") || r.w("temporary") || r.w("unlogged") || r.w("global") || r.w("local") || r.w("or") || r.w("replace") ||
			r.w("virtual") || r.w("definer") || r.p("=") || r.w("algorithm") || r.w("sql") || r.w("security") {
			temporary = temporary || r.w("temp") || r.w("temporary")
			if r.w("definer") || r.w("algorithm") || r.w("security") {
				// definer = `user`@`host`, algorithm = merge, sql security definer (MySQL)
				r.i++
				for r.i < len(r.toks) && !r.w("view") && !r.w("trigger") && !r.w("function") && !r.w("procedure") && !r.w("event") && !r.w("sql") {
					r.i++
				}
				continue
			}
			r.i++
		}
		switch {
		case r.w("table") && temporary:
			r.skipped["create temporary table"]++
		case r.w("table"):
			r.i++
			r.eat("if", "not", "exists")
			r.createTable(line)
		case r.w("index"), r.w("unique") && r.peek(1).is("index"),
			(r.w("fulltext") || r.w("spatial")) && r.peek(1).is("index"):
			r.createIndex(line)
		case r.w("database"), r.w("schema"), r.w("extension"):
			r.skipped["create "+strings.ToLower(r.tok().text)]++
		default:
			r.object(line)
		}
	case r.w("alter"):
		r.i++
		if r.w("table") {
			r.i++
			r.eat("if", "exists")
			r.eat("only")
			r.alterTable(line)
		} else {
			r.skipped["alter "+strings.ToLower(r.tok().text)]++
		}
	case r.w("drop"):
		r.i++
		if r.w("table") {
			r.i++
			r.eat("if", "exists")
			for {
				name, ok := r.name()
				if !ok {
					break
				}
				r.dropTable(name)
				if !r.p(",") {
					break
				}
				r.i++
			}
		} else {
			r.skipped["drop "+strings.ToLower(r.tok().text)]++
		}
	default:
		word := "statement"
		if first.kind == 'w' {
			word = strings.ToLower(first.text)
		}
		r.skipped[word]++
	}
}

// object zapisuje pominięty obiekt (widok, wyzwalacz, funkcja, …); wyzwalacz SQLite zostaje przy tabeli.
func (r *reader) object(line int) {
	kind := strings.ToLower(r.tok().text)
	if r.tok().kind != 'w' {
		r.skipped["create statement"]++
		return
	}
	if r.eat("materialized", "view") {
		kind = "materialized view"
	} else if r.eat("constraint", "trigger") {
		kind = "trigger"
	} else {
		r.i++
	}
	r.eat("if", "not", "exists")
	name, ok := r.name()
	if !ok {
		r.skipped["create "+kind]++
		return
	}
	r.res.schema0().Skipped = append(r.res.schema0().Skipped, schema.Skipped{Kind: kind, Name: name})
	if kind == "trigger" && r.engine == schema.SQLite {
		for r.i < len(r.toks) && !r.w("on") {
			r.i++
		}
		r.i++
		if table, ok := r.name(); ok {
			if t := r.byName[schema.Fold(table)]; t != nil {
				t.Attached = append(t.Attached, &schema.Attached{Kind: "trigger", Name: name,
					SQL: strings.TrimSpace(r.src[r.toks[0].pos:r.toks[len(r.toks)-1].end])})
			}
		}
	}
	_ = line
}

// schema0 zwraca schemat wyniku, zakładając go przy pierwszym użyciu.
func (res *Result) schema0() *schema.Schema {
	if res.Schema == nil {
		res.Schema = &schema.Schema{}
	}
	return res.Schema
}

func (r *reader) dropTable(name string) {
	t := r.byName[schema.Fold(name)]
	if t == nil {
		return
	}
	delete(r.byName, schema.Fold(name))
	for i, x := range r.tables {
		if x == t {
			r.tables = append(r.tables[:i], r.tables[i+1:]...)
			break
		}
	}
}

func (r *reader) createTable(line int) {
	name, ok := r.name()
	if !ok {
		r.fail(ErrSyntax, line, "create table without a table name")
		return
	}
	if r.byName[schema.Fold(name)] != nil {
		r.note(NoteDuplicate, true, line, name, "", "the table is created twice; the first one stays")
		return
	}
	t := &schema.Table{Name: name}
	if !r.p("(") {
		// create table … as select, partition of, like: bez własnej listy kolumn
		reason := "it is made from another table or a query"
		if r.w("partition") {
			reason = "it is a partition"
		}
		r.note(NoteSkipped, true, line, name, "", "the table is skipped: %s", reason)
		r.res.schema0().Skipped = append(r.res.schema0().Skipped, schema.Skipped{Kind: "table", Name: name})
		return
	}
	body, closed := r.group()
	if !closed {
		r.fail(ErrSyntax, line, "create table %s: the list of columns is not closed", name)
		return
	}
	if len(r.tables) >= r.opts.MaxTables {
		r.fail(ErrLimit, line, "more than %d tables", r.opts.MaxTables)
		return
	}
	r.tables = append(r.tables, t)
	r.byName[schema.Fold(name)] = t
	r.lines[t] = line
	tail := r.toks[r.i:]
	for _, part := range split(body) {
		if len(part) == 0 {
			r.fail(ErrSyntax, line, "create table %s: an empty item in the list of columns", name)
			return
		}
		sub := &reader{src: r.src, engine: r.engine, opts: r.opts, res: r.res, byName: r.byName, toks: part, skipped: r.skipped}
		if !sub.tableConstraint(t) {
			sub.column(t)
		}
		r.indexes = append(r.indexes, sub.indexes...)
		if sub.err != nil {
			r.err = sub.err
			return
		}
		if len(t.Columns) > r.opts.MaxColumns {
			r.fail(ErrLimit, line, "table %s has more than %d columns", name, r.opts.MaxColumns)
			return
		}
	}
	r.tableTail(t, tail)
}

// tableTail czyta to, co stoi po nawiasie create table.
func (r *reader) tableTail(t *schema.Table, tail []token) {
	if len(tail) == 0 {
		return
	}
	for _, tk := range tail {
		if tk.is("inherits") {
			r.child[t] = "it inherits its columns from another table"
		}
	}
	switch r.engine {
	case schema.SQLite:
		t.Options = r.text(tail)
	case schema.MySQL:
		// AUTO_INCREMENT=n to stan danych, nie schemat
		var keep []string
		words := strings.Fields(r.text(tail))
		for _, w := range words {
			if hasFoldPrefix(w, "auto_increment=") {
				continue
			}
			keep = append(keep, w)
		}
		t.Options = strings.Join(keep, " ")
		if len(keep) > 0 {
			r.skipped["table options (engine, charset, …; kept, not compared)"]++
		}
	default:
		t.Options = r.text(tail)
		r.skipped["table options (kept, not compared)"]++
	}
}

// tableConstraint czyta ograniczenie tabeli; false znaczy, że to kolumna.
func (r *reader) tableConstraint(t *schema.Table) bool {
	line := r.tok().line
	named := ""
	save := r.i
	if r.w("constraint") {
		r.i++
		if !r.w("primary") && !r.w("unique") && !r.w("foreign") && !r.w("check") {
			named, _ = r.name()
		}
	}
	switch {
	case r.w("unique"):
		at := r.i
		r.i++
		if r.w("key") || r.w("index") {
			r.i++
		}
		if !r.p("(") {
			n, ok := r.name()
			if !ok || !r.p("(") {
				// kolumna o nazwie unique? nie: to nie jest ograniczenie tabeli
				r.i = save
				_ = at
				return false
			}
			if named == "" {
				named = n
			}
		}
		for r.w("using") {
			r.i += 2
		}
		body, _ := r.group()
		cols, plain := r.columnList(body)
		if len(cols) == 0 {
			return true
		}
		if !plain {
			// unique z długością przedrostka albo wyrażeniem: zapisujemy jako indeks unikalny
			r.indexes = append(r.indexes, pendingIndex{t.Name, &schema.Index{Name: named, Unique: true, Expr: "(" + r.text(body) + ")"}, line})
			return true
		}
		t.Uniques = append(t.Uniques, &schema.Key{Name: named, Columns: cols})
	case r.eat("primary", "key"):
		for r.w("using") {
			r.i += 2
		}
		body, _ := r.group()
		cols, _ := r.columnList(body)
		if t.PrimaryKey != nil {
			r.note(NoteDuplicate, true, line, t.Name, "", "a second primary key is skipped")
		} else if len(cols) > 0 {
			t.PrimaryKey = &schema.Key{Name: named, Columns: cols}
		}
	case r.eat("foreign", "key"):
		if !r.p("(") {
			n, _ := r.name()
			if named == "" {
				named = n
			}
		}
		body, _ := r.group()
		cols, _ := r.columnList(body)
		r.foreign(t, named, cols)
	case r.w("check"):
		r.i++
		body, _ := r.group()
		t.Checks = append(t.Checks, &schema.Check{Name: named, Expr: r.text(body)})
	case r.engine == schema.MySQL && (r.w("key") || r.w("index") || r.w("fulltext") || r.w("spatial")) &&
		(r.peek(1).kind == 'q' || r.peek(1).kind == 'w' || r.peek(1).sign("(")):
		// indeks MySQL w środku create table: key nazwa (kolumny)
		x := &schema.Index{}
		if r.w("fulltext") || r.w("spatial") {
			x.Using = strings.ToLower(r.tok().text)
			r.i++
			if r.w("key") || r.w("index") {
				r.i++
			}
		} else {
			r.i++
		}
		if !r.p("(") && !r.w("using") {
			x.Name, _ = r.name()
		}
		if r.eat("using") {
			x.Using = usingName(r.tok().text)
			r.i++
		}
		body, _ := r.group()
		r.indexBody(x, body)
		if r.eat("using") {
			x.Using = usingName(r.tok().text)
			r.i++
		}
		if x.Name == "" && len(x.Columns) > 0 {
			x.Name = x.Columns[0] // tak nazywa indeks bez nazwy MySQL
		}
		if x.Name != "" {
			r.indexes = append(r.indexes, pendingIndex{t.Name, x, line})
		}
	case r.w("exclude"), r.w("like"), r.w("period"):
		r.note(NoteSkipped, true, line, t.Name, "", "%s in the list of columns is skipped", strings.ToLower(r.tok().text))
	default:
		r.i = save
		return false
	}
	return true
}

func usingName(method string) string {
	m := strings.ToLower(method)
	if m == "btree" {
		return ""
	}
	return m
}

// indexBody ustawia kolumny indeksu albo, gdy lista nie jest zwykłą listą nazw, jej zapis.
func (r *reader) indexBody(x *schema.Index, body []token) {
	cols, plain := r.columnList(body)
	if plain {
		x.Columns = cols
	} else {
		x.Expr = "(" + r.text(body) + ")"
	}
}

func (r *reader) foreign(t *schema.Table, name string, cols []string) {
	if !r.eat("references") {
		return
	}
	target, _ := r.name()
	var refCols []string
	if r.p("(") {
		body, _ := r.group()
		refCols, _ = r.columnList(body)
	}
	f := &schema.ForeignKey{Name: name, Columns: cols, RefTable: target, RefColumns: refCols}
	f.OnDelete, f.OnUpdate = r.actions()
	if len(cols) > 0 && target != "" {
		t.ForeignKeys = append(t.ForeignKeys, f)
	}
}

// actions czyta on delete …, on update …, match, deferrable.
func (r *reader) actions() (onDelete, onUpdate string) {
	for {
		switch {
		case r.peek(0).is("on") && (r.peek(1).is("delete") || r.peek(1).is("update")):
			deleting := r.peek(1).is("delete")
			r.i += 2
			action := ""
			switch {
			case r.eat("cascade"):
				action = "cascade"
			case r.eat("restrict"):
				action = "restrict"
			case r.eat("set", "null"):
				action = "set null"
			case r.eat("set", "default"):
				action = "set default"
			case r.eat("no", "action"):
			default:
				return
			}
			if r.p("(") { // set null (kolumny) w PostgreSQL 15
				r.group()
			}
			if deleting {
				onDelete = action
			} else {
				onUpdate = action
			}
		case r.eat("match"):
			r.i++
		case r.eat("not", "deferrable"), r.eat("deferrable"), r.eat("initially", "deferred"), r.eat("initially", "immediate"),
			r.eat("not", "valid"), r.eat("enforced"), r.eat("not", "enforced"):
		default:
			return
		}
	}
}

// typeTail: słowa, z których może składać się nazwa typu po pierwszym (MySQL, PostgreSQL).
var typeTail = map[string]bool{"varying": true, "precision": true, "unsigned": true, "signed": true, "zerofill": true,
	"with": true, "without": true, "time": true, "zone": true, "local": true, "large": true, "object": true}

// columnWord mówi, czy słowo zaczyna ograniczenie kolumny, a nie należy do typu.
func columnWord(word string) bool {
	switch strings.ToLower(word) {
	case "not", "null", "primary", "unique", "default", "references", "check", "constraint", "collate", "generated",
		"autoincrement", "auto_increment", "comment", "key", "as", "on", "character", "charset", "visible", "invisible",
		"column_format", "storage", "srid", "stored", "virtual":
		return true
	}
	return false
}

func (r *reader) column(t *schema.Table) {
	line := r.tok().line
	first := r.tok()
	if first.kind != 'w' && first.kind != 'q' {
		r.fail(ErrSyntax, line, "create table %s: a column definition must start with a name, not with %q", t.Name, first.text)
		return
	}
	r.i++
	name := r.ident(first)
	if t.Column(name) != nil {
		r.note(NoteDuplicate, true, line, t.Name, name, "the column is declared twice; the first one stays")
		return
	}
	c := &schema.Column{Name: name}
	t.Columns = append(t.Columns, c)
	// typ
	start := r.i
	words := 0
	if r.engine == schema.SQLite {
		for r.tok().kind == 'w' && !columnWord(r.tok().text) || r.tok().kind == 'q' && words == 0 {
			r.i++
			words++
		}
	} else {
		if (r.tok().kind == 'w' && !columnWord(r.tok().text) || r.tok().kind == 'q') || r.w("character") && r.peek(1).is("varying") || r.w("character") && !r.peek(1).is("set") {
			r.i++
			words++
			for r.p(".") && (r.peek(1).kind == 'w' || r.peek(1).kind == 'q') { // typ z nazwą schematu
				start = r.i + 1
				r.i += 2
			}
			for r.tok().kind == 'w' && typeTail[strings.ToLower(r.tok().text)] {
				r.i++
			}
		}
	}
	if r.p("(") {
		r.group()
	}
	for r.tok().kind == 'w' && typeTail[strings.ToLower(r.tok().text)] && r.engine != schema.SQLite {
		r.i++
	}
	for r.p("[") && r.engine == schema.PostgreSQL { // tablica PostgreSQL
		for r.i < len(r.toks) && !r.p("]") {
			r.i++
		}
		if r.i < len(r.toks) {
			r.i++
		}
	}
	if r.i > len(r.toks) {
		r.i = len(r.toks)
	}
	typeText := r.text(r.toks[start:r.i])
	if r.engine == schema.PostgreSQL && strings.HasPrefix(typeText, `"`) {
		typeText = strings.Trim(typeText, `"`)
	}
	c.Type = schema.ParseNative(r.engine, typeText)
	switch strings.ToLower(strings.TrimSpace(strings.Split(typeText+" ", " ")[0])) {
	case "serial", "bigserial", "smallserial", "serial4", "serial8", "serial2":
		c.Auto = true
		if r.engine == schema.PostgreSQL {
			c.AutoNative = "serial"
			c.NotNull = true
		}
	}
	var extra []string
	named := ""
	for r.i < len(r.toks) {
		at := r.i
		switch {
		case r.eat("constraint"):
			named, _ = r.name()
			continue
		case r.eat("not", "null"):
			c.NotNull = true
		case r.eat("null"):
		case r.eat("primary", "key"):
			r.eat("asc")
			r.eat("desc")
			if r.eat("on", "conflict") {
				r.i++
			}
			if t.PrimaryKey != nil {
				r.note(NoteDuplicate, true, line, t.Name, name, "a second primary key is skipped")
			} else {
				t.PrimaryKey = &schema.Key{Name: named, Columns: []string{name}}
			}
		case r.eat("autoincrement"):
			c.Auto, c.AutoNative = true, "autoincrement"
		case r.eat("auto_increment"):
			c.Auto = true
		case r.eat("unique"):
			r.eat("key")
			if r.eat("on", "conflict") {
				r.i++
			}
			t.Uniques = append(t.Uniques, &schema.Key{Name: named, Columns: []string{name}})
		case r.eat("key"):
			if t.PrimaryKey == nil {
				t.PrimaryKey = &schema.Key{Name: named, Columns: []string{name}}
			}
		case r.eat("default"):
			r.defaultValue(c)
		case r.w("references"):
			r.foreign(t, named, []string{name})
		case r.w("generated") || r.w("as") && r.peek(1).sign("("):
			r.eat("generated")
			always := r.eat("always")
			r.eat("by", "default")
			r.eat("as")
			if r.eat("identity") {
				c.Auto = true
				if always {
					c.AutoNative = "always"
				}
				if r.p("(") {
					r.group()
				}
			} else {
				r.group()
				if !r.eat("stored") {
					r.eat("virtual")
				}
				c.Generated = true
				extra = append(extra, r.text(r.toks[at:r.i]))
			}
		case r.eat("check"):
			body, _ := r.group()
			t.Checks = append(t.Checks, &schema.Check{Name: named, Expr: r.text(body)})
		case r.eat("collate"):
			if r.i < len(r.toks) {
				c.Collation = r.tok().text
				r.i++
				for r.i+1 < len(r.toks) && r.p(".") { // nazwa ze schematem: pg_catalog."C"
					c.Collation = r.toks[r.i+1].text
					r.i += 2
				}
			}
		case r.eat("comment"), r.eat("character", "set"), r.eat("charset"), r.eat("column_format"),
			r.eat("storage"), r.eat("srid"):
			r.i++
			extra = append(extra, r.text(r.toks[at:min(r.i, len(r.toks))]))
		case r.eat("on", "conflict"):
			r.i++
		case r.eat("on", "update"):
			r.i++
			if r.p("(") {
				r.group()
			}
			extra = append(extra, r.text(r.toks[at:min(r.i, len(r.toks))]))
		case r.eat("binary"), r.eat("unsigned"), r.eat("zerofill"):
			// atrybuty MySQL po typie: zostają przy kolumnie, nie są porównywane
			extra = append(extra, strings.ToUpper(r.toks[r.i-1].text))
		case r.eat("visible"), r.eat("stored"), r.eat("virtual"):
		case r.eat("invisible"):
			extra = append(extra, "INVISIBLE")
		default:
			r.note(NoteSkipped, true, r.tok().line, t.Name, name, "%q in the column definition is not understood and is skipped", r.tok().text)
			r.i++
			if r.p("(") {
				r.group()
			}
		}
		named = ""
	}
	c.Extra = strings.Join(extra, " ")
}

// defaultValue czyta wartość domyślną do następnego słowa ograniczenia.
func (r *reader) defaultValue(c *schema.Column) {
	start := r.i
	depth := 0
	for r.i < len(r.toks) {
		tk := r.tok()
		if tk.sign("(") {
			depth++
		} else if tk.sign(")") {
			depth--
		} else if depth == 0 && r.i > start && tk.kind == 'w' && columnWord(tk.text) && !tk.is("null") && !r.toks[r.i-1].sign("::") {
			// „with time zone” w rzutowaniu należy do wartości; „as” i „on” już nie
			break
		}
		r.i++
	}
	c.Default = r.parseDefault(c, r.toks[start:r.i])
}

// ParseDefault reads a default value as an engine reports it or as a script spells it ("0", "'abc'",
// "'abc'::character varying", "CURRENT_TIMESTAMP", "nextval('s'::regclass)") into the model. auto reports that
// the value is a sequence call, which the model holds as Column.Auto; nil is no default (also for NULL).
func ParseDefault(engine schema.Engine, kind schema.Kind, text string) (d *schema.Default, auto bool) {
	sc := newScanner(text, engine)
	toks, _ := sc.statement()
	r := &reader{src: sc.src, engine: engine}
	c := &schema.Column{Type: schema.Type{Kind: kind}}
	d = r.parseDefault(c, append([]token(nil), toks...))
	return d, c.Auto
}

func (r *reader) parseDefault(c *schema.Column, expr []token) *schema.Default {
	if len(expr) == 0 {
		return nil
	}
	raw := r.text(expr)
	// rzutowanie PostgreSQL ('x'::character varying) i nawiasy wokół całości nie należą do wartości
	plain := expr
	for k, tk := range plain {
		if tk.sign("::") {
			simple := true // po rzutowaniu wolno stać tylko nazwie typu
			for _, rest := range plain[k+1:] {
				if rest.kind == 's' || rest.sign("::") && false {
					simple = false
				}
			}
			if simple {
				plain = plain[:k]
			}
			break
		}
	}
	for len(plain) >= 2 && plain[0].sign("(") && plain[len(plain)-1].sign(")") && balanced(plain[1:len(plain)-1]) {
		plain = plain[1 : len(plain)-1]
	}
	if len(plain) == 2 && plain[0].kind != 's' && strings.HasPrefix(plain[0].text, "_") && plain[1].kind == 's' {
		plain = plain[1:] // MySQL oddaje napis z nazwą zestawu znaków: _utf8mb4'G'
	}
	if len(plain) == 0 {
		return nil
	}
	first := plain[0]
	sign := ""
	if (first.sign("-") || first.sign("+")) && len(plain) == 2 && plain[1].kind == 'n' {
		if first.text == "-" {
			sign = "-"
		}
		plain, first = plain[1:], plain[1]
	}
	lower := strings.ToLower(first.text)
	boolean := c.Type.Kind == schema.Boolean
	switch {
	case len(plain) == 1 && first.kind == 'n':
		if boolean && sign == "" && (first.text == "0" || first.text == "1") {
			return &schema.Default{Kind: schema.DefaultBool, Text: map[bool]string{true: "true", false: "false"}[first.text == "1"]}
		}
		return &schema.Default{Kind: schema.DefaultNumber, Text: sign + first.text}
	case len(plain) == 1 && first.kind == 's':
		if boolean {
			switch strings.ToLower(first.text) {
			case "1", "t", "true", "y", "yes":
				return &schema.Default{Kind: schema.DefaultBool, Text: "true"}
			case "0", "f", "false", "n", "no":
				return &schema.Default{Kind: schema.DefaultBool, Text: "false"}
			}
		}
		switch c.Type.Kind {
		case schema.Integer, schema.Decimal, schema.Float:
			// MySQL podaje wartość domyślną liczby w apostrofach ('0.00')
			if plainNumber(first.text) {
				return &schema.Default{Kind: schema.DefaultNumber, Text: first.text}
			}
		}
		return &schema.Default{Kind: schema.DefaultText, Text: first.text}
	case len(plain) == 1 && first.kind == 'w' && (lower == "true" || lower == "false"):
		return &schema.Default{Kind: schema.DefaultBool, Text: lower}
	case len(plain) == 1 && first.kind == 'w' && lower == "null":
		return nil
	case first.kind == 'w' && (lower == "current_timestamp" || lower == "now" || lower == "localtimestamp") && callOnly(plain):
		return &schema.Default{Kind: schema.DefaultNow, Text: r.text(plain)}
	case first.kind == 'w' && lower == "current_date" && callOnly(plain):
		return &schema.Default{Kind: schema.DefaultToday, Text: r.text(plain)}
	case first.kind == 'w' && (lower == "current_time" || lower == "localtime") && callOnly(plain):
		return &schema.Default{Kind: schema.DefaultTime, Text: r.text(plain)}
	case first.kind == 'w' && lower == "nextval":
		c.Auto = true
		if c.AutoNative == "" {
			c.AutoNative = "serial"
		}
		return nil
	}
	return &schema.Default{Kind: schema.DefaultExpression, Text: raw}
}

// callOnly: samo słowo albo słowo z nawiasem (now(), current_timestamp(6)).
func callOnly(toks []token) bool {
	if len(toks) == 1 {
		return true
	}
	return toks[1].sign("(") && toks[len(toks)-1].sign(")") && balanced(toks[2:len(toks)-1])
}

func balanced(toks []token) bool {
	depth := 0
	for _, tk := range toks {
		if tk.sign("(") {
			depth++
		} else if tk.sign(")") {
			depth--
			if depth < 0 {
				return false
			}
		}
	}
	return depth == 0
}

// alterTable czyta alter table: dodanie kolumny, klucza, ograniczenia i indeksu, zmianę kolumny na numerowaną
// przez bazę, not null i wartość domyślną. Inne akcje zmieniające schemat dają ostrzeżenie.
func (r *reader) alterTable(line int) {
	name, ok := r.name()
	if !ok {
		return
	}
	t := r.byName[schema.Fold(name)]
	if t == nil {
		r.skipped["alter table of a table the script does not create"]++
		return
	}
	// akcje rozdzielone przecinkami poza nawiasami
	for _, part := range split(r.toks[r.i:]) {
		if len(part) == 0 {
			continue
		}
		sub := &reader{src: r.src, engine: r.engine, opts: r.opts, res: r.res, byName: r.byName, toks: part, skipped: r.skipped}
		sub.alterAction(t, line)
		r.indexes = append(r.indexes, sub.indexes...)
		if sub.err != nil {
			r.err = sub.err
			return
		}
	}
}

func (r *reader) alterAction(t *schema.Table, line int) {
	switch {
	case r.eat("add"):
		if r.w("constraint") || r.w("primary") || r.w("foreign") || r.w("unique") || r.w("check") ||
			(r.w("key") || r.w("index") || r.w("fulltext") || r.w("spatial")) && (r.peek(1).kind != 0) {
			if !r.tableConstraint(t) {
				r.note(NoteUnsupported, true, line, t.Name, "", "alter table … add %s is not applied", r.text(r.toks[r.i:]))
			}
			return
		}
		r.eat("column")
		r.eat("if", "not", "exists")
		if r.p("(") { // MySQL: add (kolumna, …)
			r.note(NoteUnsupported, true, line, t.Name, "", "alter table … add (…) is not applied")
			return
		}
		r.column(t)
	case r.eat("alter"), r.eat("modify"), r.eat("change"):
		modify := r.toks[r.i-1].is("modify")
		change := r.toks[r.i-1].is("change")
		r.eat("column")
		name, _ := r.name()
		c := t.Column(name)
		if c == nil {
			r.note(NoteUnsupported, true, line, t.Name, name, "alter table changes a column the table does not have")
			return
		}
		switch {
		case modify:
			// MySQL: cała definicja kolumny od nowa
			fresh := &schema.Table{Name: t.Name}
			sub := &reader{src: r.src, engine: r.engine, opts: r.opts, res: r.res, byName: r.byName, skipped: r.skipped,
				toks: append([]token{{kind: 'q', text: c.Name, line: line}}, r.toks[r.i:]...)}
			sub.column(fresh)
			if len(fresh.Columns) == 1 {
				*c = *fresh.Columns[0]
				if fresh.PrimaryKey != nil && t.PrimaryKey == nil {
					t.PrimaryKey = fresh.PrimaryKey
				}
				t.Uniques = append(t.Uniques, fresh.Uniques...)
			}
		case change:
			r.note(NoteUnsupported, true, line, t.Name, name, "alter table … change (a renamed column) is not applied")
		case r.eat("set", "not", "null"):
			c.NotNull = true
		case r.eat("drop", "not", "null"):
			c.NotNull = false
		case r.eat("drop", "default"):
			c.Default = nil
		case r.eat("set", "default"):
			r.defaultValue(c)
		case r.eat("add", "generated"):
			always := r.eat("always")
			c.Auto = true
			if always {
				c.AutoNative = "always"
			}
		case r.eat("set", "statistics"), r.eat("set", "storage"), r.eat("set", "compression"):
			r.skipped["alter table … alter column … set statistics or storage"]++
		default:
			r.note(NoteUnsupported, true, line, t.Name, name, "alter table … alter column %s is not applied", r.text(r.toks[r.i:]))
		}
	case r.w("owner"), r.w("enable"), r.w("disable"), r.w("cluster"), r.w("replica"), r.w("auto_increment"), r.w("set"),
		r.w("engine"), r.w("attach"), r.w("inherit"), r.w("validate"), r.w("force"), r.w("row"), r.w("comment"), r.w("convert"),
		r.w("default"), r.w("character"), r.w("no"):
		r.skipped["alter table … "+strings.ToLower(r.tok().text)+" (not part of the model)"]++
	default:
		r.note(NoteUnsupported, true, line, t.Name, "", "alter table … %s is not applied", r.text(r.toks[r.i:min(len(r.toks), r.i+4)]))
	}
}

// createIndex czyta create [unique] index nazwa on tabela [using metoda] (kolumny) [where …].
func (r *reader) createIndex(line int) {
	x := &schema.Index{}
	if r.w("fulltext") || r.w("spatial") {
		x.Using = strings.ToLower(r.tok().text)
		r.i++
	}
	x.Unique = r.eat("unique")
	r.eat("index")
	r.eat("concurrently")
	r.eat("if", "not", "exists")
	if !r.w("on") {
		x.Name, _ = r.name()
	}
	if r.eat("using") {
		x.Using = usingName(r.tok().text)
		r.i++
	}
	if !r.eat("on") {
		r.note(NoteUnsupported, true, line, "", "", "create index %s without a table is skipped", x.Name)
		return
	}
	r.eat("only")
	table, _ := r.name()
	if r.eat("using") {
		x.Using = usingName(r.tok().text)
		r.i++
	}
	body, closed := r.group()
	if !closed || x.Name == "" {
		r.note(NoteUnsupported, true, line, table, "", "create index %s is not understood and is skipped", x.Name)
		return
	}
	r.indexBody(x, body)
	if r.eat("using") {
		x.Using = usingName(r.tok().text)
		r.i++
	}
	x.Extra = r.text(r.toks[r.i:])
	r.indexes = append(r.indexes, pendingIndex{table, x, line})
}

// finish przypina indeksy do tabel, ustala klucze nadawane przez bazę i sprawdza spójność.
func (r *reader) finish() {
	s := r.res.schema0()
	s.Engine = r.engine
	for _, t := range r.tables {
		if reason, ok := r.child[t]; ok || len(t.Columns) == 0 {
			if !ok {
				reason = "it has no columns of its own (a partition or an inherited table)"
			}
			r.note(NoteSkipped, true, r.lines[t], t.Name, "", "the table is skipped: %s", reason)
			s.Skipped = append(s.Skipped, schema.Skipped{Kind: "table", Name: t.Name})
			delete(r.byName, schema.Fold(t.Name))
			r.gone[schema.Fold(t.Name)] = true
			continue
		}
		s.Tables = append(s.Tables, t)
	}
	for _, p := range r.indexes {
		t := r.byName[schema.Fold(p.table)]
		switch {
		case t == nil && r.gone[schema.Fold(p.table)]:
			r.skipped["index of a skipped table"]++
		case t == nil:
			r.note(NoteSkipped, true, p.line, p.table, "", "the index %s is skipped: its table is not in the schema", p.index.Name)
		case t.Index(p.index.Name) != nil:
			r.note(NoteDuplicate, true, p.line, p.table, "", "the index %s is created twice; the first one stays", p.index.Name)
		default:
			t.Indexes = append(t.Indexes, p.index)
		}
	}
	for _, t := range s.Tables {
		schema.Normalize(r.engine, t)
	}
	var kinds []string
	for k := range r.skipped {
		kinds = append(kinds, k)
	}
	sort.Strings(kinds)
	for _, k := range kinds {
		r.note(NoteSkipped, false, 0, "", "", "skipped %d × %s", r.skipped[k], k)
	}
	if r.res.Data > 0 {
		r.note(NoteData, false, 0, "", "", "data is not read: %d statements skipped", r.res.Data)
	}
	if n := len(s.Skipped); n > 0 {
		r.note(NoteSkipped, false, 0, "", "", "%d objects outside the model are listed in Schema.Skipped and not compared", n)
	}
	for _, e := range schema.Validate(s) {
		r.note(NoteInvalid, true, 0, e.Table, e.Object, "%s", e.Message)
	}
}

// plainNumber: liczba dziesiętna ze znakiem albo bez, bez wykładnika.
func plainNumber(s string) bool {
	s = strings.TrimLeft(s, "+-")
	whole, frac, dot := strings.Cut(s, ".")
	if whole == "" || dot && frac == "" {
		return false
	}
	for _, r := range whole + frac {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
