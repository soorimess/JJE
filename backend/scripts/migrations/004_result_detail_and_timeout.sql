-- Add context fields to score_details so we can display full I/O per test case
ALTER TABLE score_details
  ADD COLUMN IF NOT EXISTS input_prompt    TEXT NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS agent_response  TEXT NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS error_log       TEXT NOT NULL DEFAULT '';

-- Add timeout_seconds to agents (stored in config JSONB, but we add a column for direct access)
ALTER TABLE agents
  ADD COLUMN IF NOT EXISTS timeout_seconds INT NOT NULL DEFAULT 120;

-- Add timeout_seconds to judges
ALTER TABLE judges
  ADD COLUMN IF NOT EXISTS timeout_seconds INT NOT NULL DEFAULT 120;
