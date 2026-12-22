-- note: old schema: table member: check expressions are carried over as written for sqlite
-- note: new schema: table member: check expressions are carried over as written for sqlite
-- note: MySQL ends the transaction at every statement that changes the schema: when a statement fails, the ones before it stay applied
-- note: the old schema does not name a unique constraint of member; the script assumes the name login, which the engine gives by default: check it

-- safe change.unique-drop member.(login): (login)
-- data change.unique-add member.(email): member_email (email)
-- safe change.check-drop member.member_age: member_age (age >= 0)
-- data change.check-add member.member_points: member_points (points >= 0 AND points <= 1000)
ALTER TABLE `member`
  DROP INDEX `login`,
  DROP CHECK `member_age`,
  ADD CONSTRAINT `member_email` UNIQUE (`email`),
  ADD CONSTRAINT `member_points` CHECK (points >= 0 AND points <= 1000);
