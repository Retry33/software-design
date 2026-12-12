CREATE TABLE IF NOT EXISTS artifacts(
 id text PRIMARY KEY,
 size bigint NOT NULL CHECK(size >= 0),
 created_at timestamptz NOT NULL DEFAULT now()
);
