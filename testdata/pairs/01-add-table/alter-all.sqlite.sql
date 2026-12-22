BEGIN;
-- safe change.table-add invoice: 6 columns
CREATE TABLE "invoice" (
  "id" INTEGER PRIMARY KEY,
  "customer_id" INTEGER NOT NULL,
  "number" VARCHAR(20) NOT NULL,
  "total" DECIMAL(12,2) NOT NULL DEFAULT 0,
  "paid" BOOLEAN NOT NULL DEFAULT 0,
  "issued" DATE,
  UNIQUE ("number"),
  CHECK (total >= 0),
  FOREIGN KEY ("customer_id") REFERENCES "customer" ("id") ON DELETE CASCADE
);
CREATE INDEX "invoice_issued" ON "invoice" ("issued");
COMMIT;
