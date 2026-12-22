INSERT INTO customer (id, code, name, phone) VALUES (1, 'C1', 'Ada', '123'), (2, 'C2', 'Bob', NULL);
INSERT INTO orders (id, customer_code, made, total, note) VALUES (1, 'C1', '2026-01-02', 10.50, 'first'), (2, 'C2', '2026-01-03', 0, NULL);
INSERT INTO order_line (order_id, pos, product, qty) VALUES (1, 1, 'pen', 2), (1, 2, 'ink', 1), (2, 1, 'pad', 5);
