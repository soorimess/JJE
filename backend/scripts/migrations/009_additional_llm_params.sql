-- ============================================================
-- ADD top_k, repetition_penalty, presence_penalty TO LLM PROVIDERS
-- ============================================================
ALTER TABLE llm_providers ADD COLUMN IF NOT EXISTS default_top_k INT;
ALTER TABLE llm_providers ADD COLUMN IF NOT EXISTS default_repetition_penalty DOUBLE PRECISION;
ALTER TABLE llm_providers ADD COLUMN IF NOT EXISTS default_presence_penalty DOUBLE PRECISION;

-- ============================================================
-- ADD top_k, repetition_penalty, presence_penalty TO AGENTS
-- ============================================================
ALTER TABLE agents ADD COLUMN IF NOT EXISTS top_k INT;
ALTER TABLE agents ADD COLUMN IF NOT EXISTS repetition_penalty DOUBLE PRECISION;
ALTER TABLE agents ADD COLUMN IF NOT EXISTS presence_penalty DOUBLE PRECISION;

-- ============================================================
-- ADD top_k, repetition_penalty, presence_penalty TO JUDGES
-- ============================================================
ALTER TABLE judges ADD COLUMN IF NOT EXISTS top_k INT;
ALTER TABLE judges ADD COLUMN IF NOT EXISTS repetition_penalty DOUBLE PRECISION;
ALTER TABLE judges ADD COLUMN IF NOT EXISTS presence_penalty DOUBLE PRECISION;
