-- One row per (customer, Idempotency-Key). order_id is NULL while the
-- order is being placed. The primary key is what makes two requests with
-- the same key at the same moment safe: only one INSERT can win.
-- order_id has no foreign key on purpose: a key is a short-lived record
-- of an outcome, and old keys (and old orders) get cleaned up separately.
CREATE TABLE idempotency_keys (
    customer_id  text NOT NULL,
    key          text NOT NULL,
    request_hash bytea NOT NULL,
    order_id     text,
    created_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (customer_id, key)
);
