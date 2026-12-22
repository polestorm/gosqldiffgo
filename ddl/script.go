package ddl

import (
	"strings"

	"github.com/polestorm/gosqldiffgo/diff"
	"github.com/polestorm/gosqldiffgo/schema"
)

// The kinds of statements in a script.
const (
	Plain    = ""         // an ordinary statement
	Begin    = "begin"    // starts the transaction
	Commit   = "commit"   // ends it
	Pragma   = "pragma"   // a setting of the connection that must be issued outside the transaction (SQLite)
	Verify   = "verify"   // a query that must return no rows; a row means the script has to be rolled back
	Rollback = "rollback" // not written by the library; named here for programs that run scripts
)

// Statement is one statement of a script.
type Statement struct {
	SQL  string // without the final semicolon; may be empty for a disabled change that has no statement of its own
	Kind string // one of the kinds above
	// Comment explains the statement: the change it makes, or why it is there.
	Comment string
	// Class is the class of the change the statement belongs to.
	Class diff.Class
	// Disabled says that the statement is not to be executed: its change was not allowed by the options. In the
	// text of the script it is a comment.
	Disabled bool
	// Changes are the changes the statement carries out.
	Changes []*diff.Change
}

// Script is a list of statements for one engine, in the order in which they must run.
type Script struct {
	Engine     schema.Engine
	Statements []Statement
	// Notes say what a person should know before running the script: that MySQL does not roll back, that a
	// constraint name was assumed, that an attribute outside the model changes.
	Notes []string
}

func (s *Script) add(st Statement) { s.Statements = append(s.Statements, st) }

func (s *Script) note(text string) {
	for _, n := range s.Notes {
		if n == text {
			return
		}
	}
	s.Notes = append(s.Notes, text)
}

// Empty reports whether the script has nothing to execute.
func (s *Script) Empty() bool {
	for _, st := range s.Statements {
		if !st.Disabled && st.SQL != "" && st.Kind == Plain {
			return false
		}
	}
	return true
}

// Disabled returns the number of statements that are written as comments because their change was not allowed.
func (s *Script) Disabled() int {
	n := 0
	for _, st := range s.Statements {
		if st.Disabled {
			n++
		}
	}
	return n
}

// String writes the script as text: notes and explanations as comments, every statement ended with a
// semicolon, disabled statements commented out. The same script always gives the same bytes.
func (s *Script) String() string {
	var b strings.Builder
	comment := func(text string) {
		for _, line := range strings.Split(text, "\n") {
			b.WriteString("-- " + line + "\n")
		}
	}
	for _, n := range s.Notes {
		comment("note: " + n)
	}
	if len(s.Notes) > 0 {
		b.WriteString("\n")
	}
	for _, st := range s.Statements {
		if st.Comment != "" {
			comment(st.Comment)
		}
		switch {
		case st.SQL == "":
		case st.Disabled:
			comment(st.SQL + ";")
		default:
			b.WriteString(st.SQL + ";\n")
		}
	}
	return b.String()
}
