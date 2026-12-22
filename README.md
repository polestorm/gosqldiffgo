# gosqldiffgo

Compares two versions of a database schema and says what changed: as a list of changes with their risk, as a
script of `ALTER` statements for the chosen engine, and as a report other tools can read. Written for SQLite,
MySQL and PostgreSQL. Pure Go, no cgo; the library links no database driver.

**Status: planning (2026-12-23). There is no code yet and no measurement.** No number about gosqldiffgo appears
in this file until a tool in this repository has produced it from public input.

What it is meant to do:

| | planned |
|---|---|
| Read a schema from a script of `CREATE` statements written for SQLite, MySQL or PostgreSQL | first version |
| Read a schema from a live database, through `database/sql` and the caller's driver | first version |
| List the changes between two schemas, each marked safe, needing data, or destructive | first version |
| Write the script that changes the old schema into the new one, for each of the three engines | first version |
| Rebuild a SQLite table where its `ALTER TABLE` cannot make the change | first version |
| Report the changes as XML with a schema, for tools that update forms and programs | first version |
| Renamed tables and columns | reported as removed and added; hints later |
| Views, triggers, functions, procedures | not compared; listed in the report |

This is a list of intentions, not a comparison with other tools. A comparison will be added, with its corpus
and method, when there is something to measure.

## Documentation

- what we build and how we will know it is done: [docs/adr/0001-scope-and-acceptance.md](docs/adr/0001-scope-and-acceptance.md) (in Polish)
- the stages: [docs/roadmap.md](docs/roadmap.md) (in Polish)
- what we may read and what we may not: [docs/provenance.md](docs/provenance.md)
- decisions still open: [docs/adr/open-questions.md](docs/adr/open-questions.md) (in Polish)

## License

Apache License 2.0, see [LICENSE](LICENSE) and [NOTICE](NOTICE).
