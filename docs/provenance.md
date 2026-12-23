# Provenance

gosqldiffgo is written from public specifications and from the documented behaviour of the three engines.

## Sources we write from

- SQLite: the documentation at https://www.sqlite.org/lang.html, in particular `CREATE TABLE`, `CREATE INDEX` and
  `ALTER TABLE` (https://www.sqlite.org/lang_altertable.html, with the table rebuild procedure in its section
  "Making Other Kinds Of Table Schema Changes"), and the schema table (https://www.sqlite.org/schematab.html).
- MySQL: the Reference Manual, chapters "Data Definition Statements" and "INFORMATION_SCHEMA Tables".
- PostgreSQL: the documentation, chapters "SQL Commands" (`CREATE TABLE`, `ALTER TABLE`, `CREATE INDEX`),
  "System Catalogs" and "The Information Schema".
- ISO/IEC 9075 (SQL) as described by those manuals.
- The engines themselves, run as black boxes: what a statement does is checked by running it.

## Our own earlier code

The reader of database scripts starts from package `sqlimport` of goslogicgo (same owner, Apache 2.0), written
in December 2026 from the manuals above. Taken on 2026-12-23 from goslogicgo commit `6813a74`: the way the script
is cut into statements and tokens and the engine is detected (`sqlimport/sqlimport.go`, now `sqlread/scan.go`),
and the knowledge of what the three engines need in `CREATE TABLE` (`sqldb/create.go`). The reader itself
(`sqlread/read.go`) and the model (`schema`) are new: see `docs/adr/0002-library-design.md`, point 7. The tests of
the repository layout and of the coverage of requirements (`internal/project`) come from the same commit.

## Implementations we do not read

Tools that compare schemas or write migrations may be run as black boxes, with the owner's consent to install
them, but their source code, tests and generated-statement templates are not read and not copied: Atlas
(ariga.io), sqldef, Skeema, migra, pg-schema-diff (Stripe), Liquibase, Flyway, Alembic, Django migrations,
Redgate SQL Compare, apgdiff, schemalex, dbmate, golang-migrate, gh-ost, pt-online-schema-change, and the
schema-diff code of ORMs (GORM, ent, Prisma, Doctrine, Hibernate). The list grows when another one is found.

## Test data

Every borrowed script is listed here and in `NOTICE` with its source, commit, checksum and licence.

- `sqlread/testdata/chinook`: the schema part of the Chinook sample database in three dialects, MIT License;
  source, commit and checksums in `sqlread/testdata/chinook/README.md`. Copied from goslogicgo
  (`sqlimport/testdata/chinook`, commit `6813a74`), unchanged.
- `sqlread/testdata/sakila`: the schema scripts of the Sakila sample database in three dialects, BSD License
  and BSD 2-Clause License; source, commit and checksums in `sqlread/testdata/sakila/README.md`. Copied from
  goslogicgo (`sqlimport/testdata/sakila`, commit `6813a74`), unchanged.

## Tools run as black boxes

Installed with the owner's consent of 2026-12-23 and run by `tools/compare` as programs only: Atlas, sqldef
(`mysqldef`, `psqldef`, `sqlite3def`), Skeema and migra, in the versions listed in
[methodology.md](methodology.md). What was looked at: their command-line help and what they print. Their
source code, tests and documentation of internals were not read.
