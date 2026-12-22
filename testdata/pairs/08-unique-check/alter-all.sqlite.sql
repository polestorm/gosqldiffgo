-- note: the script switches foreign keys off before its transaction and on after it; leave the last line out when the connection works with foreign keys off

-- tables are rebuilt: foreign keys are switched off for the transaction and checked before it ends
PRAGMA foreign_keys=OFF;
-- views and triggers that name a rebuilt table are left as they are while the table is replaced
PRAGMA legacy_alter_table=ON;
BEGIN;
-- safe change.unique-drop member.(login): (login)
-- data change.unique-add member.(email): member_email (email)
-- safe change.check-drop member.member_age: member_age (age >= 0)
-- data change.check-add member.member_points: member_points (points >= 0 AND points <= 1000)
-- SQLite cannot make this change with ALTER TABLE: the table is built anew and its rows are copied
CREATE TABLE "gosqldiff_new_member" (
  "id" INTEGER PRIMARY KEY,
  "email" VARCHAR(120),
  "login" VARCHAR(40),
  "card" VARCHAR(20),
  "age" INTEGER,
  "points" INTEGER,
  CONSTRAINT "member_email" UNIQUE ("email"),
  CONSTRAINT "member_card_key" UNIQUE ("card"),
  CONSTRAINT "member_points" CHECK (points >= 0 AND points <= 1000)
);
INSERT INTO "gosqldiff_new_member" ("id", "email", "login", "card", "age", "points")
  SELECT "id", "email", "login", "card", "age", "points" FROM "member";
DROP TABLE "member";
ALTER TABLE "gosqldiff_new_member" RENAME TO "member";
-- this query must return no rows; a row is a broken foreign key, and then the transaction must be rolled back
PRAGMA foreign_key_check;
COMMIT;
PRAGMA legacy_alter_table=OFF;
PRAGMA foreign_keys=ON;
