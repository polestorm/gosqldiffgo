-- note: table film: the index film_fulltext_idx becomes a plain index
-- note: column film.release_year: the type other year has no counterpart in sqlite and becomes text
-- note: column film.rating: the type other mpaa_rating has no counterpart in sqlite and becomes text
-- note: column film.special_features: the type other text[] has no counterpart in sqlite and becomes text
-- note: column film.fulltext: the type other tsvector has no counterpart in sqlite and becomes text
-- note: column customer.create_date: the default expression ('now'::text)::date is written for postgresql and is not carried over

CREATE TABLE "actor" (
  "actor_id" INTEGER PRIMARY KEY,
  "first_name" VARCHAR(45) NOT NULL,
  "last_name" VARCHAR(45) NOT NULL,
  "last_update" DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE "category" (
  "category_id" INTEGER PRIMARY KEY,
  "name" VARCHAR(25) NOT NULL,
  "last_update" DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE "film" (
  "film_id" INTEGER PRIMARY KEY,
  "title" VARCHAR(255) NOT NULL,
  "description" TEXT,
  "release_year" TEXT,
  "language_id" INTEGER NOT NULL,
  "original_language_id" INTEGER,
  "rental_duration" INTEGER NOT NULL DEFAULT 3,
  "rental_rate" DECIMAL(4,2) NOT NULL DEFAULT 4.99,
  "length" INTEGER,
  "replacement_cost" DECIMAL(5,2) NOT NULL DEFAULT 19.99,
  "rating" TEXT DEFAULT 'G',
  "last_update" DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "special_features" TEXT,
  "fulltext" TEXT NOT NULL,
  CONSTRAINT "film_language_id_fkey" FOREIGN KEY ("language_id") REFERENCES "language" ("language_id") ON DELETE RESTRICT ON UPDATE CASCADE,
  CONSTRAINT "film_original_language_id_fkey" FOREIGN KEY ("original_language_id") REFERENCES "language" ("language_id") ON DELETE RESTRICT ON UPDATE CASCADE
);
CREATE TABLE "film_actor" (
  "actor_id" INTEGER NOT NULL,
  "film_id" INTEGER NOT NULL,
  "last_update" DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT "film_actor_pkey" PRIMARY KEY ("actor_id", "film_id"),
  CONSTRAINT "film_actor_actor_id_fkey" FOREIGN KEY ("actor_id") REFERENCES "actor" ("actor_id") ON DELETE RESTRICT ON UPDATE CASCADE,
  CONSTRAINT "film_actor_film_id_fkey" FOREIGN KEY ("film_id") REFERENCES "film" ("film_id") ON DELETE RESTRICT ON UPDATE CASCADE
);
CREATE TABLE "film_category" (
  "film_id" INTEGER NOT NULL,
  "category_id" INTEGER NOT NULL,
  "last_update" DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT "film_category_pkey" PRIMARY KEY ("film_id", "category_id"),
  CONSTRAINT "film_category_category_id_fkey" FOREIGN KEY ("category_id") REFERENCES "category" ("category_id") ON DELETE RESTRICT ON UPDATE CASCADE,
  CONSTRAINT "film_category_film_id_fkey" FOREIGN KEY ("film_id") REFERENCES "film" ("film_id") ON DELETE RESTRICT ON UPDATE CASCADE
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
  CONSTRAINT "address_city_id_fkey" FOREIGN KEY ("city_id") REFERENCES "city" ("city_id") ON DELETE RESTRICT ON UPDATE CASCADE
);
CREATE TABLE "city" (
  "city_id" INTEGER PRIMARY KEY,
  "city" VARCHAR(50) NOT NULL,
  "country_id" INTEGER NOT NULL,
  "last_update" DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT "city_country_id_fkey" FOREIGN KEY ("country_id") REFERENCES "country" ("country_id") ON DELETE RESTRICT ON UPDATE CASCADE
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
  "activebool" BOOLEAN NOT NULL DEFAULT 1,
  "create_date" DATE NOT NULL,
  "last_update" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "active" INTEGER,
  CONSTRAINT "customer_address_id_fkey" FOREIGN KEY ("address_id") REFERENCES "address" ("address_id") ON DELETE RESTRICT ON UPDATE CASCADE,
  CONSTRAINT "customer_store_id_fkey" FOREIGN KEY ("store_id") REFERENCES "store" ("store_id") ON DELETE RESTRICT ON UPDATE CASCADE
);
CREATE TABLE "inventory" (
  "inventory_id" INTEGER PRIMARY KEY,
  "film_id" INTEGER NOT NULL,
  "store_id" INTEGER NOT NULL,
  "last_update" DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT "inventory_film_id_fkey" FOREIGN KEY ("film_id") REFERENCES "film" ("film_id") ON DELETE RESTRICT ON UPDATE CASCADE,
  CONSTRAINT "inventory_store_id_fkey" FOREIGN KEY ("store_id") REFERENCES "store" ("store_id") ON DELETE RESTRICT ON UPDATE CASCADE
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
  "rental_id" INTEGER NOT NULL,
  "amount" DECIMAL(5,2) NOT NULL,
  "payment_date" DATETIME NOT NULL,
  CONSTRAINT "payment_customer_id_fkey" FOREIGN KEY ("customer_id") REFERENCES "customer" ("customer_id") ON DELETE RESTRICT ON UPDATE CASCADE,
  CONSTRAINT "payment_rental_id_fkey" FOREIGN KEY ("rental_id") REFERENCES "rental" ("rental_id") ON DELETE SET NULL ON UPDATE CASCADE,
  CONSTRAINT "payment_staff_id_fkey" FOREIGN KEY ("staff_id") REFERENCES "staff" ("staff_id") ON DELETE RESTRICT ON UPDATE CASCADE
);
CREATE TABLE "rental" (
  "rental_id" INTEGER PRIMARY KEY,
  "rental_date" DATETIME NOT NULL,
  "inventory_id" INTEGER NOT NULL,
  "customer_id" INTEGER NOT NULL,
  "return_date" DATETIME,
  "staff_id" INTEGER NOT NULL,
  "last_update" DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT "rental_customer_id_fkey" FOREIGN KEY ("customer_id") REFERENCES "customer" ("customer_id") ON DELETE RESTRICT ON UPDATE CASCADE,
  CONSTRAINT "rental_inventory_id_fkey" FOREIGN KEY ("inventory_id") REFERENCES "inventory" ("inventory_id") ON DELETE RESTRICT ON UPDATE CASCADE,
  CONSTRAINT "rental_staff_id_fkey" FOREIGN KEY ("staff_id") REFERENCES "staff" ("staff_id") ON DELETE RESTRICT ON UPDATE CASCADE
);
CREATE TABLE "staff" (
  "staff_id" INTEGER PRIMARY KEY,
  "first_name" VARCHAR(45) NOT NULL,
  "last_name" VARCHAR(45) NOT NULL,
  "address_id" INTEGER NOT NULL,
  "email" VARCHAR(50),
  "store_id" INTEGER NOT NULL,
  "active" BOOLEAN NOT NULL DEFAULT 1,
  "username" VARCHAR(16) NOT NULL,
  "password" VARCHAR(40),
  "last_update" DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "picture" BLOB,
  CONSTRAINT "staff_address_id_fkey" FOREIGN KEY ("address_id") REFERENCES "address" ("address_id") ON DELETE RESTRICT ON UPDATE CASCADE,
  CONSTRAINT "staff_store_id_fkey" FOREIGN KEY ("store_id") REFERENCES "store" ("store_id")
);
CREATE TABLE "store" (
  "store_id" INTEGER PRIMARY KEY,
  "manager_staff_id" INTEGER NOT NULL,
  "address_id" INTEGER NOT NULL,
  "last_update" DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT "store_address_id_fkey" FOREIGN KEY ("address_id") REFERENCES "address" ("address_id") ON DELETE RESTRICT ON UPDATE CASCADE,
  CONSTRAINT "store_manager_staff_id_fkey" FOREIGN KEY ("manager_staff_id") REFERENCES "staff" ("staff_id") ON DELETE RESTRICT ON UPDATE CASCADE
);
CREATE INDEX "idx_actor_last_name" ON "actor" ("last_name");
CREATE INDEX "film_fulltext_idx" ON "film" ("fulltext");
CREATE INDEX "idx_fk_language_id" ON "film" ("language_id");
CREATE INDEX "idx_fk_original_language_id" ON "film" ("original_language_id");
CREATE INDEX "idx_title" ON "film" ("title");
CREATE INDEX "idx_fk_film_id" ON "film_actor" ("film_id");
CREATE INDEX "idx_fk_city_id" ON "address" ("city_id");
CREATE INDEX "idx_fk_country_id" ON "city" ("country_id");
CREATE INDEX "idx_fk_address_id" ON "customer" ("address_id");
CREATE INDEX "idx_fk_store_id" ON "customer" ("store_id");
CREATE INDEX "idx_last_name" ON "customer" ("last_name");
CREATE INDEX "idx_store_id_film_id" ON "inventory" ("store_id", "film_id");
CREATE INDEX "idx_fk_customer_id" ON "payment" ("customer_id");
CREATE INDEX "idx_fk_staff_id" ON "payment" ("staff_id");
CREATE INDEX "idx_fk_inventory_id" ON "rental" ("inventory_id");
CREATE UNIQUE INDEX "idx_unq_rental_rental_date_inventory_id_customer_id" ON "rental" ("rental_date", "inventory_id", "customer_id");
CREATE UNIQUE INDEX "idx_unq_manager_staff_id" ON "store" ("manager_staff_id");
