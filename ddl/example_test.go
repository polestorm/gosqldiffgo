package ddl_test

import (
	"fmt"

	"github.com/polestorm/gosqldiffgo/ddl"
	"github.com/polestorm/gosqldiffgo/diff"
	"github.com/polestorm/gosqldiffgo/schema"
	"github.com/polestorm/gosqldiffgo/sqlread"
)

// Two versions of a schema, the list of changes and the script for PostgreSQL. The dropped column is
// destructive, so the script keeps it as a comment.
func Example() {
	old, _ := sqlread.Read([]byte(`create table customer (id integer primary key, name varchar(40) not null, fax varchar(20));`),
		sqlread.Options{Engine: schema.PostgreSQL})
	new, _ := sqlread.Read([]byte(`create table customer (id integer primary key, name varchar(80) not null, email varchar(120));
		create index customer_email on customer (email);`), sqlread.Options{Engine: schema.PostgreSQL})

	res := diff.Compare(old.Schema, new.Schema, diff.Options{})
	for _, c := range res.Changes {
		fmt.Println(c)
	}
	fmt.Println("class:", res.Class())

	script, _ := ddl.Alter(res, ddl.Options{})
	fmt.Print(script)
	// Output:
	// safe change.column-add customer.email: text(120) [character varying(120)]
	// destructive change.column-drop customer.fax: text(20) [character varying(20)]
	// safe change.column-type customer.name: text(40) [character varying(40)] -> text(80) [character varying(80)]
	// safe change.index-add customer.customer_email: customer_email (email)
	// class: destructive
	// BEGIN;
	// -- safe change.column-add customer.email: text(120) [character varying(120)]
	// ALTER TABLE "customer" ADD COLUMN "email" CHARACTER VARYING(120);
	// -- safe change.column-type customer.name: text(40) [character varying(40)] -> text(80) [character varying(80)]
	// ALTER TABLE "customer" ALTER COLUMN "name" TYPE CHARACTER VARYING(80);
	// -- destructive change.column-drop customer.fax: text(20) [character varying(20)]
	// -- not executed: destructive changes are not allowed
	// -- ALTER TABLE "customer" DROP COLUMN "fax";
	// -- safe change.index-add customer.customer_email: customer_email (email)
	// CREATE INDEX "customer_email" ON "customer" ("email");
	// COMMIT;
}
