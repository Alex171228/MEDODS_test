CREATE TABLE IF NOT EXISTS task_templates (
	id BIGSERIAL PRIMARY KEY,
	title TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	initial_status TEXT NOT NULL,
	start_date DATE NOT NULL,
	end_date DATE NULL,
	max_occurrences INTEGER NULL,
	is_paused BOOLEAN NOT NULL DEFAULT FALSE,
	paused_until DATE NULL,
	recurrence_type TEXT NOT NULL,
	every_n_days INTEGER NULL,
	day_of_month INTEGER NULL,
	day_parity TEXT NULL,
	specific_dates JSONB NOT NULL DEFAULT '[]'::jsonb,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	deleted_at TIMESTAMPTZ NULL,
	CONSTRAINT chk_task_templates_recurrence_type
		CHECK (recurrence_type IN ('daily', 'monthly_day', 'specific_dates', 'monthly_parity')),
	CONSTRAINT chk_task_templates_day_parity
		CHECK (day_parity IS NULL OR day_parity IN ('even', 'odd')),
	CONSTRAINT chk_task_templates_monthly_day_range
		CHECK (day_of_month IS NULL OR (day_of_month BETWEEN 1 AND 30)),
	CONSTRAINT chk_task_templates_end_date
		CHECK (end_date IS NULL OR end_date >= start_date),
	CONSTRAINT chk_task_templates_max_occurrences
		CHECK (max_occurrences IS NULL OR max_occurrences > 0),
	CONSTRAINT chk_task_templates_recurrence_payload
		CHECK (
			(recurrence_type = 'daily' AND every_n_days IS NOT NULL AND every_n_days > 0 AND day_of_month IS NULL AND day_parity IS NULL)
			OR (recurrence_type = 'monthly_day' AND day_of_month IS NOT NULL AND every_n_days IS NULL AND day_parity IS NULL)
			OR (recurrence_type = 'specific_dates' AND jsonb_typeof(specific_dates) = 'array' AND jsonb_array_length(specific_dates) > 0 AND every_n_days IS NULL AND day_of_month IS NULL AND day_parity IS NULL)
			OR (recurrence_type = 'monthly_parity' AND day_parity IS NOT NULL AND every_n_days IS NULL AND day_of_month IS NULL)
		)
);

ALTER TABLE tasks
	ADD COLUMN IF NOT EXISTS scheduled_for DATE NOT NULL DEFAULT CURRENT_DATE,
	ADD COLUMN IF NOT EXISTS source_template_id BIGINT NULL REFERENCES task_templates(id);

CREATE INDEX IF NOT EXISTS idx_tasks_scheduled_for ON tasks (scheduled_for);
CREATE UNIQUE INDEX IF NOT EXISTS idx_tasks_template_schedule_unique
	ON tasks (source_template_id, scheduled_for)
	WHERE source_template_id IS NOT NULL;
