CREATE TABLE member (
  id INTEGER PRIMARY KEY,
  email VARCHAR(120),
  login VARCHAR(40),
  card VARCHAR(20),
  age INTEGER,
  points INTEGER,
  CONSTRAINT member_email UNIQUE (email),
  CONSTRAINT member_card_key UNIQUE (card),
  CONSTRAINT member_points CHECK (points >= 0 AND points <= 1000)
);
