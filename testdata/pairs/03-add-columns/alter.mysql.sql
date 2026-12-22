-- note: MySQL ends the transaction at every statement that changes the schema: when a statement fails, the ones before it stay applied

-- safe change.column-add product.description: text [text]
-- safe change.column-add product.price: decimal(10,2) [decimal(10,2)] not null default 0
-- safe change.column-add product.active: boolean [tinyint(1)] not null default true
-- data change.column-add product.code: text(12) [varchar(12)] not null
-- safe change.column-add product.added: datetime [datetime] default current_timestamp
ALTER TABLE `product`
  ADD COLUMN `description` TEXT,
  ADD COLUMN `price` DECIMAL(10,2) NOT NULL DEFAULT 0,
  ADD COLUMN `active` TINYINT(1) NOT NULL DEFAULT 1,
  ADD COLUMN `code` VARCHAR(12) NOT NULL,
  ADD COLUMN `added` DATETIME DEFAULT CURRENT_TIMESTAMP;
