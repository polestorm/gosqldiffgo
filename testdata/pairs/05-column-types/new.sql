CREATE TABLE item (
  id INTEGER PRIMARY KEY,
  title VARCHAR(120),
  code VARCHAR(10),
  qty BIGINT,
  big SMALLINT,
  price DECIMAL(14,2),
  rate DECIMAL(10,2),
  made DATE,
  day DATETIME,
  flag TEXT,
  label INTEGER
);
