-- note: MySQL ends the transaction at every statement that changes the schema: when a statement fails, the ones before it stay applied

-- data change.unique-add event.(ref): index event_ref (ref) unique
-- safe change.index-drop event.event_day: event_day (day)
-- safe change.index-change event.event_kind: event_kind (kind) -> event_kind (kind, day)
-- safe change.index-add event.event_day_place: event_day_place (day, place)
ALTER TABLE `event`
  DROP INDEX `event_day`,
  DROP INDEX `event_kind`,
  ADD UNIQUE INDEX `event_ref` (`ref`),
  ADD INDEX `event_day_place` (`day`, `place`),
  ADD INDEX `event_kind` (`kind`, `day`);
