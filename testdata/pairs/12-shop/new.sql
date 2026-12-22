CREATE TABLE customer (
  id INTEGER PRIMARY KEY,
  code VARCHAR(16) NOT NULL UNIQUE,
  name VARCHAR(120) NOT NULL,
  email VARCHAR(120),
  vip BOOLEAN NOT NULL DEFAULT 0
);
CREATE TABLE product (
  id INTEGER PRIMARY KEY,
  name VARCHAR(80) NOT NULL,
  price DECIMAL(10,2) NOT NULL DEFAULT 0
);
CREATE TABLE orders (
  id INTEGER PRIMARY KEY,
  customer_code VARCHAR(16) NOT NULL REFERENCES customer (code),
  made DATETIME NOT NULL,
  total DECIMAL(12,2) NOT NULL DEFAULT 0,
  note TEXT,
  CHECK (total >= 0)
);
CREATE INDEX orders_made ON orders (made);
CREATE INDEX orders_customer ON orders (customer_code);
CREATE TABLE order_line (
  order_id INTEGER NOT NULL REFERENCES orders (id) ON DELETE CASCADE,
  pos INTEGER NOT NULL,
  product_id INTEGER REFERENCES product (id),
  qty DECIMAL(10,3) NOT NULL DEFAULT 1,
  PRIMARY KEY (order_id, pos)
);
