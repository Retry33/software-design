CREATE TABLE orders (
    id uuid PRIMARY KEY,
    user_id text NOT NULL CHECK (char_length(user_id) BETWEEN 1 AND 128),
    amount bigint NOT NULL CHECK (amount > 0),
    description text NOT NULL CHECK (char_length(description) BETWEEN 1 AND 500),
    status text NOT NULL CHECK (status IN ('NEW', 'FINISHED', 'CANCELLED')),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX orders_by_user ON orders (user_id, created_at DESC, id DESC);
