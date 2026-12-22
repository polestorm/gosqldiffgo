BEGIN;
-- safe change.index-drop person.person_fax: person_fax (fax)
DROP INDEX "person_fax";
-- destructive change.column-drop person.fax: text(20) [varchar(20)]
ALTER TABLE "person" DROP COLUMN "fax";
-- destructive change.column-drop person.shoe_size: integer [integer]
ALTER TABLE "person" DROP COLUMN "shoe_size";
COMMIT;
