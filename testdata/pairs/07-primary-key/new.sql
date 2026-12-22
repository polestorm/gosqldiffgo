CREATE TABLE tag (
  name VARCHAR(40) NOT NULL,
  PRIMARY KEY (name)
);
CREATE TABLE line (
  doc INTEGER NOT NULL,
  pos INTEGER NOT NULL,
  part INTEGER NOT NULL,
  text VARCHAR(80),
  PRIMARY KEY (doc, part, pos)
);
CREATE TABLE loose (
  code VARCHAR(10) NOT NULL,
  text VARCHAR(80)
);
