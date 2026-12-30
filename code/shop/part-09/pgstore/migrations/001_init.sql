-- Products, orders and order lines. Money is whole paise (bigint), never
-- a float. CHECK constraints are a last line of defence: even a bug in
-- the Go code can't make stock negative.
CREATE TABLE products (
    sku         text PRIMARY KEY,
    name        text NOT NULL,
    category    text NOT NULL DEFAULT '',
    price_paise bigint NOT NULL CHECK (price_paise >= 0),
    stock       integer NOT NULL CHECK (stock >= 0)
);

CREATE TABLE orders (
    id          text PRIMARY KEY,
    customer_id text NOT NULL,
    total_paise bigint NOT NULL,
    status      text NOT NULL CHECK (status IN ('pending', 'paid', 'cancelled')),
    created_at  timestamptz NOT NULL,
    updated_at  timestamptz NOT NULL
);

-- "My orders, newest first" is the common query.
CREATE INDEX orders_by_customer ON orders (customer_id, created_at DESC);

CREATE TABLE order_lines (
    order_id    text NOT NULL REFERENCES orders (id) ON DELETE CASCADE,
    line_no     integer NOT NULL,
    sku         text NOT NULL REFERENCES products (sku),
    qty         integer NOT NULL CHECK (qty > 0),
    price_paise bigint NOT NULL,
    PRIMARY KEY (order_id, line_no)
);
