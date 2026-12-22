-- note: the script switches foreign keys off before its transaction and on after it; leave the last line out when the connection works with foreign keys off

-- tables are rebuilt: foreign keys are switched off for the transaction and checked before it ends
PRAGMA foreign_keys=OFF;
-- views and triggers that name a rebuilt table are left as they are while the table is replaced
PRAGMA legacy_alter_table=ON;
BEGIN;
-- data change.primary-key-add tag: (name)
-- SQLite cannot make this change with ALTER TABLE: the table is built anew and its rows are copied
CREATE TABLE "gosqldiff_new_tag" (
  "name" VARCHAR(40) NOT NULL,
  PRIMARY KEY ("name")
);
INSERT INTO "gosqldiff_new_tag" ("name")
  SELECT "name" FROM "tag";
DROP TABLE "tag";
ALTER TABLE "gosqldiff_new_tag" RENAME TO "tag";
-- data change.primary-key-change line: (doc, pos) -> (doc, part, pos)
-- SQLite cannot make this change with ALTER TABLE: the table is built anew and its rows are copied
CREATE TABLE "gosqldiff_new_line" (
  "doc" INTEGER NOT NULL,
  "pos" INTEGER NOT NULL,
  "part" INTEGER NOT NULL,
  "text" VARCHAR(80),
  PRIMARY KEY ("doc", "part", "pos")
);
INSERT INTO "gosqldiff_new_line" ("doc", "pos", "part", "text")
  SELECT "doc", "pos", "part", "text" FROM "line";
DROP TABLE "line";
ALTER TABLE "gosqldiff_new_line" RENAME TO "line";
-- safe change.primary-key-drop loose: (code)
-- SQLite cannot make this change with ALTER TABLE: the table is built anew and its rows are copied
CREATE TABLE "gosqldiff_new_loose" (
  "code" VARCHAR(10) NOT NULL,
  "text" VARCHAR(80)
);
INSERT INTO "gosqldiff_new_loose" ("code", "text")
  SELECT "code", "text" FROM "loose";
DROP TABLE "loose";
ALTER TABLE "gosqldiff_new_loose" RENAME TO "loose";
-- this query must return no rows; a row is a broken foreign key, and then the transaction must be rolled back
PRAGMA foreign_key_check;
COMMIT;
PRAGMA legacy_alter_table=OFF;
PRAGMA foreign_keys=ON;
