package ddl

import (
	"os"
	"testing"

	"github.com/polestorm/gosqldiffgo/diff"
	"github.com/polestorm/gosqldiffgo/schema"
	"github.com/polestorm/gosqldiffgo/sqlread"
)

// FuzzAlter: dwa dowolne skrypty przechodzą całą drogę (czytnik, porównanie dla każdego silnika, skrypt) bez
// paniki; wynik jest deterministyczny; lista zmian wykonana w całości na starym schemacie daje nowy; schemat
// porównany z samym sobą nie daje zmian ani skryptu.
// REQ: SAFE-004
func FuzzAlter(f *testing.F) {
	for _, dir := range []string{"01-add-table", "05-column-types", "07-primary-key", "09-foreign-keys", "12-shop"} {
		old, _ := os.ReadFile("../testdata/pairs/" + dir + "/old.sql")
		new, _ := os.ReadFile("../testdata/pairs/" + dir + "/new.sql")
		f.Add(old, new, uint8(0))
		f.Add(new, old, uint8(1))
	}
	f.Add([]byte("create table t (a int primary key, b text default 'x', c int generated always as (a+1) stored, check (a>0));"),
		[]byte("create table t (a bigint, b varchar(3) not null unique, d int references t(a)); create index i on t (lower(b)) where a > 0;"), uint8(2))
	f.Add([]byte("create table `a``b` (`x y` int auto_increment primary key, e enum('a','b') default 'a') engine=innodb;"),
		[]byte("create table \"a\"\"b\" (\"x y\" serial primary key, e text default now());"), uint8(3))
	f.Fuzz(func(t *testing.T, oldSrc, newSrc []byte, which uint8) {
		if len(oldSrc)+len(newSrc) > 1<<16 {
			return
		}
		readEngine := append([]schema.Engine{""}, schema.Engines...)[int(which)%4]
		limits := sqlread.Options{Engine: readEngine, MaxBytes: 1 << 16, MaxTables: 50, MaxColumns: 100}
		oldRes, err := sqlread.Read(oldSrc, limits)
		if err != nil {
			return
		}
		newRes, err := sqlread.Read(newSrc, limits)
		if err != nil {
			return
		}
		for _, e := range schema.Engines {
			res := diff.Compare(oldRes.Schema, newRes.Schema, diff.Options{Engine: e})
			for _, opts := range []Options{{}, {Destructive: true}, {SafeOnly: true}} {
				sc, err := Alter(res, opts)
				if err != nil {
					t.Fatalf("%s: %v", e, err)
				}
				text := sc.String()
				again, _ := Alter(diff.Compare(oldRes.Schema, newRes.Schema, diff.Options{Engine: e}), opts)
				if again.String() != text {
					t.Fatalf("%s: two runs give different scripts", e)
				}
				if len(res.Changes) == 0 && !sc.Empty() {
					t.Fatalf("%s: no changes, but the script is not empty:\n%s", e, text)
				}
			}
			patched := res.Patch(nil)
			if left := diff.Compare(patched, res.New, diff.Options{Engine: e}); len(left.Changes) != 0 {
				t.Fatalf("%s: the old schema with every change applied differs from the new one:\n%s\nchanges:\n%s", e, left, res)
			}
			if same := diff.Compare(res.New, res.New, diff.Options{Engine: e}); len(same.Changes) != 0 {
				t.Fatalf("%s: a schema differs from itself:\n%s", e, same)
			}
			_ = Create(newRes.Schema, e).String()
		}
	})
}
