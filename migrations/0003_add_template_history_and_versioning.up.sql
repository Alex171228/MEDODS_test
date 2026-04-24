ALTER TABLE task_templates
	ADD COLUMN IF NOT EXISTS is_inactive BOOLEAN NOT NULL DEFAULT FALSE,
	ADD COLUMN IF NOT EXISTS version BIGINT NOT NULL DEFAULT 1;

CREATE TABLE IF NOT EXISTS task_template_history (
	id BIGSERIAL PRIMARY KEY,
	template_id BIGINT NOT NULL REFERENCES task_templates(id),
	event_type TEXT NOT NULL,
	payload JSONB NOT NULL DEFAULT '{}'::jsonb,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_task_template_history_template_id
	ON task_template_history (template_id, created_at, id);
