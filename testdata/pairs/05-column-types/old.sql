CREATE TABLE item (
  id INTEGER PRIMARY KEY,
  title VARCHAR(40),
  code VARCHAR(40),
  qty SMALLINT,
  big BIGINT,
  price DECIMAL(10,2),
  rate DECIMAL(10,4),
  made DATETIME,
  day DATE,
  flag BOOLEAN,
  label TEXT
);
