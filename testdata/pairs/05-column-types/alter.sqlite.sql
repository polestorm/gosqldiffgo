-- note: the script switches foreign keys off before its transaction and on after it; leave the last line out when the connection works with foreign keys off

-- tables are rebuilt: foreign keys are switched off for the transaction and checked before it ends
PRAGMA foreign_keys=OFF;
-- views and triggers that name a rebuilt table are left as they are while the table is replaced
PRAGMA legacy_alter_table=ON;
BEGIN;
-- safe change.column-type item.title: text(40) [varchar(40)] -> text(120) [varchar(120)]
-- safe change.column-type item.price: decimal(10,2) [decimal(10,2)] -> decimal(14,2) [decimal(14,2)]
-- safe change.column-type item.day: date [date] -> datetime [datetime]
-- safe change.column-type item.flag: boolean [boolean] -> text [text]
-- SQLite cannot make this change with ALTER TABLE: the table is built anew and its rows are copied
CREATE TABLE "gosqldiff_new_item" (
  "id" INTEGER PRIMARY KEY,
  "title" VARCHAR(120),
  "code" VARCHAR(40),
  "qty" SMALLINT,
  "big" BIGINT,
  "price" DECIMAL(14,2),
  "rate" DECIMAL(10,4),
  "made" DATETIME,
  "day" DATETIME,
  "flag" TEXT,
  "label" TEXT
);
INSERT INTO "gosqldiff_new_item" ("id", "title", "code", "qty", "big", "price", "rate", "made", "day", "flag", "label")
  SELECT "id", "title", "code", "qty", "big", "price", "rate", "made", "day", "flag", "label" FROM "item";
DROP TABLE "item";
ALTER TABLE "gosqldiff_new_item" RENAME TO "item";
-- destructive change.column-type item.code: text(40) [varchar(40)] -> text(10) [varchar(10)]
-- not executed: destructive changes are not allowed
-- destructive change.column-type item.rate: decimal(10,4) [decimal(10,4)] -> decimal(10,2) [decimal(10,2)]
-- not executed: destructive changes are not allowed
-- destructive change.column-type item.made: datetime [datetime] -> date [date]
-- not executed: destructive changes are not allowed
-- destructive change.column-type item.label: text [text] -> integer [integer]
-- not executed: destructive changes are not allowed
-- this query must return no rows; a row is a broken foreign key, and then the transaction must be rolled back
PRAGMA foreign_key_check;
COMMIT;
PRAGMA legacy_alter_table=OFF;
PRAGMA foreign_keys=ON;
