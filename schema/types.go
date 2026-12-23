package schema

import (
	"strconv"
	"strings"
)

// Ten plik jest jedynym miejscem, które wie, jak typy trzech silników mają się do typów neutralnych
// (ADR 0001 pkt 10, ADR 0002). Zmiana mapowania to zmiana tutaj i w testach types_test.go.

// ParseNative reads a column type as an engine spells it ("VARCHAR(50)", "int(11) unsigned", "timestamp(3)
// without time zone") and returns its neutral description with Native in canonical form: lower case, no
// spaces inside the parentheses, the engine's main name for the type ("character varying(50)" in PostgreSQL,
// "int unsigned" in MySQL). Two spellings of one type give the same Native; SQLite keeps the declared name,
// because there the name is all the engine stores.
func ParseNative(engine Engine, text string) Type {
	base, args, tail := splitNative(text)
	switch engine {
	case MySQL:
		return parseMySQL(base, args, tail)
	case PostgreSQL:
		return parsePostgreSQL(base, args, tail)
	}
	return parseSQLite(base, args, tail)
}

// splitNative normalizuje zapis typu i dzieli go na nazwę, zawartość pierwszego nawiasu i resztę.
func splitNative(text string) (base, args, tail string) {
	var b strings.Builder
	quote := byte(0)
	space := false
	for i := 0; i < len(text); i++ {
		c := text[i]
		if quote != 0 {
			b.WriteByte(c)
			if c == quote {
				quote = 0
			}
			continue
		}
		switch {
		case c == '\'' || c == '"' || c == '`':
			quote = c
			b.WriteByte(c)
		case c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f':
			space = b.Len() > 0
			continue
		case c == '(' || c == ')' || c == ',' || c == '[' || c == ']':
			b.WriteByte(c)
		default:
			if space && !strings.HasSuffix(b.String(), "(") && !strings.HasSuffix(b.String(), ",") {
				b.WriteByte(' ')
			}
			if c >= 'A' && c <= 'Z' {
				c += 'a' - 'A'
			}
			b.WriteByte(c)
		}
		space = false
	}
	norm := b.String()
	open := strings.IndexByte(norm, '(')
	if open < 0 {
		// ogon bez nawiasu: "timestamp without time zone", "int unsigned", "integer[]"
		if i := strings.IndexByte(norm, '['); i >= 0 {
			return strings.TrimSpace(norm[:i]), "", norm[i:]
		}
		return norm, "", ""
	}
	depth, end := 0, len(norm)
	quote = 0
	for i := open; i < len(norm); i++ {
		c := norm[i]
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			continue
		}
		if c == '\'' || c == '"' || c == '`' {
			quote = c
		} else if c == '(' {
			depth++
		} else if c == ')' {
			depth--
			if depth == 0 {
				end = i
				break
			}
		}
	}
	base = strings.TrimSpace(norm[:open])
	args = norm[open+1 : end]
	if end < len(norm) {
		tail = strings.TrimSpace(norm[end+1:])
	}
	return base, args, tail
}

// sizes czyta liczby z listy w nawiasie; wartości spoza rozsądnego zakresu dają 0.
func sizes(args string) []int {
	if args == "" {
		return nil
	}
	var out []int
	for _, part := range strings.Split(args, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil || n < 0 || n > 1<<30 {
			n = 0
		}
		out = append(out, n)
	}
	return out
}

func joinNative(base, args, tail string) string {
	out := base
	if args != "" {
		out += "(" + args + ")"
	}
	if tail != "" {
		if strings.HasPrefix(tail, "[") || out == "" {
			out += tail
		} else {
			out += " " + tail
		}
	}
	return out
}

func parsePostgreSQL(base, args, tail string) Type {
	array := ""
	if i := strings.IndexByte(tail, '['); i >= 0 {
		array, tail = tail[i:], strings.TrimSpace(tail[:i])
	}
	name := base
	if tail != "" {
		name += " " + tail
	}
	n := sizes(args)
	arg := func(i int) int {
		if i < len(n) {
			return n[i]
		}
		return 0
	}
	var t Type
	switch name {
	case "int", "int4", "integer", "serial", "serial4":
		t = Type{Kind: Integer, Bits: 32, Native: "integer"}
	case "int2", "smallint", "smallserial", "serial2":
		t = Type{Kind: Integer, Bits: 16, Native: "smallint"}
	case "int8", "bigint", "bigserial", "serial8":
		t = Type{Kind: Integer, Bits: 64, Native: "bigint"}
	case "bool", "boolean":
		t = Type{Kind: Boolean, Native: "boolean"}
	case "varchar", "character varying", "national character varying", "nvarchar":
		t = Type{Kind: Text, Length: arg(0), Native: "character varying"}
		if arg(0) > 0 {
			t.Native += "(" + strconv.Itoa(arg(0)) + ")"
		}
	case "char", "character", "bpchar", "nchar", "national character", "national char":
		length := max(arg(0), 1)
		t = Type{Kind: Text, Length: length, Native: "character(" + strconv.Itoa(length) + ")"}
	case "text":
		t = Type{Kind: Text, Native: "text"}
	case "decimal", "numeric", "dec":
		t = Type{Kind: Decimal, Precision: arg(0), Scale: arg(1), Native: "numeric"}
		if arg(0) > 0 {
			t.Native += "(" + strconv.Itoa(arg(0)) + "," + strconv.Itoa(arg(1)) + ")"
		}
	case "real", "float4":
		t = Type{Kind: Float, Bits: 32, Native: "real"}
	case "double precision", "float8":
		t = Type{Kind: Float, Bits: 64, Native: "double precision"}
	case "float":
		if arg(0) >= 1 && arg(0) <= 24 {
			t = Type{Kind: Float, Bits: 32, Native: "real"}
		} else {
			t = Type{Kind: Float, Bits: 64, Native: "double precision"}
		}
	case "date":
		t = Type{Kind: Date, Native: "date"}
	case "timestamp", "timestamp without time zone":
		t = Type{Kind: DateTime, Native: withPrecision("timestamp", args, "without time zone")}
	case "timestamptz", "timestamp with time zone":
		t = Type{Kind: DateTime, Native: withPrecision("timestamp", args, "with time zone")}
	case "time", "time without time zone":
		t = Type{Kind: Time, Native: withPrecision("time", args, "without time zone")}
	case "timetz", "time with time zone":
		t = Type{Kind: Time, Native: withPrecision("time", args, "with time zone")}
	case "bytea":
		t = Type{Kind: Binary, Native: "bytea"}
	default:
		t = Type{Kind: Other, Native: joinNative(base, args, tail)}
	}
	if array != "" {
		return Type{Kind: Other, Native: t.Native + array}
	}
	return t
}

func withPrecision(name, args, tail string) string {
	if args != "" {
		name += "(" + args + ")"
	}
	return name + " " + tail
}

func parseMySQL(base, args, tail string) Type {
	n := sizes(args)
	arg := func(i int) int {
		if i < len(n) {
			return n[i]
		}
		return 0
	}
	// bez nawiasu ogon stoi w nazwie: "int unsigned"
	for _, w := range []string{" zerofill", " unsigned", " signed"} {
		for strings.HasSuffix(base, w) {
			base = strings.TrimSuffix(base, w)
			tail = strings.TrimSpace(w + " " + tail)
		}
	}
	// ogon: unsigned, zerofill; signed nic nie znaczy; zestaw znaków i porównanie nie należą do typu
	var keep []string
	for _, w := range strings.Fields(tail) {
		if w == "unsigned" || w == "zerofill" {
			keep = append(keep, w)
		}
	}
	// "double precision" i "character varying": drugie słowo trafiło do nazwy
	suffix := strings.Join(keep, " ")
	with := func(name string) string { return joinNative(name, "", suffix) }
	integer := func(name string, bits int) Type { return Type{Kind: Integer, Bits: bits, Native: with(name)} }
	switch base {
	case "tinyint":
		if arg(0) == 1 && suffix == "" {
			return Type{Kind: Boolean, Native: "tinyint(1)"}
		}
		return integer("tinyint", 8)
	case "bool", "boolean":
		return Type{Kind: Boolean, Native: "tinyint(1)"}
	case "smallint":
		return integer("smallint", 16)
	case "mediumint":
		return integer("mediumint", 24)
	case "int", "integer":
		return integer("int", 32)
	case "bigint":
		return integer("bigint", 64)
	case "serial":
		return Type{Kind: Integer, Bits: 64, Native: "bigint unsigned"}
	case "year":
		return Type{Kind: Integer, Bits: 16, Native: "year"}
	case "bit":
		length := max(arg(0), 1)
		t := Type{Kind: Other, Native: "bit(" + strconv.Itoa(length) + ")"}
		if length == 1 {
			t.Kind = Boolean
		}
		return t
	case "decimal", "numeric", "dec", "fixed":
		p, s := arg(0), arg(1)
		if p == 0 {
			p = 10
		}
		return Type{Kind: Decimal, Precision: p, Scale: s, Native: joinNative("decimal", strconv.Itoa(p)+","+strconv.Itoa(s), suffix)}
	case "float":
		if len(n) == 1 && arg(0) > 24 {
			return Type{Kind: Float, Bits: 64, Native: with("double")}
		}
		if len(n) == 2 {
			return Type{Kind: Float, Bits: 32, Native: joinNative("float", args, suffix)}
		}
		return Type{Kind: Float, Bits: 32, Native: with("float")}
	case "double", "double precision", "real":
		if len(n) == 2 {
			return Type{Kind: Float, Bits: 64, Native: joinNative("double", args, suffix)}
		}
		return Type{Kind: Float, Bits: 64, Native: with("double")}
	case "char", "character", "nchar", "national char", "national character":
		length := max(arg(0), 1)
		return Type{Kind: Text, Length: length, Native: "char(" + strconv.Itoa(length) + ")"}
	case "varchar", "character varying", "nvarchar", "national varchar", "national character varying":
		return Type{Kind: Text, Length: arg(0), Native: "varchar(" + strconv.Itoa(arg(0)) + ")"}
	case "tinytext", "text", "mediumtext", "longtext":
		return Type{Kind: Text, Native: base}
	case "date":
		return Type{Kind: Date, Native: "date"}
	case "datetime", "timestamp":
		return Type{Kind: DateTime, Native: fraction(base, arg(0))}
	case "time":
		return Type{Kind: Time, Native: fraction(base, arg(0))}
	case "binary":
		length := max(arg(0), 1)
		return Type{Kind: Binary, Length: length, Native: "binary(" + strconv.Itoa(length) + ")"}
	case "varbinary":
		return Type{Kind: Binary, Length: arg(0), Native: "varbinary(" + strconv.Itoa(arg(0)) + ")"}
	case "tinyblob", "blob", "mediumblob", "longblob":
		return Type{Kind: Binary, Native: base}
	}
	return Type{Kind: Other, Native: joinNative(base, args, suffix)}
}

func fraction(name string, digits int) string {
	if digits > 0 {
		return name + "(" + strconv.Itoa(digits) + ")"
	}
	return name
}

func parseSQLite(base, args, tail string) Type {
	n := sizes(args)
	arg := func(i int) int {
		if i < len(n) {
			return n[i]
		}
		return 0
	}
	native := joinNative(base, args, tail)
	name := base
	if tail != "" && !strings.HasPrefix(tail, "[") {
		name += " " + tail
	}
	t := Type{Native: native}
	has := func(part string) bool { return strings.Contains(name, part) }
	switch {
	case name == "":
		t.Kind = Other
	case has("bool"):
		t.Kind = Boolean
	case has("int"):
		t.Kind = Integer
		switch {
		case has("tiny"):
			t.Bits = 8
		case has("small") || has("int2"):
			t.Bits = 16
		case has("medium"):
			t.Bits = 24
		case has("big") || has("int8"):
			t.Bits = 64
		}
	case strings.HasPrefix(name, "datetime") || strings.HasPrefix(name, "timestamp"):
		t.Kind = DateTime
	case name == "date":
		t.Kind = Date
	case strings.HasPrefix(name, "time"):
		t.Kind = Time
	case has("char") || has("clob") || has("text") || has("string"):
		t.Kind = Text
		if has("char") {
			t.Length = arg(0)
		}
	case has("blob") || has("binary") || name == "bytea":
		t.Kind = Binary
		if has("binary") {
			t.Length = arg(0)
		}
	case has("real") || has("floa") || has("doub"):
		t.Kind = Float
	case has("decimal") || has("numeric") || has("number") || has("money"):
		t.Kind = Decimal
		t.Precision, t.Scale = arg(0), arg(1)
	default:
		t.Kind = Other
	}
	return t
}

// Affinity returns the type affinity SQLite gives to a declared type: "integer", "text", "blob", "real" or
// "numeric" (https://www.sqlite.org/datatype3.html, section 3.1).
func Affinity(native string) string {
	name := strings.ToLower(native)
	has := func(part string) bool { return strings.Contains(name, part) }
	switch {
	case has("int"):
		return "integer"
	case has("char") || has("clob") || has("text"):
		return "text"
	case has("blob") || strings.TrimSpace(name) == "":
		return "blob"
	case has("real") || has("floa") || has("doub"):
		return "real"
	}
	return "numeric"
}

// NativeFor returns the type an engine gets for a neutral type; Native of the argument is not used. keyed says
// that the column is part of a key, an index or a foreign key: MySQL then needs a length for text without one.
// The kind Other has no neutral meaning and becomes text.
func NativeFor(engine Engine, t Type, keyed bool) string {
	n := strconv.Itoa
	switch engine {
	case MySQL:
		switch t.Kind {
		case Text:
			switch {
			case t.Length > 0 && t.Length <= 16383:
				return "varchar(" + n(t.Length) + ")"
			case t.Length > 0:
				return "longtext"
			case keyed:
				return "varchar(255)"
			}
			return "text"
		case Integer:
			switch {
			case t.Bits > 0 && t.Bits <= 8:
				return "tinyint"
			case t.Bits > 0 && t.Bits <= 16:
				return "smallint"
			case t.Bits > 0 && t.Bits <= 32:
				return "int"
			}
			return "bigint"
		case Decimal:
			if t.Precision > 0 {
				return "decimal(" + n(min(t.Precision, 65)) + "," + n(min(t.Scale, 30)) + ")"
			}
			return "decimal(38,10)"
		case Float:
			if t.Bits > 0 && t.Bits <= 32 {
				return "float"
			}
			return "double"
		case Boolean:
			return "tinyint(1)"
		case Date:
			return "date"
		case DateTime:
			return "datetime"
		case Time:
			return "time"
		case Binary:
			if t.Length > 0 && t.Length <= 65535 {
				return "varbinary(" + n(t.Length) + ")"
			}
			return "longblob"
		}
		return "text"
	case PostgreSQL:
		switch t.Kind {
		case Text:
			if t.Length > 0 {
				return "character varying(" + n(t.Length) + ")"
			}
			return "text"
		case Integer:
			switch {
			case t.Bits > 0 && t.Bits <= 16:
				return "smallint"
			case t.Bits > 0 && t.Bits <= 32:
				return "integer"
			}
			return "bigint"
		case Decimal:
			if t.Precision > 0 {
				return "numeric(" + n(t.Precision) + "," + n(t.Scale) + ")"
			}
			return "numeric"
		case Float:
			if t.Bits > 0 && t.Bits <= 32 {
				return "real"
			}
			return "double precision"
		case Boolean:
			return "boolean"
		case Date:
			return "date"
		case DateTime:
			return "timestamp without time zone"
		case Time:
			return "time without time zone"
		case Binary:
			return "bytea"
		}
		return "text"
	}
	switch t.Kind {
	case Text:
		if t.Length > 0 {
			return "varchar(" + n(t.Length) + ")"
		}
		return "text"
	case Integer:
		return "integer"
	case Decimal:
		if t.Precision > 0 {
			return "decimal(" + n(t.Precision) + "," + n(t.Scale) + ")"
		}
		return "numeric"
	case Float:
		return "real"
	case Boolean:
		return "boolean"
	case Date:
		return "date"
	case DateTime:
		return "datetime"
	case Time:
		return "time"
	case Binary:
		return "blob"
	}
	return "text"
}

// SameType reports whether two column types are the same for an engine. For MySQL and PostgreSQL the
// canonical native spellings are compared. SQLite does not enforce declared types, so there two types are the
// same when their neutral descriptions and their affinities agree ("INT" and "INTEGER"). With an empty engine
// only the neutral descriptions are compared, and the width in bits only when both sides give it.
func SameType(engine Engine, a, b Type) bool {
	switch engine {
	case MySQL, PostgreSQL:
		if a.Native != "" && b.Native != "" {
			return a.Native == b.Native
		}
	case SQLite:
		if Affinity(a.Native) != Affinity(b.Native) {
			return false
		}
		if a.Kind == Other || b.Kind == Other {
			return a.Kind == b.Kind && a.Native == b.Native
		}
		return a.Kind == b.Kind && a.Length == b.Length && a.Precision == b.Precision && a.Scale == b.Scale
	}
	if a.Kind != b.Kind || a.Length != b.Length || a.Precision != b.Precision || a.Scale != b.Scale {
		return false
	}
	if a.Kind == Other {
		return a.Native == b.Native
	}
	return a.Bits == 0 || b.Bits == 0 || a.Bits == b.Bits
}

// Resolve returns a copy of the schema in which every column has the native type of the given engine, so that
// two schemas from different sources can be compared and written for that engine. A column that already has a
// native type of that engine keeps it; any other gets the type NativeFor gives for its neutral description.
// What is written in the syntax of another engine and cannot be carried over (Extra, Options, attached
// objects, default expressions, indexes on expressions, checks with casts) is dropped; the notes say what was
// changed or lost, in the order of the schema.
func Resolve(s *Schema, engine Engine) (*Schema, []string) {
	out := s.Clone()
	var notes []string
	foreign := s.Engine != "" && s.Engine != engine
	out.Engine = engine
	for ti, t := range out.Tables {
		src := s.Tables[ti]
		if foreign {
			if t.Options != "" {
				t.Options = ""
			}
			if len(t.Attached) > 0 {
				notes = append(notes, "table "+t.Name+": attached objects written for "+string(s.Engine)+" are not carried over")
				t.Attached = nil
			}
			kept := t.Indexes[:0]
			for _, x := range t.Indexes {
				if x.Expr != "" {
					notes = append(notes, "table "+t.Name+": the index "+x.Name+" is written for "+string(s.Engine)+" ("+x.Expr+") and is not carried over")
					continue
				}
				if x.Using != "" || x.Extra != "" {
					notes = append(notes, "table "+t.Name+": the index "+x.Name+" becomes a plain index")
				}
				x.Extra, x.Using = "", ""
				kept = append(kept, x)
			}
			t.Indexes = kept
		}
		for _, c := range t.Columns {
			if foreign {
				c.Extra, c.AutoNative = "", ""
				if c.Collation != "" {
					notes = append(notes, "column "+t.Name+"."+c.Name+": the collation "+c.Collation+" is named for "+string(s.Engine)+" and is not carried over")
					c.Collation = ""
				}
				if c.Generated {
					notes = append(notes, "column "+t.Name+"."+c.Name+": the computed column becomes an ordinary one")
					c.Generated = false
				}
				if c.Default != nil && (c.Default.Kind == DefaultNow || c.Default.Kind == DefaultToday || c.Default.Kind == DefaultTime) {
					c.Default.Text = "" // zapis innego silnika; pisarz użyje własnego
				}
				if c.Default != nil && c.Default.Kind == DefaultExpression {
					notes = append(notes, "column "+t.Name+"."+c.Name+": the default expression "+c.Default.Text+" is written for "+string(s.Engine)+" and is not carried over")
					c.Default = nil
				}
			}
			if !foreign && c.Type.Native != "" {
				kind := c.Type
				c.Type = ParseNative(engine, c.Type.Native)
				if s.Engine == "" {
					// schemat z kodu: opis neutralny podał wywołujący i to on obowiązuje
					native := c.Type.Native
					c.Type = kind
					c.Type.Native = native
				}
			} else {
				if c.Type.Kind == Other {
					notes = append(notes, "column "+t.Name+"."+c.Name+": the type "+c.Type.String()+" has no counterpart in "+string(engine)+" and becomes text")
				}
				c.Type = ParseNative(engine, NativeFor(engine, c.Type, s.Keyed(src, c.Name)))
			}
			if c.Auto && engine == SQLite && c.Type.Native != "integer" {
				c.Type = ParseNative(engine, "integer")
			}
		}
		Normalize(engine, t)
		if foreign && engine == MySQL {
			// MySQL odrzuca klucz obcy, który ma wpisać null do kolumny not null
			for _, f := range t.ForeignKeys {
				for _, name := range f.Columns {
					c := t.Column(name)
					if c == nil || !c.NotNull {
						continue
					}
					if strings.EqualFold(strings.Join(strings.Fields(f.OnDelete), " "), "set null") {
						notes = append(notes, "table "+t.Name+": the foreign key on "+name+" loses ON DELETE SET NULL, because mysql does not take it on a column that is not null")
						f.OnDelete = ""
					}
					if strings.EqualFold(strings.Join(strings.Fields(f.OnUpdate), " "), "set null") {
						notes = append(notes, "table "+t.Name+": the foreign key on "+name+" loses ON UPDATE SET NULL, because mysql does not take it on a column that is not null")
						f.OnUpdate = ""
					}
				}
			}
			// MySQL nie indeksuje kolumny text ani blob bez podanej długości przedrostka
			kept := t.Indexes[:0]
			for _, x := range t.Indexes {
				long := ""
				for _, name := range x.Columns {
					if c := t.Column(name); c != nil && (strings.HasSuffix(c.Type.Native, "text") || strings.HasSuffix(c.Type.Native, "blob")) {
						long = c.Name
					}
				}
				if long != "" {
					notes = append(notes, "table "+t.Name+": the index "+x.Name+" is not carried over, because mysql cannot index the "+t.Column(long).Type.Native+" column "+long+" without a prefix length")
					continue
				}
				kept = append(kept, x)
			}
			t.Indexes = kept
		}
		if foreign && len(t.Checks) > 0 {
			kept := t.Checks[:0]
			for _, k := range t.Checks {
				if strings.Contains(k.Expr, "::") {
					notes = append(notes, "table "+t.Name+": the check ("+k.Expr+") is written for "+string(s.Engine)+" and is not carried over")
					continue
				}
				kept = append(kept, k)
			}
			t.Checks = kept
			if len(kept) > 0 {
				notes = append(notes, "table "+t.Name+": check expressions are carried over as written for "+string(s.Engine))
			}
		}
	}
	if engine != MySQL {
		// w SQLite i PostgreSQL nazwa indeksu jest jedna na cały schemat, w MySQL na tabelę
		seen := map[string]bool{}
		for _, t := range out.Tables {
			for _, x := range t.Indexes {
				name := x.Name
				for n := 2; seen[Fold(x.Name)]; n++ {
					x.Name = t.Name + "_" + name
					if n > 2 {
						x.Name += "_" + strconv.Itoa(n)
					}
				}
				if x.Name != name {
					notes = append(notes, "table "+t.Name+": the index "+name+" is named "+x.Name+", because "+string(engine)+" needs index names that differ in the whole schema")
				}
				seen[Fold(x.Name)] = true
			}
		}
	}
	return out, notes
}

// Normalize applies to a table what the engine does on its own, so that a schema from any source says what the
// database will hold: in MySQL and PostgreSQL the columns of the primary key cannot be empty, and in SQLite a
// single primary key column declared INTEGER is the row number, which the database gives (unless the table is
// WITHOUT ROWID).
func Normalize(engine Engine, t *Table) {
	if engine == MySQL {
		charset := tableOption(t.Options, "charset")
		if charset == "" {
			charset = tableOption(t.Options, "set") // CHARACTER SET
		}
		if strings.EqualFold(charset, "utf8") {
			charset = "utf8mb3"
		}
		for _, c := range t.Columns {
			// atrybut BINARY to porównanie binarne zestawu znaków kolumny; serwer oddaje je jako COLLATE
			if words := strings.Fields(c.Extra); c.Collation == "" && charset != "" && !strings.Contains(strings.ToUpper(c.Extra), "CHARACTER SET") {
				for i, w := range words {
					if w == "BINARY" {
						c.Collation = strings.ToLower(charset) + "_bin"
						c.Extra = strings.Join(append(words[:i:i], words[i+1:]...), " ")
						break
					}
				}
			}
			if len(c.Collation) > 5 && strings.EqualFold(c.Collation[:5], "utf8_") {
				c.Collation = "utf8mb3_" + c.Collation[5:] // utf8 to dawna nazwa utf8mb3
			}
		}
		// MySQL wypisuje COLLATE przy kolumnie także wtedy, gdy to porównanie domyślne tabeli
		if own := tableOption(t.Options, "collate"); own != "" {
			for _, c := range t.Columns {
				if strings.EqualFold(c.Collation, own) {
					c.Collation = ""
				}
			}
		}
	}
	if t.PrimaryKey == nil {
		return
	}
	if engine == SQLite {
		rowid := !strings.Contains(strings.ToLower(t.Options), "without rowid")
		if len(t.PrimaryKey.Columns) == 1 && rowid {
			if c := t.Column(t.PrimaryKey.Columns[0]); c != nil && c.Type.Native == "integer" {
				c.Auto = true
				c.NotNull = true
			}
		}
		return
	}
	for _, name := range t.PrimaryKey.Columns {
		if c := t.Column(name); c != nil {
			c.NotNull = true
		}
	}
}

// tableOption: wartość opcji tabeli MySQL zapisanej jako NAZWA=wartość albo NAZWA wartość (COLLATE, CHARSET).
func tableOption(options, name string) string {
	fields := strings.FieldsFunc(options, func(r rune) bool { return r == ' ' || r == '=' || r == '\t' || r == '\n' })
	for i, f := range fields {
		if strings.EqualFold(f, name) && i+1 < len(fields) {
			return fields[i+1]
		}
	}
	return ""
}
