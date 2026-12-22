-- note: the script switches foreign keys off before its transaction and on after it; leave the last line out when the connection works with foreign keys off

-- tables are rebuilt: foreign keys are switched off for the transaction and checked before it ends
PRAGMA foreign_keys=OFF;
-- views and triggers that name a rebuilt table are left as they are while the table is replaced
PRAGMA legacy_alter_table=ON;
BEGIN;
-- safe change.table-add product: 3 columns
CREATE TABLE "product" (
  "id" INTEGER PRIMARY KEY,
  "name" VARCHAR(80) NOT NULL,
  "price" DECIMAL(10,2) NOT NULL DEFAULT 0
);
-- safe change.column-add customer.email: text(120) [varchar(120)]
-- safe change.column-add customer.vip: boolean [boolean] not null default false
-- safe change.column-type customer.code: text(10) [varchar(10)] -> text(16) [varchar(16)]
-- safe change.column-type customer.name: text(80) [varchar(80)] -> text(120) [varchar(120)]
-- SQLite cannot make this change with ALTER TABLE: the table is built anew and its rows are copied
CREATE TABLE "gosqldiff_new_customer" (
  "id" INTEGER PRIMARY KEY,
  "code" VARCHAR(16) NOT NULL,
  "name" VARCHAR(120) NOT NULL,
  "phone" VARCHAR(20),
  "email" VARCHAR(120),
  "vip" BOOLEAN NOT NULL DEFAULT 0,
  UNIQUE ("code")
);
INSERT INTO "gosqldiff_new_customer" ("id", "code", "name", "phone")
  SELECT "id", "code", "name", "phone" FROM "customer";
DROP TABLE "customer";
ALTER TABLE "gosqldiff_new_customer" RENAME TO "customer";
-- destructive change.column-drop customer.phone: text(20) [varchar(20)]
-- not executed: destructive changes are not allowed
-- safe change.column-type orders.customer_code: text(10) [varchar(10)] -> text(16) [varchar(16)]
-- safe change.column-type orders.made: date [date] -> datetime [datetime]
-- safe change.column-type orders.total: decimal(10,2) [decimal(10,2)] -> decimal(12,2) [decimal(12,2)]
-- safe change.column-type orders.note: text(200) [varchar(200)] -> text [text]
-- data change.check-add orders.(total >= 0): (total >= 0)
-- safe change.index-add orders.orders_customer: orders_customer (customer_code)
-- SQLite cannot make this change with ALTER TABLE: the table is built anew and its rows are copied
CREATE TABLE "gosqldiff_new_orders" (
  "id" INTEGER PRIMARY KEY,
  "customer_code" VARCHAR(16) NOT NULL,
  "made" DATETIME NOT NULL,
  "total" DECIMAL(12,2) NOT NULL DEFAULT 0,
  "note" TEXT,
  CHECK (total >= 0),
  FOREIGN KEY ("customer_code") REFERENCES "customer" ("code")
);
INSERT INTO "gosqldiff_new_orders" ("id", "customer_code", "made", "total", "note")
  SELECT "id", "customer_code", "made", "total", "note" FROM "orders";
DROP TABLE "orders";
ALTER TABLE "gosqldiff_new_orders" RENAME TO "orders";
CREATE INDEX "orders_made" ON "orders" ("made");
CREATE INDEX "orders_customer" ON "orders" ("customer_code");
-- safe change.column-add order_line.product_id: integer [integer]
-- data change.column-type order_line.qty: integer [integer] -> decimal(10,3) [decimal(10,3)]
-- data change.foreign-key-add order_line.(product_id) -> product: (product_id) references product (id)
-- SQLite cannot make this change with ALTER TABLE: the table is built anew and its rows are copied
CREATE TABLE "gosqldiff_new_order_line" (
  "order_id" INTEGER NOT NULL,
  "pos" INTEGER NOT NULL,
  "product" VARCHAR(80) NOT NULL,
  "qty" DECIMAL(10,3) NOT NULL DEFAULT 1,
  "product_id" INTEGER,
  PRIMARY KEY ("order_id", "pos"),
  FOREIGN KEY ("order_id") REFERENCES "orders" ("id") ON DELETE CASCADE,
  FOREIGN KEY ("product_id") REFERENCES "product" ("id")
);
INSERT INTO "gosqldiff_new_order_line" ("order_id", "pos", "product", "qty")
  SELECT "order_id", "pos", "product", "qty" FROM "order_line";
DROP TABLE "order_line";
ALTER TABLE "gosqldiff_new_order_line" RENAME TO "order_line";
-- destructive change.column-drop order_line.product: text(80) [varchar(80)] not null
-- not executed: destructive changes are not allowed
-- this query must return no rows; a row is a broken foreign key, and then the transaction must be rolled back
PRAGMA foreign_key_check;
COMMIT;
PRAGMA legacy_alter_table=OFF;
PRAGMA foreign_keys=ON;
