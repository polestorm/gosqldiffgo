CREATE TABLE event (
  id INTEGER PRIMARY KEY,
  kind VARCHAR(20),
  day DATE,
  place VARCHAR(40),
  ref VARCHAR(20)
);
CREATE INDEX event_kind ON event (kind, day);
CREATE INDEX event_place ON event (place);
CREATE INDEX event_day_place ON event (day, place);
CREATE UNIQUE INDEX event_ref ON event (ref);
