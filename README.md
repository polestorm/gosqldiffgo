# gosqldiffgo

Compares two versions of a database schema and says what changed: as a list of changes with their risk, as a
script of `ALTER` statements for the chosen engine, and as a report other tools can read. Written for SQLite,
MySQL and PostgreSQL, from the engines' own documentation. Pure Go, no cgo, no dependencies; the library links
no database driver.

How often each tool brought a database from the old schema to the new one, on the 12 pairs of schemas in
`testdata/pairs`, judged by the engine's own catalogue[^method]:

| Tasks reached, of 12 | gosqldiffgo | Atlas | sqldef | Skeema | migra |
|---|---|---|---|---|---|
| SQLite, empty database | 🥇 12 | 🥈 11 | 🥉 5 | – | – |
| SQLite, with rows[^rows] | 🥇 11 | 🥈 10 | 🥉 5 | – | – |
| MySQL, empty database | 🥇 12 | 🥇 12 | 10 | 🥇 12 | – |
| MySQL, with rows | 🥇 12 | 🥇 12 | 10 | 🥇 12 | – |
| PostgreSQL, empty database | 🥈 11[^unique] | 🥈 11 | 🥈 11 | – | 🥇 12 |
| PostgreSQL, with rows[^rows] | 🥈 10[^unique] | 🥈 10 | 🥈 10 | – | 🥇 11 |

A dash means the tool does not work with that engine. Measured 2026-12-23 at commit `fb09bdf` with Atlas
v1.4.9, sqldef 3.11.32, Skeema 1.14.2 and migra 3.0, on SQLite 3.53.3, MySQL 9.6.0 and PostgreSQL 19.0; every
line of the run is in [docs/comparison-raw.txt](docs/comparison-raw.txt). The pairs hold tables, columns, keys,
checks and indexes only: the other tools also handle kinds of objects this library does not compare (views,
triggers, routines), and that is not measured.

[^method]: Every tool gets the same two databases and is told to allow destructive changes; the result is read
    from the engine's catalogue, not by any of the tools. Method, versions, how the tools were installed and
    what is left out: [docs/methodology.md](docs/methodology.md). The program: [tools/compare](tools/compare).
[^rows]: One pair adds a column that may not be empty and has no default. With rows in the table SQLite and
    PostgreSQL refuse that whoever writes it, so 11 is the best possible result there.
[^unique]: gosqldiffgo takes a unique index and a unique constraint on the same columns as one thing, so in the
    pair `08-unique-check` it leaves an index where the target has a constraint. PostgreSQL's catalogue tells
    them apart and the judge follows the catalogue.

What gosqldiffgo does, and what it does not:

| | gosqldiffgo |
|---|---|
| Read a schema from a script of `CREATE` statements (SQLite, MySQL, PostgreSQL dialects) | yes, with a note for everything it skips |
| Read a schema from a live database, through `database/sql` and the caller's driver | yes; proven on SQLite, MySQL and PostgreSQL |
| Build a schema in code, with engine-neutral types | yes |
| List the changes, each with a stable code and a class: safe, data, destructive | yes |
| Write the script that turns the old schema into the new one | yes, for the three engines; destructive changes are comments unless allowed |
| Change a SQLite table in place where the version of the library can, and rebuild it where it cannot | yes, keeping rows, indexes, triggers and views |
| Run the script on a connection and roll back on failure | yes (`livedb.Apply`); MySQL has no transaction for schema changes |
| Report as XML with a schema (XSD) | yes |
| Compare a script for one engine with a database of another | yes, on the neutral types |
| Collation of a column, condition of a partial index | compared |
| Renamed tables and columns | no: reported as removed and added, with a hint when the pair is obvious |
| Views, functions, procedures, sequences, partitions | not compared; listed as skipped |
| Comments, character sets, table options | kept when a column or table is rewritten, not compared |
| Column order | not compared |
| MariaDB, SQL Server, Oracle | no |

## Why gosqldiffgo

- **A program can decide on its own.** Every change has a class. A list in which everything is `safe` can be
  applied without a person; anything that depends on the rows (`data`) or loses them (`destructive`) is named,
  with the reason.
- **Nothing is dropped behind your back.** A destructive change is written into the script as a comment until
  the caller allows it. A rename is never guessed.
- **One reader for scripts and databases.** A live schema is read the way the engine writes it down and passed
  through the same reader as a script, so a database and the script it was made from compare as equal.
- **Deterministic.** The same input gives the same list, script and report, byte for byte. The report holds no
  time and no host name.
- **No dependencies.** The library imports only the standard library. Drivers live in the command and in the
  test modules.

## Contents

| Package | What it holds |
|---|---|
| `schema` | the model of a schema, the types of the three engines, `Validate`, `Resolve` |
| `sqlread` | the reader of scripts |
| `diff` | `Compare`, the changes with codes and classes, `Patch` |
| `ddl` | `Create` and `Alter`: the scripts |
| `livedb` | `Read` from a live database, `Apply` a script |
| `report` | the report as a Go structure and as XML, `report.xsd` |
| `cmd/sqldiff` | the command (its own module, with drivers) |

## Usage

```go
old, _ := sqlread.Read(oldScript, sqlread.Options{Engine: schema.PostgreSQL})
new, _ := sqlread.Read(newScript, sqlread.Options{Engine: schema.PostgreSQL})

res := diff.Compare(old.Schema, new.Schema, diff.Options{})
for _, c := range res.Changes {
	fmt.Println(c) // safe change.column-add customer.email: text(120) [character varying(120)]
}

script, _ := ddl.Alter(res, ddl.Options{})
fmt.Print(script)
```

A live database against the schema a program wants, applied only when it is safe:

```go
live, err := livedb.Read(ctx, db, schema.SQLite) // db is a *sql.DB the caller opened
res := diff.Compare(live.Schema, wanted, diff.Options{})
if res.Class() == diff.Safe {
	script, _ := ddl.Alter(res, ddl.Options{SafeOnly: true})
	err = livedb.ApplyDB(ctx, db, script)
}
```

The command:

```
sqldiff old.sql new.sql                          # the script, for the engine of old.sql
sqldiff -engine postgresql -format list old.sql new.sql
sqldiff -format report sqlite:app.db schema.sql  # a database against a script, as XML
```

`sqldiff` only reads databases; it never runs the script it writes. Its exit status is 0 when the schemas do
not differ, 1 when they do, 2 on failure.

The codes of errors, notes and changes are listed in [docs/errors.md](docs/errors.md).

## Status

Version v0.1.0 (2026-12-23), the first release; the tag is signed. In 0.x the API may still change.

- Proven on real engines: SQLite 3.53.3, MySQL 9.6.0 and PostgreSQL 19.0 (one local server each). Every pair
  of the test corpus is created, changed by the generated script, read back and compared, with and without
  rows. Older servers and MariaDB have not been tried.
- A server may still spell a check condition in a way the comparison does not recognise;
  `diff.Options.CheckByName` exists for that.
- For SQLite the script rebuilds a table unless it is told the version of the library that will run it
  (`ddl.Options.SQLiteVersion`, `sqldiff -sqlite-version`): `DROP COLUMN` needs 3.35.0, `NOT NULL` and `CHECK`
  changes need 3.53.0. Changes of a type, a default or a key always rebuild the table.
- The classes are a judgement about types and constraints, not about your rows: a `data` change may succeed or
  fail depending on what the table holds.
- A MySQL script cannot be rolled back as a whole: MySQL ends the transaction at every schema change.
- The collation of a column is compared; comments, `CHARACTER SET`, `ON UPDATE` and table options are kept when
  a column or a table is rewritten but a change of them alone is not reported, so they cannot be removed with
  this library.
- Fuzzing: v0.1.0 was tagged while the campaign on its code was still running (the owner's decision; a finding
  becomes v0.1.1). Earlier commits had 24 core hours a fuzzer without a finding.
  [docs/test-log.md](docs/test-log.md) has every campaign and what it found.

## The test corpus

- `sqlread/testdata`: the Chinook and Sakila sample schemas as scripts for the three engines (six scripts;
  licences in [NOTICE](NOTICE)), with golden readings.
- `testdata/pairs`: thirteen pairs of schemas (`old.sql`, `new.sql`, rows in `data.sql`), each with the golden
  list of changes, the golden scripts and the golden report for the three engines.
- `tools/enginetest`: the proof on engines; `tools/xsdcheck`: the reports against `report/report.xsd`.

Dated results: [docs/testing.md](docs/testing.md).

## How the comparison was measured

One program, [tools/compare](tools/compare), makes two databases for every pair of schemas and engine, asks
each tool to turn the first into the second, and then compares what the engine's catalogue says about both. It
judges whether the target was reached and whether the rows are still there; it does not measure speed, and it
tells every tool to allow destructive changes, so it says nothing about how a tool protects data.
[docs/methodology.md](docs/methodology.md) has the rules of the judge, the versions, the commands and what is
left out; [docs/comparison-raw.txt](docs/comparison-raw.txt) is the run the table quotes.

## Documentation

- scope and acceptance criteria: [docs/adr/0001-scope-and-acceptance.md](docs/adr/0001-scope-and-acceptance.md) (in Polish)
- design decisions: [docs/adr/0002-library-design.md](docs/adr/0002-library-design.md) (in Polish)
- decisions still open: [docs/adr/open-questions.md](docs/adr/open-questions.md) (in Polish)
- the stages: [docs/roadmap.md](docs/roadmap.md) (in Polish)
- codes: [docs/errors.md](docs/errors.md)
- what we read and what we do not: [docs/provenance.md](docs/provenance.md)
- changes: [docs/CHANGELOG.md](docs/CHANGELOG.md); tests of releases and fuzzing: [docs/test-log.md](docs/test-log.md)

## License

Apache License 2.0, see [LICENSE](LICENSE) and [NOTICE](NOTICE).
