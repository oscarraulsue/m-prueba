-- Example schema for PostgresRepository (postgres.go).
-- Items and replies stay as JSONB to mirror the []OrderItem / []Reply
-- slice shape domain.Order / domain.Question already use — no join
-- tables needed for this example's scope.

CREATE TABLE IF NOT EXISTS orders (
    id          TEXT PRIMARY KEY,
    seller_id   TEXT NOT NULL,
    buyer_id    TEXT NOT NULL,
    buyer_name  TEXT NOT NULL,
    buyer_email TEXT NOT NULL,
    status      TEXT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL,
    items       JSONB NOT NULL
);

-- Supports ListBySeller's seller_id filter and status filter together.
CREATE INDEX IF NOT EXISTS idx_orders_seller_status ON orders (seller_id, status);
CREATE INDEX IF NOT EXISTS idx_orders_created_at ON orders (created_at);

CREATE TABLE IF NOT EXISTS questions (
    id          TEXT PRIMARY KEY,
    order_id    TEXT NOT NULL REFERENCES orders (id),
    seller_id   TEXT NOT NULL,
    product_id  TEXT,
    body        TEXT NOT NULL,
    status      TEXT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL,
    resolved_at TIMESTAMPTZ,
    replies     JSONB NOT NULL DEFAULT '[]'
);

CREATE INDEX IF NOT EXISTS idx_questions_order_id ON questions (order_id);
-- Supports ListUnresolved (WHERE status = 'open').
CREATE INDEX IF NOT EXISTS idx_questions_status ON questions (status);
