package report

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/polestorm/gosqldiffgo/ddl"
	"github.com/polestorm/gosqldiffgo/diff"
	"github.com/polestorm/gosqldiffgo/internal/testkit"
	"github.com/polestorm/gosqldiffgo/schema"
)

// Documents builds the report of every pair for every engine: with the default script. The tool tools/xsdcheck
// validates the same documents against the schema.
func documents(t *testing.T) map[string]*Report {
	t.Helper()
	out := map[string]*Report{}
	for _, p := range testkit.Pairs(t, "../testdata/pairs") {
		for _, e := range schema.Engines {
			res := diff.Compare(p.Old, p.New, diff.Options{Engine: e})
			sc, err := ddl.Alter(res, ddl.Options{})
			if err != nil {
				t.Fatal(err)
			}
			out[p.Name+"/report."+string(e)+".xml"] = New(res, sc)
		}
	}
	return out
}

// TestGolden: raport każdej pary dla każdego silnika ma wzorzec w testdata/pairs; dwa przebiegi dają te same
// bajty.
// REQ: REP-001 REP-003
func TestGolden(t *testing.T) {
	for name, r := range documents(t) {
		got := string(r.XML())
		testkit.Golden(t, "../testdata/pairs/"+name, got)
		if again := string(r.XML()); again != got {
			t.Errorf("%s: two runs differ", name)
		}
	}
}

// Struktury tylko do odczytu w teście: to, co zapisaliśmy, wraca z dokumentu.
type xmlReport struct {
	XMLName xml.Name `xml:"urn:polestorm:gosqldiffgo:report:1 report"`
	Version string   `xml:"version,attr"`
	Engine  string   `xml:"engine,attr"`
	Class   string   `xml:"class,attr"`
	Summary struct {
		Changes     int  `xml:"changes,attr"`
		Safe        int  `xml:"safe,attr"`
		Data        int  `xml:"data,attr"`
		Destructive int  `xml:"destructive,attr"`
		Unattended  bool `xml:"unattended,attr"`
	} `xml:"summary"`
	Notes   []string `xml:"notes>note"`
	Changes []struct {
		ID     int    `xml:"id,attr"`
		Code   string `xml:"code,attr"`
		Class  string `xml:"class,attr"`
		Table  string `xml:"table,attr"`
		Object string `xml:"object,attr"`
		Rename string `xml:"rename,attr"`
		Old    string `xml:"old"`
		New    string `xml:"new"`
		Reason string `xml:"reason"`
	} `xml:"changes>change"`
	Script *struct {
		Engine     string   `xml:"engine,attr"`
		Executable int      `xml:"executable,attr"`
		Disabled   int      `xml:"disabled,attr"`
		Notes      []string `xml:"notes>note"`
		Statements []struct {
			Kind     string `xml:"kind,attr"`
			Class    string `xml:"class,attr"`
			Disabled bool   `xml:"disabled,attr"`
			Changes  string `xml:"changes,attr"`
			Comment  string `xml:"comment"`
			SQL      string `xml:"sql"`
		} `xml:"statement"`
	} `xml:"script"`
}

// TestRoundTrip: dokument jest poprawnym XML i niesie te same dane co struktura; każda zmiana, którą skrypt
// wykonuje albo pomija, jest wskazana przez jakieś polecenie.
// REQ: REP-002
func TestRoundTrip(t *testing.T) {
	for name, r := range documents(t) {
		var x xmlReport
		if err := xml.Unmarshal(r.XML(), &x); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if x.Version != Version || x.Engine != r.Engine || x.Class != r.Class || x.Summary.Changes != len(r.Changes) ||
			x.Summary.Safe != r.Safe || x.Summary.Data != r.Data || x.Summary.Destructive != r.Destructive ||
			x.Summary.Unattended != r.CanApplyUnattended() || len(x.Changes) != len(r.Changes) || len(x.Notes) != len(r.Notes) {
			t.Errorf("%s: the head of the document differs from the report", name)
		}
		if r.Safe+r.Data+r.Destructive != len(r.Changes) {
			t.Errorf("%s: the classes do not add up", name)
		}
		for i, c := range r.Changes {
			g := x.Changes[i]
			if g.ID != c.ID || c.ID != i+1 || g.Code != c.Code || g.Class != c.Class || g.Table != c.Table || g.Object != c.Object ||
				g.Rename != c.Rename || g.Old != c.Old || g.New != c.New || g.Reason != c.Reason {
				t.Errorf("%s: change %d: %+v, want %+v", name, i+1, g, c)
			}
		}
		if x.Script == nil || len(x.Script.Statements) != len(r.Script.Statements) || x.Script.Executable != r.Script.Executable || x.Script.Disabled != r.Script.Disabled {
			t.Fatalf("%s: the script differs", name)
		}
		referred := map[int]bool{}
		for i, st := range r.Script.Statements {
			g := x.Script.Statements[i]
			if g.Kind != st.Kind || g.Class != st.Class || g.Disabled != st.Disabled || g.SQL != st.SQL || g.Comment != st.Comment {
				t.Errorf("%s: statement %d: %+v, want %+v", name, i+1, g, st)
			}
			for _, id := range st.Changes {
				referred[id] = true
			}
		}
		for _, c := range r.Changes {
			if !referred[c.ID] {
				t.Errorf("%s: no statement refers to change %d (%s %s.%s)", name, c.ID, c.Code, c.Table, c.Object)
			}
		}
	}
}

// TestEscape: znaki, których XML nie przyjmuje wprost, nie psują dokumentu, a tekst wraca taki sam.
// REQ: REP-002
func TestEscape(t *testing.T) {
	odd := "a <b> & \"c\" 'd'\n\tline ]]> end"
	r := &Report{Class: "safe", Notes: []string{odd, "bell\x07 and \xff bad"}, Changes: []Change{{ID: 1, Code: "change.table-add", Class: "safe", Table: odd, Object: "o\"<", New: odd}}}
	var x xmlReport
	if err := xml.Unmarshal(r.XML(), &x); err != nil {
		t.Fatalf("%v\n%s", err, r.XML())
	}
	if x.Notes[0] != odd || x.Changes[0].Table != odd || x.Changes[0].New != odd || x.Changes[0].Object != "o\"<" {
		t.Errorf("the text changed: %q %q", x.Notes[0], x.Changes[0].Table)
	}
	if x.Notes[1] != "bell\uFFFD and \uFFFD bad" {
		t.Errorf("characters outside XML: %q", x.Notes[1])
	}
	if x.Script != nil || x.Engine != "" || strings.Contains(string(r.XML()), "engine=") {
		t.Error("a report without a script and an engine has neither")
	}
	if !strings.Contains(XSD, `targetNamespace="`+Namespace+`"`) {
		t.Error("the schema and the namespace differ")
	}
}

// TestUnattended: program może sam wykonać zmiany tylko wtedy, gdy wszystkie są bezpieczne.
// REQ: REP-004
func TestUnattended(t *testing.T) {
	seen := map[bool]bool{}
	for name, r := range documents(t) {
		want := r.Class == "safe"
		if r.CanApplyUnattended() != want {
			t.Errorf("%s: unattended %v with class %s", name, r.CanApplyUnattended(), r.Class)
		}
		if want && r.Script.Disabled != 0 {
			t.Errorf("%s: a safe list has disabled statements", name)
		}
		seen[want] = true
	}
	if !seen[true] || !seen[false] {
		t.Error("the pairs must have both kinds")
	}
}
