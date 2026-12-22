CREATE TABLE event (
  id INTEGER PRIMARY KEY,
  kind VARCHAR(20),
  day DATE,
  place VARCHAR(40),
  ref VARCHAR(20)
);
CREATE INDEX event_kind ON event (kind);
CREATE INDEX event_day ON event (day);
CREATE INDEX event_place ON event (place);
