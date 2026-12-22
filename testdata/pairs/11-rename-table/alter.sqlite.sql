BEGIN;
-- safe change.table-add customer: 3 columns (possibly renamed: client)
CREATE TABLE "customer" (
  "id" INTEGER PRIMARY KEY,
  "name" VARCHAR(80) NOT NULL,
  "city" VARCHAR(40)
);
-- destructive change.table-drop client: 3 columns (possibly renamed: customer)
-- not executed: destructive changes are not allowed
-- DROP TABLE "client";
COMMIT;
