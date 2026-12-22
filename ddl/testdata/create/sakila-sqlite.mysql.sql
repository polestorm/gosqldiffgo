-- note: table actor: attached objects written for sqlite are not carried over
-- note: table country: attached objects written for sqlite are not carried over
-- note: table city: attached objects written for sqlite are not carried over
-- note: table address: attached objects written for sqlite are not carried over
-- note: table language: attached objects written for sqlite are not carried over
-- note: table category: attached objects written for sqlite are not carried over
-- note: table customer: attached objects written for sqlite are not carried over
-- note: table film: attached objects written for sqlite are not carried over
-- note: table film: check expressions are carried over as written for sqlite
-- note: table film_actor: attached objects written for sqlite are not carried over
-- note: table film_category: attached objects written for sqlite are not carried over
-- note: table inventory: attached objects written for sqlite are not carried over
-- note: table staff: attached objects written for sqlite are not carried over
-- note: table store: attached objects written for sqlite are not carried over
-- note: table payment: attached objects written for sqlite are not carried over
-- note: table rental: attached objects written for sqlite are not carried over

CREATE TABLE `actor` (
  `actor_id` BIGINT NOT NULL AUTO_INCREMENT,
  `first_name` VARCHAR(45) NOT NULL,
  `last_name` VARCHAR(45) NOT NULL,
  `last_update` DATETIME NOT NULL,
  PRIMARY KEY (`actor_id`)
);
CREATE TABLE `country` (
  `country_id` BIGINT NOT NULL AUTO_INCREMENT,
  `country` VARCHAR(50) NOT NULL,
  `last_update` DATETIME,
  PRIMARY KEY (`country_id`)
);
CREATE TABLE `city` (
  `city_id` BIGINT NOT NULL AUTO_INCREMENT,
  `city` VARCHAR(50) NOT NULL,
  `country_id` BIGINT NOT NULL,
  `last_update` DATETIME NOT NULL,
  PRIMARY KEY (`city_id`)
);
CREATE TABLE `address` (
  `address_id` BIGINT NOT NULL AUTO_INCREMENT,
  `address` VARCHAR(50) NOT NULL,
  `address2` VARCHAR(50),
  `district` VARCHAR(20) NOT NULL,
  `city_id` BIGINT NOT NULL,
  `postal_code` VARCHAR(10),
  `phone` VARCHAR(20) NOT NULL,
  `last_update` DATETIME NOT NULL,
  PRIMARY KEY (`address_id`)
);
CREATE TABLE `language` (
  `language_id` BIGINT NOT NULL AUTO_INCREMENT,
  `name` VARCHAR(20) NOT NULL,
  `last_update` DATETIME NOT NULL,
  PRIMARY KEY (`language_id`)
);
CREATE TABLE `category` (
  `category_id` BIGINT NOT NULL AUTO_INCREMENT,
  `name` VARCHAR(25) NOT NULL,
  `last_update` DATETIME NOT NULL,
  PRIMARY KEY (`category_id`)
);
CREATE TABLE `customer` (
  `customer_id` BIGINT NOT NULL AUTO_INCREMENT,
  `store_id` BIGINT NOT NULL,
  `first_name` VARCHAR(45) NOT NULL,
  `last_name` VARCHAR(45) NOT NULL,
  `email` VARCHAR(50),
  `address_id` BIGINT NOT NULL,
  `active` VARCHAR(1) NOT NULL DEFAULT 'Y',
  `create_date` DATETIME NOT NULL,
  `last_update` DATETIME NOT NULL,
  PRIMARY KEY (`customer_id`)
);
CREATE TABLE `film` (
  `film_id` BIGINT NOT NULL AUTO_INCREMENT,
  `title` VARCHAR(255) NOT NULL,
  `description` TEXT,
  `release_year` VARCHAR(4),
  `language_id` BIGINT NOT NULL,
  `original_language_id` BIGINT,
  `rental_duration` SMALLINT NOT NULL DEFAULT 3,
  `rental_rate` DECIMAL(4,2) NOT NULL DEFAULT 4.99,
  `length` SMALLINT,
  `replacement_cost` DECIMAL(5,2) NOT NULL DEFAULT 19.99,
  `rating` VARCHAR(10) DEFAULT 'G',
  `special_features` VARCHAR(100),
  `last_update` DATETIME NOT NULL,
  PRIMARY KEY (`film_id`),
  CONSTRAINT `CHECK_special_features` CHECK (special_features is null or special_features like '%Trailers%' or special_features like '%Commentaries%' or special_features like '%Deleted Scenes%' or special_features like '%Behind the Scenes%'),
  CONSTRAINT `CHECK_special_rating` CHECK (rating in ('G','PG','PG-13','R','NC-17'))
);
CREATE TABLE `film_actor` (
  `actor_id` BIGINT NOT NULL,
  `film_id` BIGINT NOT NULL,
  `last_update` DATETIME NOT NULL,
  PRIMARY KEY (`actor_id`, `film_id`)
);
CREATE TABLE `film_category` (
  `film_id` BIGINT NOT NULL,
  `category_id` BIGINT NOT NULL,
  `last_update` DATETIME NOT NULL,
  PRIMARY KEY (`film_id`, `category_id`)
);
CREATE TABLE `film_text` (
  `film_id` BIGINT NOT NULL AUTO_INCREMENT,
  `title` VARCHAR(255) NOT NULL,
  `description` TEXT,
  PRIMARY KEY (`film_id`)
);
CREATE TABLE `inventory` (
  `inventory_id` BIGINT NOT NULL AUTO_INCREMENT,
  `film_id` BIGINT NOT NULL,
  `store_id` BIGINT NOT NULL,
  `last_update` DATETIME NOT NULL,
  PRIMARY KEY (`inventory_id`)
);
CREATE TABLE `staff` (
  `staff_id` BIGINT NOT NULL AUTO_INCREMENT,
  `first_name` VARCHAR(45) NOT NULL,
  `last_name` VARCHAR(45) NOT NULL,
  `address_id` BIGINT NOT NULL,
  `picture` LONGBLOB,
  `email` VARCHAR(50),
  `store_id` BIGINT NOT NULL,
  `active` SMALLINT NOT NULL DEFAULT 1,
  `username` VARCHAR(16) NOT NULL,
  `password` VARCHAR(40),
  `last_update` DATETIME NOT NULL,
  PRIMARY KEY (`staff_id`)
);
CREATE TABLE `store` (
  `store_id` BIGINT NOT NULL AUTO_INCREMENT,
  `manager_staff_id` BIGINT NOT NULL,
  `address_id` BIGINT NOT NULL,
  `last_update` DATETIME NOT NULL,
  PRIMARY KEY (`store_id`)
);
CREATE TABLE `payment` (
  `payment_id` BIGINT NOT NULL AUTO_INCREMENT,
  `customer_id` BIGINT NOT NULL,
  `staff_id` BIGINT NOT NULL,
  `rental_id` BIGINT,
  `amount` DECIMAL(5,2) NOT NULL,
  `payment_date` DATETIME NOT NULL,
  `last_update` DATETIME NOT NULL,
  PRIMARY KEY (`payment_id`)
);
CREATE TABLE `rental` (
  `rental_id` BIGINT NOT NULL AUTO_INCREMENT,
  `rental_date` DATETIME NOT NULL,
  `inventory_id` BIGINT NOT NULL,
  `customer_id` BIGINT NOT NULL,
  `return_date` DATETIME,
  `staff_id` BIGINT NOT NULL,
  `last_update` DATETIME NOT NULL,
  PRIMARY KEY (`rental_id`)
);
CREATE INDEX `idx_actor_last_name` ON `actor` (`last_name`);
CREATE INDEX `idx_fk_country_id` ON `city` (`country_id`);
CREATE INDEX `idx_fk_city_id` ON `address` (`city_id`);
CREATE INDEX `idx_customer_fk_store_id` ON `customer` (`store_id`);
CREATE INDEX `idx_customer_fk_address_id` ON `customer` (`address_id`);
CREATE INDEX `idx_customer_last_name` ON `customer` (`last_name`);
CREATE INDEX `idx_fk_language_id` ON `film` (`language_id`);
CREATE INDEX `idx_fk_original_language_id` ON `film` (`original_language_id`);
CREATE INDEX `idx_fk_film_actor_film` ON `film_actor` (`film_id`);
CREATE INDEX `idx_fk_film_actor_actor` ON `film_actor` (`actor_id`);
CREATE INDEX `idx_fk_film_category_film` ON `film_category` (`film_id`);
CREATE INDEX `idx_fk_film_category_category` ON `film_category` (`category_id`);
CREATE INDEX `idx_fk_film_id` ON `inventory` (`film_id`);
CREATE INDEX `idx_fk_film_id_store_id` ON `inventory` (`store_id`, `film_id`);
CREATE INDEX `idx_fk_staff_store_id` ON `staff` (`store_id`);
CREATE INDEX `idx_fk_staff_address_id` ON `staff` (`address_id`);
CREATE INDEX `idx_store_fk_manager_staff_id` ON `store` (`manager_staff_id`);
CREATE INDEX `idx_fk_store_address` ON `store` (`address_id`);
CREATE INDEX `idx_fk_staff_id` ON `payment` (`staff_id`);
CREATE INDEX `idx_fk_customer_id` ON `payment` (`customer_id`);
CREATE INDEX `idx_rental_fk_inventory_id` ON `rental` (`inventory_id`);
CREATE INDEX `idx_rental_fk_customer_id` ON `rental` (`customer_id`);
CREATE INDEX `idx_rental_fk_staff_id` ON `rental` (`staff_id`);
CREATE UNIQUE INDEX `idx_rental_uq` ON `rental` (`rental_date`, `inventory_id`, `customer_id`);
ALTER TABLE `city` ADD CONSTRAINT `fk_city_country` FOREIGN KEY (`country_id`) REFERENCES `country` (`country_id`) ON UPDATE CASCADE;
ALTER TABLE `address` ADD CONSTRAINT `fk_address_city` FOREIGN KEY (`city_id`) REFERENCES `city` (`city_id`) ON UPDATE CASCADE;
ALTER TABLE `customer` ADD CONSTRAINT `fk_customer_store` FOREIGN KEY (`store_id`) REFERENCES `store` (`store_id`) ON UPDATE CASCADE;
ALTER TABLE `customer` ADD CONSTRAINT `fk_customer_address` FOREIGN KEY (`address_id`) REFERENCES `address` (`address_id`) ON UPDATE CASCADE;
ALTER TABLE `film` ADD CONSTRAINT `fk_film_language` FOREIGN KEY (`language_id`) REFERENCES `language` (`language_id`);
ALTER TABLE `film` ADD CONSTRAINT `fk_film_language_original` FOREIGN KEY (`original_language_id`) REFERENCES `language` (`language_id`);
ALTER TABLE `film_actor` ADD CONSTRAINT `fk_film_actor_actor` FOREIGN KEY (`actor_id`) REFERENCES `actor` (`actor_id`) ON UPDATE CASCADE;
ALTER TABLE `film_actor` ADD CONSTRAINT `fk_film_actor_film` FOREIGN KEY (`film_id`) REFERENCES `film` (`film_id`) ON UPDATE CASCADE;
ALTER TABLE `film_category` ADD CONSTRAINT `fk_film_category_film` FOREIGN KEY (`film_id`) REFERENCES `film` (`film_id`) ON UPDATE CASCADE;
ALTER TABLE `film_category` ADD CONSTRAINT `fk_film_category_category` FOREIGN KEY (`category_id`) REFERENCES `category` (`category_id`) ON UPDATE CASCADE;
ALTER TABLE `inventory` ADD CONSTRAINT `fk_inventory_store` FOREIGN KEY (`store_id`) REFERENCES `store` (`store_id`) ON UPDATE CASCADE;
ALTER TABLE `inventory` ADD CONSTRAINT `fk_inventory_film` FOREIGN KEY (`film_id`) REFERENCES `film` (`film_id`) ON UPDATE CASCADE;
ALTER TABLE `staff` ADD CONSTRAINT `fk_staff_store` FOREIGN KEY (`store_id`) REFERENCES `store` (`store_id`) ON UPDATE CASCADE;
ALTER TABLE `staff` ADD CONSTRAINT `fk_staff_address` FOREIGN KEY (`address_id`) REFERENCES `address` (`address_id`) ON UPDATE CASCADE;
ALTER TABLE `store` ADD CONSTRAINT `fk_store_staff` FOREIGN KEY (`manager_staff_id`) REFERENCES `staff` (`staff_id`);
ALTER TABLE `store` ADD CONSTRAINT `fk_store_address` FOREIGN KEY (`address_id`) REFERENCES `address` (`address_id`);
ALTER TABLE `payment` ADD CONSTRAINT `fk_payment_rental` FOREIGN KEY (`rental_id`) REFERENCES `rental` (`rental_id`) ON DELETE SET NULL ON UPDATE CASCADE;
ALTER TABLE `payment` ADD CONSTRAINT `fk_payment_customer` FOREIGN KEY (`customer_id`) REFERENCES `customer` (`customer_id`);
ALTER TABLE `payment` ADD CONSTRAINT `fk_payment_staff` FOREIGN KEY (`staff_id`) REFERENCES `staff` (`staff_id`);
ALTER TABLE `rental` ADD CONSTRAINT `fk_rental_staff` FOREIGN KEY (`staff_id`) REFERENCES `staff` (`staff_id`);
ALTER TABLE `rental` ADD CONSTRAINT `fk_rental_inventory` FOREIGN KEY (`inventory_id`) REFERENCES `inventory` (`inventory_id`);
ALTER TABLE `rental` ADD CONSTRAINT `fk_rental_customer` FOREIGN KEY (`customer_id`) REFERENCES `customer` (`customer_id`);
