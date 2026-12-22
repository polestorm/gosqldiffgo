CREATE TABLE author (id INTEGER PRIMARY KEY, name VARCHAR(80));
CREATE TABLE publisher (id INTEGER PRIMARY KEY, name VARCHAR(80));
CREATE TABLE book (
  id INTEGER PRIMARY KEY,
  author_id INTEGER REFERENCES author (id) ON DELETE CASCADE,
  publisher_id INTEGER REFERENCES publisher (id),
  editor_id INTEGER,
  title VARCHAR(120)
);
CREATE TABLE chicken (
  id INTEGER PRIMARY KEY,
  egg_id INTEGER REFERENCES egg (id)
);
CREATE TABLE egg (
  id INTEGER PRIMARY KEY,
  chicken_id INTEGER REFERENCES chicken (id)
);
