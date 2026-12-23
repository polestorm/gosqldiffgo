-- note: the version of SQLite is not given: tables are rebuilt where only a newer version changes them in place (DROP COLUMN from 3.35.0; NOT NULL and CHECK from 3.53.0)
-- note: the script switches foreign keys off before its transaction and on after it; leave the last line out when the connection works with foreign keys off

-- tables are rebuilt: foreign keys are switched off for the transaction and checked before it ends
PRAGMA foreign_keys=OFF;
-- views and triggers that name a rebuilt table are left as they are while the table is replaced
PRAGMA legacy_alter_table=ON;
BEGIN;
-- destructive change.column-drop person.fax: text(20) [varchar(20)]
-- destructive change.column-drop person.shoe_size: integer [integer]
-- safe change.index-drop person.person_fax: person_fax (fax)
-- SQLite cannot make this change with ALTER TABLE: the table is built anew and its rows are copied
CREATE TABLE "gosqldiff_new_person" (
  "id" INTEGER PRIMARY KEY,
  "first_name" VARCHAR(40),
  "surname" VARCHAR(40)
);
INSERT INTO "gosqldiff_new_person" ("id", "first_name", "surname")
  SELECT "id", "first_name", "surname" FROM "person";
DROP TABLE "person";
ALTER TABLE "gosqldiff_new_person" RENAME TO "person";
-- this query must return no rows; a row is a broken foreign key, and then the transaction must be rolled back
PRAGMA foreign_key_check;
COMMIT;
PRAGMA legacy_alter_table=OFF;
PRAGMA foreign_keys=ON;
