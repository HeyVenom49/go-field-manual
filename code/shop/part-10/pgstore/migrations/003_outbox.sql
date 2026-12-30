-- Events written in the same transaction as the change they describe.
-- A worker reads unsent rows, does the work (sends the receipt), and
-- sets sent_at. attempts stops a message that always fails from being
-- retried forever.
CREATE TABLE outbox (
    id         bigserial PRIMARY KEY,
    topic      text NOT NULL,
    order_id   text NOT NULL REFERENCES orders (id),
    created_at timestamptz NOT NULL DEFAULT now(),
    sent_at    timestamptz,
    attempts   integer NOT NULL DEFAULT 0
);

-- Workers only ever look for unsent rows, oldest first.
CREATE INDEX outbox_unsent ON outbox (id) WHERE sent_at IS NULL;
