BEGIN;
-- safe change.column-add product.description: text [text]
ALTER TABLE "product" ADD COLUMN "description" TEXT;
-- safe change.column-add product.price: decimal(10,2) [numeric(10,2)] not null default 0
ALTER TABLE "product" ADD COLUMN "price" NUMERIC(10,2) NOT NULL DEFAULT 0;
-- safe change.column-add product.active: boolean [boolean] not null default true
ALTER TABLE "product" ADD COLUMN "active" BOOLEAN NOT NULL DEFAULT TRUE;
-- data change.column-add product.code: text(12) [character varying(12)] not null
ALTER TABLE "product" ADD COLUMN "code" CHARACTER VARYING(12) NOT NULL;
-- safe change.column-add product.added: datetime [timestamp without time zone] default current_timestamp
ALTER TABLE "product" ADD COLUMN "added" TIMESTAMP WITHOUT TIME ZONE DEFAULT CURRENT_TIMESTAMP;
COMMIT;
