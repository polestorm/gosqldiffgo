BEGIN;
-- data change.column-not-null account.email: nullable -> not null
ALTER TABLE "account" ALTER COLUMN "email" SET NOT NULL;
-- safe change.column-nullable account.nick: not null -> nullable
ALTER TABLE "account" ALTER COLUMN "nick" DROP NOT NULL;
-- safe change.column-default account.status: 'new' -> 'open'
ALTER TABLE "account" ALTER COLUMN "status" SET DEFAULT 'open';
-- safe change.column-default account.credit: 0 -> no default
ALTER TABLE "account" ALTER COLUMN "credit" DROP DEFAULT;
-- safe change.column-default account.seen: no default -> current_timestamp
ALTER TABLE "account" ALTER COLUMN "seen" SET DEFAULT CURRENT_TIMESTAMP;
COMMIT;
