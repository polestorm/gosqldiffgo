-- note: MySQL ends the transaction at every statement that changes the schema: when a statement fails, the ones before it stay applied

-- destructive change.column-drop person.fax: text(20) [varchar(20)]
-- destructive change.column-drop person.shoe_size: integer64 [bigint]
-- safe change.index-drop person.person_fax: person_fax (fax)
ALTER TABLE `person`
  DROP INDEX `person_fax`,
  DROP COLUMN `fax`,
  DROP COLUMN `shoe_size`;
