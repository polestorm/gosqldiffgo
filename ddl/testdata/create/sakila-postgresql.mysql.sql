-- note: table film: the index film_fulltext_idx becomes a plain index
-- note: column film.release_year: the type other year has no counterpart in mysql and becomes text
-- note: column film.rating: the type other mpaa_rating has no counterpart in mysql and becomes text
-- note: column film.special_features: the type other text[] has no counterpart in mysql and becomes text
-- note: column film.fulltext: the type other tsvector has no counterpart in mysql and becomes text
-- note: table film: the index film_fulltext_idx is not carried over, because mysql cannot index the text column fulltext without a prefix length
-- note: column customer.create_date: the default expression ('now'::text)::date is written for postgresql and is not carried over
-- note: table payment: the foreign key on rental_id loses ON DELETE SET NULL, because mysql does not take it on a column that is not null

CREATE TABLE `actor` (
  `actor_id` INT NOT NULL AUTO_INCREMENT,
  `first_name` VARCHAR(45) NOT NULL,
  `last_name` VARCHAR(45) NOT NULL,
  `last_update` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT `actor_pkey` PRIMARY KEY (`actor_id`)
);
CREATE TABLE `category` (
  `category_id` INT NOT NULL AUTO_INCREMENT,
  `name` VARCHAR(25) NOT NULL,
  `last_update` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT `category_pkey` PRIMARY KEY (`category_id`)
);
CREATE TABLE `film` (
  `film_id` INT NOT NULL AUTO_INCREMENT,
  `title` VARCHAR(255) NOT NULL,
  `description` TEXT,
  `release_year` TEXT,
  `language_id` INT NOT NULL,
  `original_language_id` INT,
  `rental_duration` SMALLINT NOT NULL DEFAULT 3,
  `rental_rate` DECIMAL(4,2) NOT NULL DEFAULT 4.99,
  `length` SMALLINT,
  `replacement_cost` DECIMAL(5,2) NOT NULL DEFAULT 19.99,
  `rating` TEXT DEFAULT ('G'),
  `last_update` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `special_features` TEXT,
  `fulltext` TEXT NOT NULL,
  CONSTRAINT `film_pkey` PRIMARY KEY (`film_id`)
);
CREATE TABLE `film_actor` (
  `actor_id` INT NOT NULL,
  `film_id` INT NOT NULL,
  `last_update` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT `film_actor_pkey` PRIMARY KEY (`actor_id`, `film_id`)
);
CREATE TABLE `film_category` (
  `film_id` INT NOT NULL,
  `category_id` INT NOT NULL,
  `last_update` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT `film_category_pkey` PRIMARY KEY (`film_id`, `category_id`)
);
CREATE TABLE `address` (
  `address_id` INT NOT NULL AUTO_INCREMENT,
  `address` VARCHAR(50) NOT NULL,
  `address2` VARCHAR(50),
  `district` VARCHAR(20) NOT NULL,
  `city_id` INT NOT NULL,
  `postal_code` VARCHAR(10),
  `phone` VARCHAR(20) NOT NULL,
  `last_update` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT `address_pkey` PRIMARY KEY (`address_id`)
);
CREATE TABLE `city` (
  `city_id` INT NOT NULL AUTO_INCREMENT,
  `city` VARCHAR(50) NOT NULL,
  `country_id` INT NOT NULL,
  `last_update` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT `city_pkey` PRIMARY KEY (`city_id`)
);
CREATE TABLE `country` (
  `country_id` INT NOT NULL AUTO_INCREMENT,
  `country` VARCHAR(50) NOT NULL,
  `last_update` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT `country_pkey` PRIMARY KEY (`country_id`)
);
CREATE TABLE `customer` (
  `customer_id` INT NOT NULL AUTO_INCREMENT,
  `store_id` INT NOT NULL,
  `first_name` VARCHAR(45) NOT NULL,
  `last_name` VARCHAR(45) NOT NULL,
  `email` VARCHAR(50),
  `address_id` INT NOT NULL,
  `activebool` TINYINT(1) NOT NULL DEFAULT 1,
  `create_date` DATE NOT NULL,
  `last_update` DATETIME DEFAULT CURRENT_TIMESTAMP,
  `active` INT,
  CONSTRAINT `customer_pkey` PRIMARY KEY (`customer_id`)
);
CREATE TABLE `inventory` (
  `inventory_id` INT NOT NULL AUTO_INCREMENT,
  `film_id` INT NOT NULL,
  `store_id` INT NOT NULL,
  `last_update` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT `inventory_pkey` PRIMARY KEY (`inventory_id`)
);
CREATE TABLE `language` (
  `language_id` INT NOT NULL AUTO_INCREMENT,
  `name` VARCHAR(20) NOT NULL,
  `last_update` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT `language_pkey` PRIMARY KEY (`language_id`)
);
CREATE TABLE `payment` (
  `payment_id` INT NOT NULL AUTO_INCREMENT,
  `customer_id` INT NOT NULL,
  `staff_id` INT NOT NULL,
  `rental_id` INT NOT NULL,
  `amount` DECIMAL(5,2) NOT NULL,
  `payment_date` DATETIME NOT NULL,
  CONSTRAINT `payment_pkey` PRIMARY KEY (`payment_id`)
);
CREATE TABLE `rental` (
  `rental_id` INT NOT NULL AUTO_INCREMENT,
  `rental_date` DATETIME NOT NULL,
  `inventory_id` INT NOT NULL,
  `customer_id` INT NOT NULL,
  `return_date` DATETIME,
  `staff_id` INT NOT NULL,
  `last_update` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT `rental_pkey` PRIMARY KEY (`rental_id`)
);
CREATE TABLE `staff` (
  `staff_id` INT NOT NULL AUTO_INCREMENT,
  `first_name` VARCHAR(45) NOT NULL,
  `last_name` VARCHAR(45) NOT NULL,
  `address_id` INT NOT NULL,
  `email` VARCHAR(50),
  `store_id` INT NOT NULL,
  `active` TINYINT(1) NOT NULL DEFAULT 1,
  `username` VARCHAR(16) NOT NULL,
  `password` VARCHAR(40),
  `last_update` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `picture` LONGBLOB,
  CONSTRAINT `staff_pkey` PRIMARY KEY (`staff_id`)
);
CREATE TABLE `store` (
  `store_id` INT NOT NULL AUTO_INCREMENT,
  `manager_staff_id` INT NOT NULL,
  `address_id` INT NOT NULL,
  `last_update` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT `store_pkey` PRIMARY KEY (`store_id`)
);
CREATE INDEX `idx_actor_last_name` ON `actor` (`last_name`);
CREATE INDEX `idx_fk_language_id` ON `film` (`language_id`);
CREATE INDEX `idx_fk_original_language_id` ON `film` (`original_language_id`);
CREATE INDEX `idx_title` ON `film` (`title`);
CREATE INDEX `idx_fk_film_id` ON `film_actor` (`film_id`);
CREATE INDEX `idx_fk_city_id` ON `address` (`city_id`);
CREATE INDEX `idx_fk_country_id` ON `city` (`country_id`);
CREATE INDEX `idx_fk_address_id` ON `customer` (`address_id`);
CREATE INDEX `idx_fk_store_id` ON `customer` (`store_id`);
CREATE INDEX `idx_last_name` ON `customer` (`last_name`);
CREATE INDEX `idx_store_id_film_id` ON `inventory` (`store_id`, `film_id`);
CREATE INDEX `idx_fk_customer_id` ON `payment` (`customer_id`);
CREATE INDEX `idx_fk_staff_id` ON `payment` (`staff_id`);
CREATE INDEX `idx_fk_inventory_id` ON `rental` (`inventory_id`);
CREATE UNIQUE INDEX `idx_unq_rental_rental_date_inventory_id_customer_id` ON `rental` (`rental_date`, `inventory_id`, `customer_id`);
CREATE UNIQUE INDEX `idx_unq_manager_staff_id` ON `store` (`manager_staff_id`);
ALTER TABLE `film` ADD CONSTRAINT `film_language_id_fkey` FOREIGN KEY (`language_id`) REFERENCES `language` (`language_id`) ON DELETE RESTRICT ON UPDATE CASCADE;
ALTER TABLE `film` ADD CONSTRAINT `film_original_language_id_fkey` FOREIGN KEY (`original_language_id`) REFERENCES `language` (`language_id`) ON DELETE RESTRICT ON UPDATE CASCADE;
ALTER TABLE `film_actor` ADD CONSTRAINT `film_actor_actor_id_fkey` FOREIGN KEY (`actor_id`) REFERENCES `actor` (`actor_id`) ON DELETE RESTRICT ON UPDATE CASCADE;
ALTER TABLE `film_actor` ADD CONSTRAINT `film_actor_film_id_fkey` FOREIGN KEY (`film_id`) REFERENCES `film` (`film_id`) ON DELETE RESTRICT ON UPDATE CASCADE;
ALTER TABLE `film_category` ADD CONSTRAINT `film_category_category_id_fkey` FOREIGN KEY (`category_id`) REFERENCES `category` (`category_id`) ON DELETE RESTRICT ON UPDATE CASCADE;
ALTER TABLE `film_category` ADD CONSTRAINT `film_category_film_id_fkey` FOREIGN KEY (`film_id`) REFERENCES `film` (`film_id`) ON DELETE RESTRICT ON UPDATE CASCADE;
ALTER TABLE `address` ADD CONSTRAINT `address_city_id_fkey` FOREIGN KEY (`city_id`) REFERENCES `city` (`city_id`) ON DELETE RESTRICT ON UPDATE CASCADE;
ALTER TABLE `city` ADD CONSTRAINT `city_country_id_fkey` FOREIGN KEY (`country_id`) REFERENCES `country` (`country_id`) ON DELETE RESTRICT ON UPDATE CASCADE;
ALTER TABLE `customer` ADD CONSTRAINT `customer_address_id_fkey` FOREIGN KEY (`address_id`) REFERENCES `address` (`address_id`) ON DELETE RESTRICT ON UPDATE CASCADE;
ALTER TABLE `customer` ADD CONSTRAINT `customer_store_id_fkey` FOREIGN KEY (`store_id`) REFERENCES `store` (`store_id`) ON DELETE RESTRICT ON UPDATE CASCADE;
ALTER TABLE `inventory` ADD CONSTRAINT `inventory_film_id_fkey` FOREIGN KEY (`film_id`) REFERENCES `film` (`film_id`) ON DELETE RESTRICT ON UPDATE CASCADE;
ALTER TABLE `inventory` ADD CONSTRAINT `inventory_store_id_fkey` FOREIGN KEY (`store_id`) REFERENCES `store` (`store_id`) ON DELETE RESTRICT ON UPDATE CASCADE;
ALTER TABLE `payment` ADD CONSTRAINT `payment_customer_id_fkey` FOREIGN KEY (`customer_id`) REFERENCES `customer` (`customer_id`) ON DELETE RESTRICT ON UPDATE CASCADE;
ALTER TABLE `payment` ADD CONSTRAINT `payment_rental_id_fkey` FOREIGN KEY (`rental_id`) REFERENCES `rental` (`rental_id`) ON UPDATE CASCADE;
ALTER TABLE `payment` ADD CONSTRAINT `payment_staff_id_fkey` FOREIGN KEY (`staff_id`) REFERENCES `staff` (`staff_id`) ON DELETE RESTRICT ON UPDATE CASCADE;
ALTER TABLE `rental` ADD CONSTRAINT `rental_customer_id_fkey` FOREIGN KEY (`customer_id`) REFERENCES `customer` (`customer_id`) ON DELETE RESTRICT ON UPDATE CASCADE;
ALTER TABLE `rental` ADD CONSTRAINT `rental_inventory_id_fkey` FOREIGN KEY (`inventory_id`) REFERENCES `inventory` (`inventory_id`) ON DELETE RESTRICT ON UPDATE CASCADE;
ALTER TABLE `rental` ADD CONSTRAINT `rental_staff_id_fkey` FOREIGN KEY (`staff_id`) REFERENCES `staff` (`staff_id`) ON DELETE RESTRICT ON UPDATE CASCADE;
ALTER TABLE `staff` ADD CONSTRAINT `staff_address_id_fkey` FOREIGN KEY (`address_id`) REFERENCES `address` (`address_id`) ON DELETE RESTRICT ON UPDATE CASCADE;
ALTER TABLE `staff` ADD CONSTRAINT `staff_store_id_fkey` FOREIGN KEY (`store_id`) REFERENCES `store` (`store_id`);
ALTER TABLE `store` ADD CONSTRAINT `store_address_id_fkey` FOREIGN KEY (`address_id`) REFERENCES `address` (`address_id`) ON DELETE RESTRICT ON UPDATE CASCADE;
ALTER TABLE `store` ADD CONSTRAINT `store_manager_staff_id_fkey` FOREIGN KEY (`manager_staff_id`) REFERENCES `staff` (`staff_id`) ON DELETE RESTRICT ON UPDATE CASCADE;
