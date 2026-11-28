CREATE TABLE orders (id BIGSERIAL PRIMARY KEY, product_id BIGINT NOT NULL, quantity BIGINT NOT NULL CHECK(quantity > 0), total BIGINT NOT NULL CHECK(total > 0));
