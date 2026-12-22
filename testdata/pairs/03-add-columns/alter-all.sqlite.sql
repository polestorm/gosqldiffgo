-- note: the script switches foreign keys off before its transaction and on after it; leave the last line out when the connection works with foreign keys off

-- tables are rebuilt: foreign keys are switched off for the transaction and checked before it ends
PRAGMA foreign_keys=OFF;
-- views and triggers that name a rebuilt table are left as they are while the table is replaced
PRAGMA legacy_alter_table=ON;
BEGIN;
-- safe change.column-add product.description: text [text]
-- safe change.column-add product.price: decimal(10,2) [decimal(10,2)] not null default 0
-- safe change.column-add product.active: boolean [boolean] not null default true
-- data change.column-add product.code: text(12) [varchar(12)] not null
-- safe change.column-add product.added: datetime [datetime] default current_timestamp
-- SQLite cannot make this change with ALTER TABLE: the table is built anew and its rows are copied
CREATE TABLE "gosqldiff_new_product" (
  "id" INTEGER PRIMARY KEY,
  "name" VARCHAR(80) NOT NULL,
  "description" TEXT,
  "price" DECIMAL(10,2) NOT NULL DEFAULT 0,
  "active" BOOLEAN NOT NULL DEFAULT 1,
  "code" VARCHAR(12) NOT NULL,
  "added" DATETIME DEFAULT CURRENT_TIMESTAMP
);
INSERT INTO "gosqldiff_new_product" ("id", "name")
  SELECT "id", "name" FROM "product";
DROP TABLE "product";
ALTER TABLE "gosqldiff_new_product" RENAME TO "product";
-- this query must return no rows; a row is a broken foreign key, and then the transaction must be rolled back
PRAGMA foreign_key_check;
COMMIT;
PRAGMA legacy_alter_table=OFF;
PRAGMA foreign_keys=ON;
