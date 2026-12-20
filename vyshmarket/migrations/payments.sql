CREATE TABLE accounts (
    user_id text PRIMARY KEY CHECK (char_length(user_id) BETWEEN 1 AND 128),
    balance bigint NOT NULL CHECK (balance >= 0)
);

CREATE TABLE inbox (
    order_id uuid PRIMARY KEY,
    user_id text NOT NULL CHECK (char_length(user_id) BETWEEN 1 AND 128),
    amount bigint NOT NULL CHECK (amount > 0),
    received_at timestamptz NOT NULL DEFAULT now(),
    processed_at timestamptz,
    result text CHECK (result IN ('paid', 'account_not_found', 'insufficient_funds')),
    CHECK ((processed_at IS NULL) = (result IS NULL))
);

CREATE INDEX inbox_pending ON inbox (received_at, order_id) WHERE processed_at IS NULL;
