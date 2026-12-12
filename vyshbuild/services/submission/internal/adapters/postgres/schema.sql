CREATE TABLE IF NOT EXISTS submissions(
 id uuid PRIMARY KEY,
 student_id text NOT NULL,
 assignment_id text NOT NULL,
 artifact_id text NOT NULL,
 filename text NOT NULL,
 submitted_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS by_assignment ON submissions(assignment_id,submitted_at DESC);
