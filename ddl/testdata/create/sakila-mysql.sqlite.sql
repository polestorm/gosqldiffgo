-- note: column film.rating: the type other enum('G','PG','PG-13','R','NC-17') has no counterpart in sqlite and becomes text
-- note: column film.special_features: the type other set('Trailers','Commentaries','Deleted Scenes','Behind the Scenes') has no counterpart in sqlite and becomes text
-- note: table film_text: the index idx_title_description becomes a plain index
-- note: column staff.password: the collation utf8mb3_bin is named for mysql and is not carried over
-- note: table inventory: the index idx_fk_film_id is named inventory_idx_fk_film_id, because sqlite needs index names that differ in the whole schema
-- note: table rental: the index idx_fk_customer_id is named rental_idx_fk_customer_id, because sqlite needs index names that differ in the whole schema
-- note: table rental: the index idx_fk_staff_id is named rental_idx_fk_staff_id, because sqlite needs index names that differ in the whole schema
-- note: table staff: the index idx_fk_store_id is named staff_idx_fk_store_id, because sqlite needs index names that differ in the whole schema
-- note: table staff: the index idx_fk_address_id is named staff_idx_fk_address_id, because sqlite needs index names that differ in the whole schema
-- note: table store: the index idx_fk_address_id is named store_idx_fk_address_id, because sqlite needs index names that differ in the whole schema

CREATE TABLE "actor" (
  "actor_id" INTEGER PRIMARY KEY,
  "first_name" VARCHAR(45) NOT NULL,
  "last_name" VARCHAR(45) NOT NULL,
  "last_update" DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE "address" (
  "address_id" INTEGER PRIMARY KEY,
  "address" VARCHAR(50) NOT NULL,
  "address2" VARCHAR(50),
  "district" VARCHAR(20) NOT NULL,
  "city_id" INTEGER NOT NULL,
  "postal_code" VARCHAR(10),
  "phone" VARCHAR(20) NOT NULL,
  "last_update" DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT "fk_address_city" FOREIGN KEY ("city_id") REFERENCES "city" ("city_id") ON DELETE RESTRICT ON UPDATE CASCADE
);
CREATE TABLE "category" (
  "category_id" INTEGER PRIMARY KEY,
  "name" VARCHAR(25) NOT NULL,
  "last_update" DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE "city" (
  "city_id" INTEGER PRIMARY KEY,
  "city" VARCHAR(50) NOT NULL,
  "country_id" INTEGER NOT NULL,
  "last_update" DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT "fk_city_country" FOREIGN KEY ("country_id") REFERENCES "country" ("country_id") ON DELETE RESTRICT ON UPDATE CASCADE
);
CREATE TABLE "country" (
  "country_id" INTEGER PRIMARY KEY,
  "country" VARCHAR(50) NOT NULL,
  "last_update" DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE "customer" (
  "customer_id" INTEGER PRIMARY KEY,
  "store_id" INTEGER NOT NULL,
  "first_name" VARCHAR(45) NOT NULL,
  "last_name" VARCHAR(45) NOT NULL,
  "email" VARCHAR(50),
  "address_id" INTEGER NOT NULL,
  "active" BOOLEAN NOT NULL DEFAULT 1,
  "create_date" DATETIME NOT NULL,
  "last_update" DATETIME DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT "fk_customer_address" FOREIGN KEY ("address_id") REFERENCES "address" ("address_id") ON DELETE RESTRICT ON UPDATE CASCADE,
  CONSTRAINT "fk_customer_store" FOREIGN KEY ("store_id") REFERENCES "store" ("store_id") ON DELETE RESTRICT ON UPDATE CASCADE
);
CREATE TABLE "film" (
  "film_id" INTEGER PRIMARY KEY,
  "title" VARCHAR(255) NOT NULL,
  "description" TEXT,
  "release_year" INTEGER,
  "language_id" INTEGER NOT NULL,
  "original_language_id" INTEGER,
  "rental_duration" INTEGER NOT NULL DEFAULT 3,
  "rental_rate" DECIMAL(4,2) NOT NULL DEFAULT 4.99,
  "length" INTEGER,
  "replacement_cost" DECIMAL(5,2) NOT NULL DEFAULT 19.99,
  "rating" TEXT DEFAULT 'G',
  "special_features" TEXT,
  "last_update" DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT "fk_film_language" FOREIGN KEY ("language_id") REFERENCES "language" ("language_id") ON DELETE RESTRICT ON UPDATE CASCADE,
  CONSTRAINT "fk_film_language_original" FOREIGN KEY ("original_language_id") REFERENCES "language" ("language_id") ON DELETE RESTRICT ON UPDATE CASCADE
);
CREATE TABLE "film_actor" (
  "actor_id" INTEGER NOT NULL,
  "film_id" INTEGER NOT NULL,
  "last_update" DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("actor_id", "film_id"),
  CONSTRAINT "fk_film_actor_actor" FOREIGN KEY ("actor_id") REFERENCES "actor" ("actor_id") ON DELETE RESTRICT ON UPDATE CASCADE,
  CONSTRAINT "fk_film_actor_film" FOREIGN KEY ("film_id") REFERENCES "film" ("film_id") ON DELETE RESTRICT ON UPDATE CASCADE
);
CREATE TABLE "film_category" (
  "film_id" INTEGER NOT NULL,
  "category_id" INTEGER NOT NULL,
  "last_update" DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("film_id", "category_id"),
  CONSTRAINT "fk_film_category_film" FOREIGN KEY ("film_id") REFERENCES "film" ("film_id") ON DELETE RESTRICT ON UPDATE CASCADE,
  CONSTRAINT "fk_film_category_category" FOREIGN KEY ("category_id") REFERENCES "category" ("category_id") ON DELETE RESTRICT ON UPDATE CASCADE
);
CREATE TABLE "film_text" (
  "film_id" INTEGER PRIMARY KEY,
  "title" VARCHAR(255) NOT NULL,
  "description" TEXT
);
CREATE TABLE "inventory" (
  "inventory_id" INTEGER PRIMARY KEY,
  "film_id" INTEGER NOT NULL,
  "store_id" INTEGER NOT NULL,
  "last_update" DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT "fk_inventory_store" FOREIGN KEY ("store_id") REFERENCES "store" ("store_id") ON DELETE RESTRICT ON UPDATE CASCADE,
  CONSTRAINT "fk_inventory_film" FOREIGN KEY ("film_id") REFERENCES "film" ("film_id") ON DELETE RESTRICT ON UPDATE CASCADE
);
CREATE TABLE "language" (
  "language_id" INTEGER PRIMARY KEY,
  "name" VARCHAR(20) NOT NULL,
  "last_update" DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE "payment" (
  "payment_id" INTEGER PRIMARY KEY,
  "customer_id" INTEGER NOT NULL,
  "staff_id" INTEGER NOT NULL,
  "rental_id" INTEGER,
  "amount" DECIMAL(5,2) NOT NULL,
  "payment_date" DATETIME NOT NULL,
  "last_update" DATETIME DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT "fk_payment_rental" FOREIGN KEY ("rental_id") REFERENCES "rental" ("rental_id") ON DELETE SET NULL ON UPDATE CASCADE,
  CONSTRAINT "fk_payment_customer" FOREIGN KEY ("customer_id") REFERENCES "customer" ("customer_id") ON DELETE RESTRICT ON UPDATE CASCADE,
  CONSTRAINT "fk_payment_staff" FOREIGN KEY ("staff_id") REFERENCES "staff" ("staff_id") ON DELETE RESTRICT ON UPDATE CASCADE
);
CREATE TABLE "rental" (
  "rental_id" INTEGER PRIMARY KEY,
  "rental_date" DATETIME NOT NULL,
  "inventory_id" INTEGER NOT NULL,
  "customer_id" INTEGER NOT NULL,
  "return_date" DATETIME,
  "staff_id" INTEGER NOT NULL,
  "last_update" DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE ("rental_date", "inventory_id", "customer_id"),
  CONSTRAINT "fk_rental_staff" FOREIGN KEY ("staff_id") REFERENCES "staff" ("staff_id") ON DELETE RESTRICT ON UPDATE CASCADE,
  CONSTRAINT "fk_rental_inventory" FOREIGN KEY ("inventory_id") REFERENCES "inventory" ("inventory_id") ON DELETE RESTRICT ON UPDATE CASCADE,
  CONSTRAINT "fk_rental_customer" FOREIGN KEY ("customer_id") REFERENCES "customer" ("customer_id") ON DELETE RESTRICT ON UPDATE CASCADE
);
CREATE TABLE "staff" (
  "staff_id" INTEGER PRIMARY KEY,
  "first_name" VARCHAR(45) NOT NULL,
  "last_name" VARCHAR(45) NOT NULL,
  "address_id" INTEGER NOT NULL,
  "picture" BLOB,
  "email" VARCHAR(50),
  "store_id" INTEGER NOT NULL,
  "active" BOOLEAN NOT NULL DEFAULT 1,
  "username" VARCHAR(16) NOT NULL,
  "password" VARCHAR(40),
  "last_update" DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT "fk_staff_store" FOREIGN KEY ("store_id") REFERENCES "store" ("store_id") ON DELETE RESTRICT ON UPDATE CASCADE,
  CONSTRAINT "fk_staff_address" FOREIGN KEY ("address_id") REFERENCES "address" ("address_id") ON DELETE RESTRICT ON UPDATE CASCADE
);
CREATE TABLE "store" (
  "store_id" INTEGER PRIMARY KEY,
  "manager_staff_id" INTEGER NOT NULL,
  "address_id" INTEGER NOT NULL,
  "last_update" DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT "idx_unique_manager" UNIQUE ("manager_staff_id"),
  CONSTRAINT "fk_store_staff" FOREIGN KEY ("manager_staff_id") REFERENCES "staff" ("staff_id") ON DELETE RESTRICT ON UPDATE CASCADE,
  CONSTRAINT "fk_store_address" FOREIGN KEY ("address_id") REFERENCES "address" ("address_id") ON DELETE RESTRICT ON UPDATE CASCADE
);
CREATE INDEX "idx_actor_last_name" ON "actor" ("last_name");
CREATE INDEX "idx_fk_city_id" ON "address" ("city_id");
CREATE INDEX "idx_fk_country_id" ON "city" ("country_id");
CREATE INDEX "idx_fk_store_id" ON "customer" ("store_id");
CREATE INDEX "idx_fk_address_id" ON "customer" ("address_id");
CREATE INDEX "idx_last_name" ON "customer" ("last_name");
CREATE INDEX "idx_title" ON "film" ("title");
CREATE INDEX "idx_fk_language_id" ON "film" ("language_id");
CREATE INDEX "idx_fk_original_language_id" ON "film" ("original_language_id");
CREATE INDEX "idx_fk_film_id" ON "film_actor" ("film_id");
CREATE INDEX "idx_title_description" ON "film_text" ("title", "description");
CREATE INDEX "inventory_idx_fk_film_id" ON "inventory" ("film_id");
CREATE INDEX "idx_store_id_film_id" ON "inventory" ("store_id", "film_id");
CREATE INDEX "idx_fk_staff_id" ON "payment" ("staff_id");
CREATE INDEX "idx_fk_customer_id" ON "payment" ("customer_id");
CREATE INDEX "idx_fk_inventory_id" ON "rental" ("inventory_id");
CREATE INDEX "rental_idx_fk_customer_id" ON "rental" ("customer_id");
CREATE INDEX "rental_idx_fk_staff_id" ON "rental" ("staff_id");
CREATE INDEX "staff_idx_fk_store_id" ON "staff" ("store_id");
CREATE INDEX "staff_idx_fk_address_id" ON "staff" ("address_id");
CREATE INDEX "store_idx_fk_address_id" ON "store" ("address_id");
