-- note: MySQL ends the transaction at every statement that changes the schema: when a statement fails, the ones before it stay applied
-- note: the old schema does not name a foreign key of book; the script assumes the name book_ibfk_1, which the engine gives by default: check it
-- note: the old schema does not name a foreign key of book; the script assumes the name book_ibfk_2, which the engine gives by default: check it

-- data change.foreign-key-change book.(author_id) -> author: (author_id) references author (id) -> (author_id) references author (id) on delete cascade
ALTER TABLE `book` DROP FOREIGN KEY `book_ibfk_1`;
-- safe change.foreign-key-drop book.(editor_id) -> author: (editor_id) references author (id) on delete set null
ALTER TABLE `book` DROP FOREIGN KEY `book_ibfk_2`;
-- safe change.table-add chicken: 2 columns
CREATE TABLE `chicken` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `egg_id` BIGINT,
  PRIMARY KEY (`id`)
);
-- safe change.table-add egg: 2 columns
CREATE TABLE `egg` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `chicken_id` BIGINT,
  PRIMARY KEY (`id`)
);
ALTER TABLE `book` ADD FOREIGN KEY (`author_id`) REFERENCES `author` (`id`) ON DELETE CASCADE;
-- data change.foreign-key-add book.(publisher_id) -> publisher: (publisher_id) references publisher (id)
ALTER TABLE `book` ADD FOREIGN KEY (`publisher_id`) REFERENCES `publisher` (`id`);
ALTER TABLE `chicken` ADD FOREIGN KEY (`egg_id`) REFERENCES `egg` (`id`);
ALTER TABLE `egg` ADD FOREIGN KEY (`chicken_id`) REFERENCES `chicken` (`id`);
