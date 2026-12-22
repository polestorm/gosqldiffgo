-- note: MySQL ends the transaction at every statement that changes the schema: when a statement fails, the ones before it stay applied

-- safe change.column-type item.title: text(40) [varchar(40)] -> text(120) [varchar(120)]
-- destructive change.column-type item.code: text(40) [varchar(40)] -> text(10) [varchar(10)]
-- safe change.column-type item.qty: integer16 [smallint] -> integer64 [bigint]
-- data change.column-type item.big: integer64 [bigint] -> integer16 [smallint]
-- safe change.column-type item.price: decimal(10,2) [decimal(10,2)] -> decimal(14,2) [decimal(14,2)]
-- destructive change.column-type item.rate: decimal(10,4) [decimal(10,4)] -> decimal(10,2) [decimal(10,2)]
-- destructive change.column-type item.made: datetime [datetime] -> date [date]
-- safe change.column-type item.day: date [date] -> datetime [datetime]
-- safe change.column-type item.flag: boolean [tinyint(1)] -> text [text]
-- destructive change.column-type item.label: text [text] -> integer64 [bigint]
ALTER TABLE `item`
  MODIFY COLUMN `title` VARCHAR(120),
  MODIFY COLUMN `code` VARCHAR(10),
  MODIFY COLUMN `qty` BIGINT,
  MODIFY COLUMN `big` SMALLINT,
  MODIFY COLUMN `price` DECIMAL(14,2),
  MODIFY COLUMN `rate` DECIMAL(10,2),
  MODIFY COLUMN `made` DATE,
  MODIFY COLUMN `day` DATETIME,
  MODIFY COLUMN `flag` TEXT,
  MODIFY COLUMN `label` BIGINT;
