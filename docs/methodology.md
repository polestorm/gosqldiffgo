# How the comparison is measured

The table in the README comes from one program, [tools/compare](../tools/compare), and one input, the pairs of
schemas in [testdata/pairs](../testdata/pairs). Everything needed to repeat it is in this repository; the other
tools are installed as their authors publish them. The raw result of the run the README quotes is
[comparison-raw.txt](comparison-raw.txt).

## The task

A pair is two schemas, `old.sql` and `new.sql`, and rows for the old one (`data.sql`). For a pair and an engine:

1. database **B** is made from the new schema and database **A** from the old one. Both are written for the
   engine by `ddl.Create` of this library, so every candidate starts from the same two databases and no
   candidate has to parse a script in a spelling it may not know;
2. the candidate is asked to change A so that it has the schema of B, **with destructive changes allowed**
   (the question is whether the tool can reach the target, not whether it protects data; what each tool does
   to protect data is in the feature table of the README, without numbers);
3. the judge asks the engine's own catalogue about A and B and compares the answers.

Each task is run twice: on an empty A and on A with the rows of the pair. With rows, a task counts as reached
only when every table that both schemas have still holds the same number of rows.

There are 12 pairs. `13-same` is left out: it is one schema spelled in two ways (upper and lower case names,
a unique constraint against a unique index), where the right answer is a matter of definition.
`03-add-columns` adds a column that may not be empty and has no default: with rows, PostgreSQL and SQLite refuse
that change whoever writes it, so there the best possible result is 11 of 12. MySQL fills such a column with an
empty value and accepts it.

## The judge

It reads, from the engine and not from any candidate:

- **MySQL**: `information_schema.columns` (type, nullability, default, extra, collation), `statistics` (indexes
  as lists of columns), `key_column_usage` with `referential_constraints` (foreign keys and their actions),
  `check_constraints`;
- **PostgreSQL**: `information_schema.columns` (type, length, precision, nullability, default, identity,
  collation), `pg_get_constraintdef` for primary keys, unique constraints, foreign keys and checks,
  `pg_get_indexdef` for indexes that stand behind no constraint;
- **SQLite**: `pragma_table_info`, `pragma_index_list` with `pragma_index_info`, `pragma_foreign_key_list`, and
  the conditions of `CHECK` taken from the text of the table.

Left out, for every candidate alike: names of constraints and indexes and the order of columns (a tool is free
in them), the length in the declared type of a SQLite column (SQLite ignores it; without this rule Atlas would
fail almost every SQLite task), and the spelling of a numeric default (`1.0` and `1`; without this rule
gosqldiffgo and sqldef would fail one PostgreSQL task). A unique index and a unique constraint are **not** taken
as the same in PostgreSQL, because its catalogue tells them apart; gosqldiffgo treats them as one by design and
loses a task for it.

An outcome is one of: `reached` (the catalogues agree and no rows are gone), `differs` (the candidate finished
but the catalogues differ), `failed` (the candidate or the engine reported an error and the catalogues
differ), `rows lost`.

## The candidates

| Candidate | Version | Installed with | Engines | How it is run |
|---|---|---|---|---|
| gosqldiffgo | the commit named in the raw result | this repository | SQLite, MySQL, PostgreSQL | in the process: `livedb.Read` of A and B, `diff.Compare`, `ddl.Alter` with `Destructive` (and `SQLiteVersion` of the driver), `livedb.ApplyDB` |
| Atlas | v1.4.9-cec5078-canary | `brew install ariga/tap/atlas` | SQLite, MySQL, PostgreSQL | `atlas schema apply --url A --to B --auto-approve --skip-lock` (PostgreSQL with `search_path=public`) |
| sqldef | 3.11.32 | `brew install sqldef/sqldef/mysqldef sqldef/sqldef/psqldef sqldef/sqldef/sqlite3def` | SQLite, MySQL, PostgreSQL | `…def B --export`, then `…def A --apply --enable-drop` with that text as the desired schema |
| Skeema | 1.14.2-community | `brew install skeema/tap/skeema` | MySQL | `skeema init` from B, the schema name in `.skeema` changed to A, `skeema push --allow-unsafe --temp-schema sqldiff_test_skeema_tmp` |
| migra | 3.0.1663481299 | `python3 -m venv V && V/bin/pip install migra psycopg2-binary "setuptools<81"` (Python 3.15.3) | PostgreSQL | `migra --unsafe --schema public A B` writes a script (addresses with `postgresql+psycopg2://`); the program runs that script on A as one command |

Every tool gets the desired schema in the way it is made for: Atlas and migra compare two live databases,
sqldef and Skeema first export B with their own command and then apply that export. Nothing is tuned for a
pair. The source code of the other tools was not read (see [provenance.md](provenance.md)).

## Environment of the quoted run

- MacBook Air, Apple M4, macOS (Darwin 27.0.0), Go 1.26.6 darwin/arm64;
- SQLite 3.53.3 (the library inside `modernc.org/sqlite` v1.56.0 for gosqldiffgo and the judge; Atlas and sqldef
  bring their own), MySQL 9.6.0 and PostgreSQL 19.0 from Homebrew, default configuration, on the same machine;
- one run. The outcome does not depend on timing, so there is no statistic: a repeated run must give the same
  lines.

## What is not measured

- **Speed and size.** The tasks take milliseconds and say nothing about large schemas.
- **Safety by default.** Every candidate was told to allow destructive changes. gosqldiffgo's own claim, that
  it classifies each change and leaves destructive ones as comments unless asked, is tested in its own tests,
  not here.
- **Views, triggers, routines, sequences, partitions, other schemas.** gosqldiffgo does not compare them, and
  the pairs do not contain them. Atlas, Skeema and migra handle more kinds of objects than this library.
- **Other versions** of the engines and of the tools, and MariaDB.

## Repeating it

```
cd tools/compare
SQLDIFF_TEST_MYSQL='user:password@tcp(127.0.0.1:3306)/' \
SQLDIFF_TEST_POSTGRES='postgres://user:password@127.0.0.1:5432/postgres' \
GOPROXY=off go run . -migra V/bin/migra
```

The accounts must be allowed to create and drop databases. The program touches only databases whose names
start with `sqldiff_test_`. When a result, a version or the method changes, the run is repeated with this
program and the numbers in the README are taken from the new raw result, not edited by hand.
