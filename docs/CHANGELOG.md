# Changelog

Versions follow semantic versioning. In 0.x the API may change; an incompatible change needs a decision record in
`docs/adr/`. Release tags are signed from the first one on.

## Unreleased

- 2026-12-23: the repository is set up: scope and acceptance criteria (ADR 0001), the plan, the provenance rules.
- 2026-12-23: package `schema`: the model of a schema, the types of the three engines in canonical form
  (`ParseNative`, `NativeFor`, `SameType`, `Resolve`), `Validate`.
- 2026-12-23: package `sqlread`: the reader of scripts for SQLite, MySQL and PostgreSQL, with notes on everything
  it skips; the Chinook and Sakila scripts as its corpus.
- 2026-12-23: package `diff`: the list of changes between two schemas, each with a code and a class (safe, data,
  destructive); thirteen pairs of schemas with golden lists for the three engines.
