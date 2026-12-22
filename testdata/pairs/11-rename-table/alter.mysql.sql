-- note: MySQL ends the transaction at every statement that changes the schema: when a statement fails, the ones before it stay applied

-- safe change.table-add customer: 3 columns (possibly renamed: client)
CREATE TABLE `customer` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `name` VARCHAR(80) NOT NULL,
  `city` VARCHAR(40),
  PRIMARY KEY (`id`)
);
-- destructive change.table-drop client: 3 columns (possibly renamed: customer)
-- not executed: destructive changes are not allowed
-- DROP TABLE `client`;
