BEGIN;
-- safe change.index-drop event.event_day: event_day (day)
DROP INDEX "event_day";
-- safe change.index-change event.event_kind: event_kind (kind) -> event_kind (kind, day)
DROP INDEX "event_kind";
-- data change.unique-add event.(ref): index event_ref (ref) unique
CREATE UNIQUE INDEX "event_ref" ON "event" ("ref");
CREATE INDEX "event_kind" ON "event" ("kind", "day");
-- safe change.index-add event.event_day_place: event_day_place (day, place)
CREATE INDEX "event_day_place" ON "event" ("day", "place");
COMMIT;
