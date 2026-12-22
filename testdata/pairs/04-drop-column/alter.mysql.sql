-- note: MySQL ends the transaction at every statement that changes the schema: when a statement fails, the ones before it stay applied

-- destructive change.column-drop person.fax: text(20) [varchar(20)]
-- not executed: destructive changes are not allowed
-- ALTER TABLE `person` DROP COLUMN `fax`;
-- destructive change.column-drop person.shoe_size: integer64 [bigint]
-- not executed: destructive changes are not allowed
-- ALTER TABLE `person` DROP COLUMN `shoe_size`;
-- safe change.index-drop person.person_fax: person_fax (fax)
ALTER TABLE `person`
  DROP INDEX `person_fax`;
