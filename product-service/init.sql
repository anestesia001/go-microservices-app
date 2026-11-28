CREATE TABLE products (id BIGSERIAL PRIMARY KEY, name TEXT NOT NULL, price BIGINT NOT NULL CHECK(price > 0));
INSERT INTO products(name,price) VALUES ('Keyboard',450000),('Mouse',250000);
