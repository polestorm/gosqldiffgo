-- note: MySQL ends the transaction at every statement that changes the schema: when a statement fails, the ones before it stay applied

-- destructive change.column-type item.code: text(40) [varchar(40)] -> text(10) [varchar(10)]
-- not executed: destructive changes are not allowed
-- ALTER TABLE `item` MODIFY COLUMN `code` VARCHAR(10);
-- destructive change.column-type item.rate: decimal(10,4) [decimal(10,4)] -> decimal(10,2) [decimal(10,2)]
-- not executed: destructive changes are not allowed
-- ALTER TABLE `item` MODIFY COLUMN `rate` DECIMAL(10,2);
-- destructive change.column-type item.made: datetime [datetime] -> date [date]
-- not executed: destructive changes are not allowed
-- ALTER TABLE `item` MODIFY COLUMN `made` DATE;
-- destructive change.column-type item.label: text [text] -> integer64 [bigint]
-- not executed: destructive changes are not allowed
-- ALTER TABLE `item` MODIFY COLUMN `label` BIGINT;
-- safe change.column-type item.title: text(40) [varchar(40)] -> text(120) [varchar(120)]
-- safe change.column-type item.qty: integer16 [smallint] -> integer64 [bigint]
-- data change.column-type item.big: integer64 [bigint] -> integer16 [smallint]
-- safe change.column-type item.price: decimal(10,2) [decimal(10,2)] -> decimal(14,2) [decimal(14,2)]
-- safe change.column-type item.day: date [date] -> datetime [datetime]
-- safe change.column-type item.flag: boolean [tinyint(1)] -> text [text]
ALTER TABLE `item`
  MODIFY COLUMN `title` VARCHAR(120),
  MODIFY COLUMN `qty` BIGINT,
  MODIFY COLUMN `big` SMALLINT,
  MODIFY COLUMN `price` DECIMAL(14,2),
  MODIFY COLUMN `day` DATETIME,
  MODIFY COLUMN `flag` TEXT;
