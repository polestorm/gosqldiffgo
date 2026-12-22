CREATE TABLE member (
  id INTEGER PRIMARY KEY,
  email VARCHAR(120),
  login VARCHAR(40),
  card VARCHAR(20),
  age INTEGER,
  points INTEGER,
  UNIQUE (login),
  CONSTRAINT member_age CHECK (age >= 0)
);
CREATE UNIQUE INDEX member_card ON member (card);
