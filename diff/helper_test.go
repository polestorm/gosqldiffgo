package diff

import (
	"testing"

	"github.com/polestorm/gosqldiffgo/schema"
	"github.com/polestorm/gosqldiffgo/sqlread"
)

func readSQL(t testing.TB, src string, engine schema.Engine) *schema.Schema {
	t.Helper()
	res, err := sqlread.Read([]byte(src), sqlread.Options{Engine: engine})
	if err != nil {
		t.Fatal(err)
	}
	return res.Schema
}
