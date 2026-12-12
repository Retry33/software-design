CREATE TABLE IF NOT EXISTS reports(
 submission_id uuid PRIMARY KEY,
 assignment_id text NOT NULL,
 report jsonb NOT NULL
);
CREATE INDEX IF NOT EXISTS by_assignment ON reports(assignment_id);
