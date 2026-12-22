-- note: the script switches foreign keys off before its transaction and on after it; leave the last line out when the connection works with foreign keys off

-- tables are rebuilt: foreign keys are switched off for the transaction and checked before it ends
PRAGMA foreign_keys=OFF;
-- views and triggers that name a rebuilt table are left as they are while the table is replaced
PRAGMA legacy_alter_table=ON;
BEGIN;
-- safe change.table-add chicken: 2 columns
CREATE TABLE "chicken" (
  "id" INTEGER PRIMARY KEY,
  "egg_id" INTEGER,
  FOREIGN KEY ("egg_id") REFERENCES "egg" ("id")
);
-- safe change.table-add egg: 2 columns
CREATE TABLE "egg" (
  "id" INTEGER PRIMARY KEY,
  "chicken_id" INTEGER,
  FOREIGN KEY ("chicken_id") REFERENCES "chicken" ("id")
);
-- data change.foreign-key-change book.(author_id) -> author: (author_id) references author (id) -> (author_id) references author (id) on delete cascade
-- safe change.foreign-key-drop book.(editor_id) -> author: (editor_id) references author (id) on delete set null
-- data change.foreign-key-add book.(publisher_id) -> publisher: (publisher_id) references publisher (id)
-- SQLite cannot make this change with ALTER TABLE: the table is built anew and its rows are copied
CREATE TABLE "gosqldiff_new_book" (
  "id" INTEGER PRIMARY KEY,
  "author_id" INTEGER,
  "publisher_id" INTEGER,
  "editor_id" INTEGER,
  "title" VARCHAR(120),
  FOREIGN KEY ("author_id") REFERENCES "author" ("id") ON DELETE CASCADE,
  FOREIGN KEY ("publisher_id") REFERENCES "publisher" ("id")
);
INSERT INTO "gosqldiff_new_book" ("id", "author_id", "publisher_id", "editor_id", "title")
  SELECT "id", "author_id", "publisher_id", "editor_id", "title" FROM "book";
DROP TABLE "book";
ALTER TABLE "gosqldiff_new_book" RENAME TO "book";
-- this query must return no rows; a row is a broken foreign key, and then the transaction must be rolled back
PRAGMA foreign_key_check;
COMMIT;
PRAGMA legacy_alter_table=OFF;
PRAGMA foreign_keys=ON;
