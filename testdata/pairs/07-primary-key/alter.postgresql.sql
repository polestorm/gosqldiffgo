-- note: the old schema does not name the primary key of line; the script assumes the name line_pkey, which the engine gives by default: check it
-- note: the old schema does not name the primary key of loose; the script assumes the name loose_pkey, which the engine gives by default: check it

BEGIN;
-- data change.primary-key-change line: (doc, pos) -> (doc, part, pos)
ALTER TABLE "line" DROP CONSTRAINT "line_pkey";
-- safe change.primary-key-drop loose: (code)
ALTER TABLE "loose" DROP CONSTRAINT "loose_pkey";
-- data change.primary-key-add tag: (name)
ALTER TABLE "tag" ADD PRIMARY KEY ("name");
ALTER TABLE "line" ADD PRIMARY KEY ("doc", "part", "pos");
COMMIT;
