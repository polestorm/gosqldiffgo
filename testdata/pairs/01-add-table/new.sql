CREATE TABLE customer (
  id INTEGER PRIMARY KEY,
  name VARCHAR(80) NOT NULL
);
CREATE TABLE invoice (
  id INTEGER PRIMARY KEY,
  customer_id INTEGER NOT NULL REFERENCES customer (id) ON DELETE CASCADE,
  number VARCHAR(20) NOT NULL UNIQUE,
  total DECIMAL(12,2) NOT NULL DEFAULT 0,
  paid BOOLEAN NOT NULL DEFAULT 0,
  issued DATE,
  CHECK (total >= 0)
);
CREATE INDEX invoice_issued ON invoice (issued);
