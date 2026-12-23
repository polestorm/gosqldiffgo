-- note: the version of SQLite is not given: tables are rebuilt where only a newer version changes them in place (DROP COLUMN from 3.35.0; NOT NULL and CHECK from 3.53.0)

BEGIN;
-- safe change.index-drop person.person_fax: person_fax (fax)
DROP INDEX "person_fax";
-- destructive change.column-drop person.fax: text(20) [varchar(20)]
-- not executed: destructive changes are not allowed
-- destructive change.column-drop person.shoe_size: integer [integer]
-- not executed: destructive changes are not allowed
COMMIT;
