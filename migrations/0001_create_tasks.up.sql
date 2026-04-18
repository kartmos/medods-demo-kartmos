CREATE TYPE repeatable_enum AS ENUM ('none', 'daily', 'weekly', 'monthly');

CREATE TABLE IF NOT EXISTS tasks (
	id BIGSERIAL PRIMARY KEY,
	parent_id BIGINT NULL REFERENCES tasks(id) ON DELETE CASCADE,
	title TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL,
	schedule_wday INT NULL,
	schedule_mday INT NULL,
	deadline TIMESTAMPTZ NULL,
	occurrence_date DATE NULL,
	repeatable repeatable_enum NOT NULL DEFAULT 'none',
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks (status);
CREATE INDEX IF NOT EXISTS idx_tasks_deadline ON tasks (deadline);
CREATE INDEX IF NOT EXISTS idx_tasks_parent_id ON tasks (parent_id);
CREATE INDEX IF NOT EXISTS idx_tasks_repeatable ON tasks (repeatable);

-- occurrence_date is explicitly set by the application (not a generated column) to ensure
-- a stable, immutable unique constraint: one materialized occurrence per parent per UTC day.
CREATE UNIQUE INDEX IF NOT EXISTS uniq_task_occurrence_override
ON tasks (parent_id, occurrence_date)
WHERE parent_id IS NOT NULL;
