-- note: new schema: table invoice: check expressions are carried over as written for sqlite
-- note: MySQL ends the transaction at every statement that changes the schema: when a statement fails, the ones before it stay applied

-- safe change.table-add invoice: 6 columns
CREATE TABLE `invoice` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `customer_id` BIGINT NOT NULL,
  `number` VARCHAR(20) NOT NULL,
  `total` DECIMAL(12,2) NOT NULL DEFAULT 0,
  `paid` TINYINT(1) NOT NULL DEFAULT 0,
  `issued` DATE,
  PRIMARY KEY (`id`),
  UNIQUE (`number`),
  CHECK (total >= 0)
);
CREATE INDEX `invoice_issued` ON `invoice` (`issued`);
ALTER TABLE `invoice` ADD FOREIGN KEY (`customer_id`) REFERENCES `customer` (`id`) ON DELETE CASCADE;
