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

## Changes (package `diff`)

Every change has one of these codes and a class: `safe` (nothing is lost and the change cannot fail because of
the data), `data` (whether it succeeds depends on the rows) or `destructive` (data is lost). The class given
here is the usual one; where it depends on the definition, the rule is in the column.

| Code | Class | Meaning |
|---|---|---|
| `change.table-add` | safe | a new table |
| `change.table-drop` | destructive | a table is removed |
| `change.column-add` | safe; data when the column may not be empty, has no default and is not filled by the database | a new column |
| `change.column-drop` | destructive | a column is removed |
| `change.column-type` | by `diff.TypeChange`: wider is safe, narrower numbers are data, cut text, a lost fraction or a conversion that may not exist are destructive | the type of a column changed |
| `change.column-not-null` | data | the column may no longer be empty |
| `change.column-nullable` | safe | the column may now be empty |
| `change.column-default` | safe | the default value was set, changed or removed |
| `change.column-auto` | data when switched on, safe when switched off | numbering by the database |
| `change.column-collation` | data | the collation of a column changed; an empty name is the default collation |
| `change.column-generated` | destructive when an ordinary column becomes computed, data in the other direction | computed column |
| `change.primary-key-add` | data | the table gets a primary key |
| `change.primary-key-drop` | safe | the primary key is removed |
| `change.primary-key-change` | data | the primary key has other columns |
| `change.unique-add` | data | a unique constraint or a plain unique index is new |
| `change.unique-drop` | safe | a unique constraint or a plain unique index is removed |
| `change.check-add` | data | a check constraint is new |
| `change.check-drop` | safe | a check constraint is removed |
| `change.foreign-key-add` | data | a foreign key is new |
| `change.foreign-key-drop` | safe | a foreign key is removed |
| `change.foreign-key-change` | data | the same columns and target, another `ON DELETE` or `ON UPDATE` |
| `change.index-add` | safe; data for a unique index with a condition or an expression | a new index |
| `change.index-drop` | safe | an index is removed |
| `change.index-change` | safe; data when the index becomes unique | an index with the same name has another definition |

## Errors of the script writer (package `ddl`)

`ddl.Alter` returns them as `*ddl.Error`.

| Code | Meaning |
|---|---|
| `ddl.no-engine` | the list of changes names no engine, so there is no dialect to write the script in |

## Errors of the live database (package `livedb`)

`livedb.Read` and `livedb.Apply` return them as `*livedb.Error`, with the query or statement and the error of
the driver.

| Code | Meaning |
|---|---|
| `livedb.engine` | the engine is not `sqlite`, `mysql` or `postgresql` |
| `livedb.query` | a query that reads the schema failed |
| `livedb.read` | the definitions the engine gave could not be read as a schema |
| `livedb.exec` | a statement of the script failed; the transaction of the script was rolled back (MySQL has none) |
| `livedb.verify` | a verification query of the script returned rows (SQLite: a broken foreign key after a table rebuild); the transaction was rolled back |
