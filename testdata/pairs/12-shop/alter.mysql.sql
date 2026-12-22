-- note: new schema: table orders: check expressions are carried over as written for sqlite
-- note: MySQL ends the transaction at every statement that changes the schema: when a statement fails, the ones before it stay applied
-- note: the old schema does not name a foreign key of orders; the script assumes the name orders_ibfk_1, which the engine gives by default: check it

-- the foreign key (customer_code) references customer (code) of orders is dropped and made again: the type of customer.code changes
ALTER TABLE `orders` DROP FOREIGN KEY `orders_ibfk_1`;
-- safe change.table-add product: 3 columns
CREATE TABLE `product` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `name` VARCHAR(80) NOT NULL,
  `price` DECIMAL(10,2) NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`)
);
-- destructive change.column-drop customer.phone: text(20) [varchar(20)]
-- not executed: destructive changes are not allowed
-- ALTER TABLE `customer` DROP COLUMN `phone`;
-- safe change.column-add customer.email: text(120) [varchar(120)]
-- safe change.column-add customer.vip: boolean [tinyint(1)] not null default false
-- safe change.column-type customer.code: text(10) [varchar(10)] -> text(16) [varchar(16)]
-- safe change.column-type customer.name: text(80) [varchar(80)] -> text(120) [varchar(120)]
ALTER TABLE `customer`
  ADD COLUMN `email` VARCHAR(120),
  ADD COLUMN `vip` TINYINT(1) NOT NULL DEFAULT 0,
  MODIFY COLUMN `code` VARCHAR(16) NOT NULL,
  MODIFY COLUMN `name` VARCHAR(120) NOT NULL;
-- safe change.column-type orders.customer_code: text(10) [varchar(10)] -> text(16) [varchar(16)]
-- safe change.column-type orders.made: date [date] -> datetime [datetime]
-- safe change.column-type orders.total: decimal(10,2) [decimal(10,2)] -> decimal(12,2) [decimal(12,2)]
-- safe change.column-type orders.note: text(200) [varchar(200)] -> text [text]
-- data change.check-add orders.(total >= 0): (total >= 0)
-- safe change.index-add orders.orders_customer: orders_customer (customer_code)
ALTER TABLE `orders`
  MODIFY COLUMN `customer_code` VARCHAR(16) NOT NULL,
  MODIFY COLUMN `made` DATETIME NOT NULL,
  MODIFY COLUMN `total` DECIMAL(12,2) NOT NULL DEFAULT 0,
  MODIFY COLUMN `note` TEXT,
  ADD CHECK (total >= 0),
  ADD INDEX `orders_customer` (`customer_code`);
-- destructive change.column-drop order_line.product: text(80) [varchar(80)] not null
-- not executed: destructive changes are not allowed
-- ALTER TABLE `order_line` DROP COLUMN `product`;
-- safe change.column-add order_line.product_id: integer64 [bigint]
-- data change.column-type order_line.qty: integer64 [bigint] -> decimal(10,3) [decimal(10,3)]
ALTER TABLE `order_line`
  ADD COLUMN `product_id` BIGINT,
  MODIFY COLUMN `qty` DECIMAL(10,3) NOT NULL DEFAULT 1;
-- data change.foreign-key-add order_line.(product_id) -> product: (product_id) references product (id)
ALTER TABLE `order_line` ADD FOREIGN KEY (`product_id`) REFERENCES `product` (`id`);
ALTER TABLE `orders` ADD FOREIGN KEY (`customer_code`) REFERENCES `customer` (`code`);
