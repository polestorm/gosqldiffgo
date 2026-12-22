CREATE TABLE thing (
  id INTEGER PRIMARY KEY,
  name VARCHAR(80) NOT NULL DEFAULT 'x',
  owner INT REFERENCES thing (id),
  n INT DEFAULT 1,
  CONSTRAINT c1 CHECK (n > 0),
  UNIQUE (name)
);
CREATE INDEX thing_owner ON thing (owner);
