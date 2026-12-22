ALTER TABLE projects
ADD COLUMN IF NOT EXISTS archived_at TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS idx_projects_status_archived_at
ON projects (status, archived_at)
WHERE status = 'archived';
