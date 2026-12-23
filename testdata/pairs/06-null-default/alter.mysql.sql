-- note: MySQL ends the transaction at every statement that changes the schema: when a statement fails, the ones before it stay applied

-- data change.column-not-null account.email: nullable -> not null
-- safe change.column-nullable account.nick: not null -> nullable
-- safe change.column-default account.status: 'new' -> 'open'
-- safe change.column-default account.credit: 0 -> no default
-- safe change.column-default account.seen: no default -> current_timestamp
ALTER TABLE `account`
  MODIFY COLUMN `email` VARCHAR(120) NOT NULL,
  MODIFY COLUMN `nick` VARCHAR(40),
  MODIFY COLUMN `seen` DATETIME DEFAULT CURRENT_TIMESTAMP,
  ALTER COLUMN `status` SET DEFAULT 'open',
  ALTER COLUMN `credit` DROP DEFAULT;
