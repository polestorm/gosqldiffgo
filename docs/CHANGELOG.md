# Changelog

Versions follow semantic versioning. In 0.x the API may change; an incompatible change needs a decision record in
`docs/adr/`. Release tags are signed from the first one on.

## Unreleased

Nothing yet.

## v0.1.1 (2026-12-24)

One fix in the reader. The tag is signed.

- 2026-12-24: fixed in `sqlread`: a quoted name with a doubled quote inside (`"a""b"`, `` `c``d` ``) was cut at
  the first of the two, so the column `a"b` was read as a column `a` of an unknown type `b`. The name is now read
  whole, wherever a name stands (table, column, index, key, reference). Reported by goslogicgo. Checked on
  SQLite, MySQL and PostgreSQL (`tools/enginetest`: `Test…QuotedNames`).

## v0.1.0 (2026-12-23)

The first release. The tag is signed.

- 2026-12-23: the repository is set up: scope and acceptance criteria (ADR 0001), the plan, the provenance rules.
- 2026-12-23: package `schema`: the model of a schema, the types of the three engines in canonical form
  (`ParseNative`, `NativeFor`, `SameType`, `Resolve`), `Validate`.
- 2026-12-23: package `sqlread`: the reader of scripts for SQLite, MySQL and PostgreSQL, with notes on everything
  it skips; the Chinook and Sakila scripts as its corpus.
- 2026-12-23: package `diff`: the list of changes between two schemas, each with a code and a class (safe, data,
  destructive); thirteen pairs of schemas with golden lists for the three engines.
- 2026-12-23: package `ddl`: `Create` writes a schema and `Alter` writes the script for a list of changes, for
  PostgreSQL, MySQL and SQLite (with a table rebuild where `ALTER TABLE` is not enough); destructive changes are
  comments unless allowed. `diff.Result.Patch` gives the schema a partial script leads to.
- 2026-12-23: package `livedb`: `Read` reads the schema of a live database through `database/sql`, `Apply` runs
  a script on one connection and rolls back on failure. `tools/enginetest` proves both on SQLite; the MySQL and
  PostgreSQL tests there wait for a connection in the environment and have not been run yet.
- 2026-12-23: `schema.Normalize` (what an engine does on its own: primary key columns, the SQLite row number);
  `schema.Resolve` drops default expressions, expression indexes and checks with casts written for another
  engine, and renames indexes whose names collide where the engine needs them unique in the schema.
- 2026-12-23: package `report`: the changes and the script as one Go structure and as an XML document with a
  schema (`report/report.xsd`, namespace `urn:polestorm:gosqldiffgo:report:1`); `tools/xsdcheck` validates the
  documents with goxsdgo.
- 2026-12-23: command `sqldiff` (module `cmd/sqldiff`): two scripts, or a script and a database, to a script,
  a list of changes or a report. It only reads databases.
- 2026-12-23: fuzzer `ddl.FuzzAlter` over the whole path (reader, comparison, script); it found that
  `diff.Result.Patch` kept the old spelling of a type when only the numbering by the database changed. Fixed.
- 2026-12-23: trial in a copy of goslogicgo (`docs/trial-goslogicgo/`): its `sqldb.Create` replaced by
  `ddl.Create`, an existing SQLite database upgraded with `diff`, `ddl` and `livedb`, its script reader compared
  with `sqlread`.
- 2026-12-23: `diff.Result.Patch` takes the spelling of a column type from the new schema when the engine sees
  both spellings as the same type (found by the first fuzzing campaign).
- 2026-12-23: README in the layout of the family, with a table of features (no numbers, no comparison yet) and
  a runnable example in package `ddl`.
- 2026-12-23: two fixes from fuzzing: the reader no longer panics on a column type with an unterminated `[`;
  a foreign key that names no target columns and whose target cannot be resolved is the same key as one that
  names them.
- 2026-12-23: `diff`: an old foreign key without target columns whose table only the new schema defines is
  compared by the primary key that table gets (found by `ddl.FuzzAlter`).
- 2026-12-23: `diff.Result.Patch` removes every copy of a unique constraint that is written more than once (found
  by `ddl.FuzzAlter`).
- 2026-12-23: `diff`: an old foreign key without target columns is compared by the primary key its table has in
  the new schema, also when that key changes (found by `ddl.FuzzAlter`).
- 2026-12-23: first run on live MySQL (9.6.0) and PostgreSQL (19.0) servers, and what it found: conditions the
  servers rewrite are recognised (`_utf8mb4'x'`, `~~` for `like`, `= ANY (ARRAY[…])` for `in`); a default MySQL
  gives back as `(_utf8mb4'G')` is read as text; MySQL sets a default of the current moment with `MODIFY COLUMN`;
  a schema carried over to MySQL loses indexes on `text` columns and `SET NULL` on columns that are not null,
  with a note for each.
- 2026-12-23: `ddl.Options.SQLiteVersion` (`sqldiff -sqlite-version`): with the version of the SQLite library
  given, the script changes a table in place where that version can (`DROP COLUMN` from 3.35.0; `NOT NULL` and
  `CHECK` from 3.53.0) and rebuilds it otherwise. **Changed:** without a version a dropped column now rebuilds
  the table. `livedb.Version` gives the version of the engine behind a connection.
- 2026-12-23: the server tests run every pair with rows too.
- 2026-12-23: the collation of a column is part of the model (`schema.Column.Collation`): a change of it is
  `change.column-collation`, class data, and the script makes it on all three engines.
  `diff.Options.KeepCollation` (`sqldiff -keep-collation`) keeps the old collation where the new schema names
  none. **Changed:** `COLLATE` is no longer in `Column.Extra`, and a new schema without it now means the default
  collation.
- 2026-12-23: the comparison with Atlas, sqldef, Skeema and migra: `tools/compare`, `docs/methodology.md`,
  `docs/comparison-raw.txt`, and the table in the README.
