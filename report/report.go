// Package report puts the outcome of a comparison into one structure that other programs can read: the changes
// with their codes and classes, the notes, and the script with the changes each statement carries out. The
// structure is plain Go data and has an XML form with a schema (report.xsd, also in XSD).
//
//	res := diff.Compare(old, new, diff.Options{Engine: schema.PostgreSQL})
//	sc, _ := ddl.Alter(res, ddl.Options{})
//	os.Stdout.Write(report.New(res, sc).XML())
//
// A report holds nothing that changes from run to run (no time, no host): the same schemas give the same bytes.
package report

import (
	_ "embed"
	"strconv"
	"strings"

	"github.com/polestorm/gosqldiffgo/ddl"
	"github.com/polestorm/gosqldiffgo/diff"
)

// Namespace is the XML namespace of a report. Version is the version of the format, written in the root element;
// it changes when a reader of version 1 could misread the document.
const (
	Namespace = "urn:polestorm:gosqldiffgo:report:1"
	Version   = "1"
)

// XSD is the XML Schema of a report (the file report.xsd of this package).
//
//go:embed report.xsd
var XSD string

// Report is the outcome of a comparison.
type Report struct {
	Engine string // "sqlite", "mysql", "postgresql" or empty when the comparison was made for no engine
	// Class is the class of the whole: the gravest class among the changes; "safe" when there are none.
	Class       string
	Safe        int // the number of changes of each class
	Data        int
	Destructive int
	Notes       []string // what could not be carried over to the engine of the comparison
	Changes     []Change
	Script      *Script // nil when the report was made without a script
}

// Change is one difference. ID numbers the changes from 1 in the order of the list; statements refer to it.
type Change struct {
	ID     int
	Code   string // a stable code, "change.column-add"; the list is in docs/errors.md
	Class  string // "safe", "data" or "destructive"
	Table  string
	Object string // the column, index or constraint inside the table; empty for a change of a whole table
	Old    string // the old definition; empty when there was none
	New    string // the new definition; empty when there is none
	Reason string // why the change has its class
	Rename string // a hint: the object this one may have been renamed from or to; never acted on
}

// Script is the script that carries the changes out.
type Script struct {
	Engine     string
	Executable int // the number of statements that are to be executed
	Disabled   int // the number of statements left out because their change was not allowed
	Notes      []string
	Statements []Statement
}

// Statement is one statement of the script.
type Statement struct {
	Kind     string // "plain", "begin", "commit", "pragma" or "verify"
	Class    string
	Disabled bool  // the statement is not to be executed
	Changes  []int // the IDs of the changes the statement carries out
	Comment  string
	SQL      string // without the final semicolon
}

// New builds the report of a comparison. sc is the script made from the same result, or nil.
func New(res *diff.Result, sc *ddl.Script) *Report {
	r := &Report{
		Engine: string(res.Engine), Class: res.Class().String(),
		Safe: res.Count(diff.Safe), Data: res.Count(diff.Data), Destructive: res.Count(diff.Destructive),
		Notes: append([]string(nil), res.Notes...),
	}
	ids := map[*diff.Change]int{}
	for i, c := range res.Changes {
		ids[c] = i + 1
		r.Changes = append(r.Changes, Change{ID: i + 1, Code: c.Code, Class: c.Class.String(), Table: c.Table, Object: c.Object,
			Old: c.Old, New: c.New, Reason: c.Reason, Rename: c.Rename})
	}
	if sc == nil {
		return r
	}
	out := &Script{Engine: string(sc.Engine), Notes: append([]string(nil), sc.Notes...)}
	for _, st := range sc.Statements {
		kind := st.Kind
		if kind == ddl.Plain {
			kind = "plain"
		}
		s := Statement{Kind: kind, Class: st.Class.String(), Disabled: st.Disabled, Comment: st.Comment, SQL: st.SQL}
		for _, c := range st.Changes {
			if id, ok := ids[c]; ok {
				s.Changes = append(s.Changes, id)
			}
		}
		switch {
		case st.Disabled:
			out.Disabled++
		case st.SQL != "":
			out.Executable++
		}
		out.Statements = append(out.Statements, s)
	}
	r.Script = out
	return r
}

// CanApplyUnattended reports whether a program may carry the changes out without a person: there is at least
// nothing destructive and nothing that depends on the data. It is true for an empty list.
func (r *Report) CanApplyUnattended() bool { return r.Data == 0 && r.Destructive == 0 }

// XML writes the report as an XML document in UTF-8 that is valid against XSD. The same report always gives the
// same bytes. Characters that XML 1.0 cannot hold are written as U+FFFD.
func (r *Report) XML() []byte {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<report xmlns="` + Namespace + `" version="` + Version + `"`)
	attr(&b, "engine", r.Engine, false)
	attr(&b, "class", r.Class, true)
	b.WriteString(">\n")
	b.WriteString(`  <summary changes="` + strconv.Itoa(len(r.Changes)) + `" safe="` + strconv.Itoa(r.Safe) + `" data="` + strconv.Itoa(r.Data) +
		`" destructive="` + strconv.Itoa(r.Destructive) + `" unattended="` + strconv.FormatBool(r.CanApplyUnattended()) + `"/>` + "\n")
	notes(&b, "  ", r.Notes)
	b.WriteString("  <changes>\n")
	for _, c := range r.Changes {
		b.WriteString(`    <change id="` + strconv.Itoa(c.ID) + `"`)
		attr(&b, "code", c.Code, true)
		attr(&b, "class", c.Class, true)
		attr(&b, "table", c.Table, true)
		attr(&b, "object", c.Object, false)
		attr(&b, "rename", c.Rename, false)
		b.WriteString(">\n")
		elem(&b, "      ", "old", c.Old)
		elem(&b, "      ", "new", c.New)
		elem(&b, "      ", "reason", c.Reason)
		b.WriteString("    </change>\n")
	}
	b.WriteString("  </changes>\n")
	if s := r.Script; s != nil {
		b.WriteString(`  <script`)
		attr(&b, "engine", s.Engine, true)
		b.WriteString(` executable="` + strconv.Itoa(s.Executable) + `" disabled="` + strconv.Itoa(s.Disabled) + `">` + "\n")
		notes(&b, "    ", s.Notes)
		for _, st := range s.Statements {
			b.WriteString(`    <statement`)
			attr(&b, "kind", st.Kind, true)
			attr(&b, "class", st.Class, true)
			if st.Disabled {
				b.WriteString(` disabled="true"`)
			}
			if len(st.Changes) > 0 {
				ids := make([]string, len(st.Changes))
				for i, id := range st.Changes {
					ids[i] = strconv.Itoa(id)
				}
				b.WriteString(` changes="` + strings.Join(ids, " ") + `"`)
			}
			b.WriteString(">\n")
			elem(&b, "      ", "comment", st.Comment)
			elem(&b, "      ", "sql", st.SQL)
			b.WriteString("    </statement>\n")
		}
		b.WriteString("  </script>\n")
	}
	b.WriteString("</report>\n")
	return []byte(b.String())
}

func notes(b *strings.Builder, indent string, list []string) {
	if len(list) == 0 {
		return
	}
	b.WriteString(indent + "<notes>\n")
	for _, n := range list {
		elem(b, indent+"  ", "note", n)
	}
	b.WriteString(indent + "</notes>\n")
}

func attr(b *strings.Builder, name, value string, always bool) {
	if value == "" && !always {
		return
	}
	b.WriteString(" " + name + `="` + escape(value, true) + `"`)
}

func elem(b *strings.Builder, indent, name, text string) {
	if text == "" {
		return
	}
	b.WriteString(indent + "<" + name + ">" + escape(text, false) + "</" + name + ">\n")
}

// escape zapisuje tekst dla XML 1.0: znaki sterujące poza tabulacją i końcami wiersza oraz niepoprawne UTF-8
// stają się U+FFFD; w atrybucie odstępy inne niż spacja są odwołaniami, żeby czytnik ich nie zamienił na spacje.
func escape(s string, attribute bool) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '&':
			b.WriteString("&amp;")
		case r == '<':
			b.WriteString("&lt;")
		case r == '>':
			b.WriteString("&gt;")
		case r == '"' && attribute:
			b.WriteString("&quot;")
		case r == '\t' && attribute:
			b.WriteString("&#9;")
		case r == '\n' && attribute:
			b.WriteString("&#10;")
		case r == '\r':
			b.WriteString("&#13;")
		case r == '\t' || r == '\n':
			b.WriteRune(r)
		case r < 0x20 || r == 0xFFFE || r == 0xFFFF || r == 0xFFFD:
			b.WriteRune(0xFFFD)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
