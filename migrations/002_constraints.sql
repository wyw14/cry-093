CREATE UNIQUE INDEX IF NOT EXISTS one_active_invitation_per_task_provider ON invitations(task_id, provider_id) WHERE status IN ('pending','accepted');
CREATE INDEX IF NOT EXISTS help_tasks_skill_status_start ON help_tasks(skill,status,starts_at);
CREATE INDEX IF NOT EXISTS ledger_entries_account_created ON ledger_entries(account_id,created_at);
