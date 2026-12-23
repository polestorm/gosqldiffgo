-- note: the version of SQLite is not given: tables are rebuilt where only a newer version changes them in place (DROP COLUMN from 3.35.0; NOT NULL and CHECK from 3.53.0)
-- note: the script switches foreign keys off before its transaction and on after it; leave the last line out when the connection works with foreign keys off

-- tables are rebuilt: foreign keys are switched off for the transaction and checked before it ends
PRAGMA foreign_keys=OFF;
-- views and triggers that name a rebuilt table are left as they are while the table is replaced
PRAGMA legacy_alter_table=ON;
BEGIN;
-- data change.column-not-null account.email: nullable -> not null
-- safe change.column-nullable account.nick: not null -> nullable
-- safe change.column-default account.status: 'new' -> 'open'
-- safe change.column-default account.credit: 0 -> no default
-- safe change.column-default account.seen: no default -> current_timestamp
-- SQLite cannot make this change with ALTER TABLE: the table is built anew and its rows are copied
CREATE TABLE "gosqldiff_new_account" (
  "id" INTEGER PRIMARY KEY,
  "email" VARCHAR(120) NOT NULL,
  "nick" VARCHAR(40),
  "status" VARCHAR(10) DEFAULT 'open',
  "credit" DECIMAL(10,2),
  "level" INTEGER DEFAULT 1.0,
  "seen" DATETIME DEFAULT CURRENT_TIMESTAMP
);
INSERT INTO "gosqldiff_new_account" ("id", "email", "nick", "status", "credit", "level", "seen")
  SELECT "id", "email", "nick", "status", "credit", "level", "seen" FROM "account";
DROP TABLE "account";
ALTER TABLE "gosqldiff_new_account" RENAME TO "account";
-- this query must return no rows; a row is a broken foreign key, and then the transaction must be rolled back
PRAGMA foreign_key_check;
COMMIT;
PRAGMA legacy_alter_table=OFF;
PRAGMA foreign_keys=ON;
