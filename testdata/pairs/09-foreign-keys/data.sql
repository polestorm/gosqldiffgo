INSERT INTO author (id, name) VALUES (1, 'Ada'), (2, 'Bob');
INSERT INTO publisher (id, name) VALUES (1, 'Press');
INSERT INTO book (id, author_id, publisher_id, editor_id, title) VALUES (1, 1, 1, 2, 'One'), (2, 2, NULL, NULL, 'Two');
