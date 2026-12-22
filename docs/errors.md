# Codes

Every error, note and change the library reports has a stable code. The texts next to the codes are English and
meant for a developer; a caller that shows them to users translates by code. The test `TestCodesDocumented`
keeps this list and the code in step.

## Errors of the model (package `schema`)

`schema.Validate` returns them as `*schema.Error`.

| Code | Meaning |
|---|---|
| `schema.no-name` | a table, a column or an index has no name |
| `schema.duplicate-table` | two tables have the same name (names are compared without regard to case) |
| `schema.duplicate-column` | two columns of a table have the same name |
| `schema.duplicate-index` | two indexes of a table have the same name |
| `schema.no-columns` | a table has no columns, or a key or an index names none |
| `schema.unknown-column` | a key, a constraint or an index names a column the table does not have |
| `schema.unknown-table` | a foreign key points to a table that is not in the schema |
| `schema.foreign-key` | the two sides of a foreign key have a different number of columns |
| `schema.auto` | more than one column of a table is numbered by the database |
| `schema.unknown-engine` | the engine is not `sqlite`, `mysql` or `postgresql` |

## Errors of the script reader (package `sqlread`)

`sqlread.Read` returns them as `*sqlread.Error`, with the line of the script.

| Code | Meaning |
|---|---|
| `sqlread.too-large` | the script is longer than `Options.MaxBytes` |
| `sqlread.syntax` | a `CREATE TABLE` the reader cannot follow: no table name, a list of columns that is not closed, an empty item, an item that does not start with a name. Guessing here could lose a table, so the reader stops |
| `sqlread.limit` | more tables, or more columns in one table, than the limits allow |
| `sqlread.engine` | `Options.Engine` is not one of the three engines |

## Notes of the script reader

Notes do not stop the reading. A note marked as a warning means that the schema read may differ from the one the
script builds.

| Code | Meaning |
|---|---|
| `note.skipped` | a statement or an object outside the model was left out (a view, a trigger, a function, table options, an item of a column definition that is not understood) |
| `note.data` | statements that carry data (`INSERT`, `COPY`, `UPDATE`, `DELETE`) were counted and not executed |
| `note.unsupported` | a statement changes the schema in a way the reader does not apply (`ALTER TABLE … DROP COLUMN`, `RENAME`) |
| `note.assumed` | the engine was not given and could not be detected; the script was read as SQLite |
| `note.duplicate` | a table, a column, an index or a primary key is defined twice; the first one stays |
| `note.invalid` | the schema the script describes is not consistent (the text is that of the `schema.` error) |
