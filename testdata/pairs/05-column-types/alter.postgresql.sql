BEGIN;
-- safe change.column-type item.title: text(40) [character varying(40)] -> text(120) [character varying(120)]
ALTER TABLE "item" ALTER COLUMN "title" TYPE CHARACTER VARYING(120);
-- destructive change.column-type item.code: text(40) [character varying(40)] -> text(10) [character varying(10)]
-- not executed: destructive changes are not allowed
-- ALTER TABLE "item" ALTER COLUMN "code" TYPE CHARACTER VARYING(10);
-- safe change.column-type item.qty: integer16 [smallint] -> integer64 [bigint]
ALTER TABLE "item" ALTER COLUMN "qty" TYPE BIGINT;
-- data change.column-type item.big: integer64 [bigint] -> integer16 [smallint]
ALTER TABLE "item" ALTER COLUMN "big" TYPE SMALLINT;
-- safe change.column-type item.price: decimal(10,2) [numeric(10,2)] -> decimal(14,2) [numeric(14,2)]
ALTER TABLE "item" ALTER COLUMN "price" TYPE NUMERIC(14,2);
-- destructive change.column-type item.rate: decimal(10,4) [numeric(10,4)] -> decimal(10,2) [numeric(10,2)]
-- not executed: destructive changes are not allowed
-- ALTER TABLE "item" ALTER COLUMN "rate" TYPE NUMERIC(10,2);
-- destructive change.column-type item.made: datetime [timestamp without time zone] -> date [date]
-- not executed: destructive changes are not allowed
-- ALTER TABLE "item" ALTER COLUMN "made" TYPE DATE USING "made"::DATE;
-- safe change.column-type item.day: date [date] -> datetime [timestamp without time zone]
ALTER TABLE "item" ALTER COLUMN "day" TYPE TIMESTAMP WITHOUT TIME ZONE USING "day"::TIMESTAMP WITHOUT TIME ZONE;
-- safe change.column-type item.flag: boolean [boolean] -> text [text]
ALTER TABLE "item" ALTER COLUMN "flag" TYPE TEXT USING "flag"::TEXT;
-- destructive change.column-type item.label: text [text] -> integer64 [bigint]
-- not executed: destructive changes are not allowed
-- ALTER TABLE "item" ALTER COLUMN "label" TYPE BIGINT USING "label"::BIGINT;
COMMIT;
