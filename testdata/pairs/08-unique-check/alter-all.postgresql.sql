-- note: old schema: table member: check expressions are carried over as written for sqlite
-- note: new schema: table member: check expressions are carried over as written for sqlite
-- note: the old schema does not name a unique constraint of member; the script assumes the name member_login_key, which the engine gives by default: check it

BEGIN;
-- safe change.unique-drop member.(login): (login)
ALTER TABLE "member" DROP CONSTRAINT "member_login_key";
-- safe change.check-drop member.member_age: member_age (age >= 0)
ALTER TABLE "member" DROP CONSTRAINT "member_age";
-- data change.unique-add member.(email): member_email (email)
ALTER TABLE "member" ADD CONSTRAINT "member_email" UNIQUE ("email");
-- data change.check-add member.member_points: member_points (points >= 0 AND points <= 1000)
ALTER TABLE "member" ADD CONSTRAINT "member_points" CHECK (points >= 0 AND points <= 1000);
COMMIT;
