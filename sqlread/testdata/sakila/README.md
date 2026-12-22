# Sakila

The schema scripts of the Sakila sample database in the three flavours of SQL the importer reads. They hold
what real scripts hold besides tables: views, triggers, functions, procedures, enum and domain types,
partitions, and a temporary table inside a procedure.

- Source: https://github.com/jOOQ/sakila, commit `e089a5b1ec9af0df7a9c6a5d47d49fa1736a4e84`. The scripts are
  Copyright (c) 2006, MySQL AB (BSD License, in the header of the SQLite and MySQL files); the ports are
  Copyright (c) 2021, jOOQ Object Oriented Querying (BSD 2-Clause License, `LICENSE` here, from the same commit).
- Taken on 2026-12-21; the files are unchanged.

| File here | Original | SHA-256 |
|---|---|---|
| `sqlite.sql` | `sqlite-sakila-db/sqlite-sakila-schema.sql` | `b1db76b3a5192f98493901a9ac40fecb9dba918feb5604b7ef6b74230a385f12` |
| `mysql.sql` | `mysql-sakila-db/mysql-sakila-schema.sql` | `f2c41c3bf6d6c239941b4f98fb37afad21f6be12b82bf586202529a793ccc2ee` |
| `postgresql.sql` | `postgres-sakila-db/postgres-sakila-schema.sql` | `eaa8cfc2fd358e70617d31ed3638196982944749929f02e90b980457855bfa48` |
