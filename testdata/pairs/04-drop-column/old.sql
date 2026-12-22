CREATE TABLE person (
  id INTEGER PRIMARY KEY,
  first_name VARCHAR(40),
  surname VARCHAR(40),
  fax VARCHAR(20),
  shoe_size INTEGER
);
CREATE INDEX person_fax ON person (fax);
