CREATE TABLE customer (
  id INTEGER PRIMARY KEY,
  code VARCHAR(10) NOT NULL UNIQUE,
  name VARCHAR(80) NOT NULL,
  phone VARCHAR(20)
);
CREATE TABLE orders (
  id INTEGER PRIMARY KEY,
  customer_code VARCHAR(10) NOT NULL REFERENCES customer (code),
  made DATE NOT NULL,
  total DECIMAL(10,2) NOT NULL DEFAULT 0,
  note VARCHAR(200)
);
CREATE INDEX orders_made ON orders (made);
CREATE TABLE order_line (
  order_id INTEGER NOT NULL REFERENCES orders (id) ON DELETE CASCADE,
  pos INTEGER NOT NULL,
  product VARCHAR(80) NOT NULL,
  qty INTEGER NOT NULL DEFAULT 1,
  PRIMARY KEY (order_id, pos)
);
