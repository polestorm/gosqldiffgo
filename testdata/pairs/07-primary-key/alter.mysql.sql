-- note: MySQL ends the transaction at every statement that changes the schema: when a statement fails, the ones before it stay applied

-- data change.primary-key-add tag: (name)
ALTER TABLE `tag`
  ADD PRIMARY KEY (`name`);
-- data change.primary-key-change line: (doc, pos) -> (doc, part, pos)
ALTER TABLE `line`
  DROP PRIMARY KEY,
  ADD PRIMARY KEY (`doc`, `part`, `pos`);
-- safe change.primary-key-drop loose: (code)
ALTER TABLE `loose`
  DROP PRIMARY KEY;
