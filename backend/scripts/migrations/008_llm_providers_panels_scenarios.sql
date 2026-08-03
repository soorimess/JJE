-- ============================================================
-- LLM PROVIDERS
-- ============================================================
CREATE TABLE llm_providers (
    id                        UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id                   UUID              NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name                      VARCHAR(255)      NOT NULL,
    base_url                  TEXT              NOT NULL,
    api_token                 TEXT              NOT NULL DEFAULT '',
    openai_compatible         BOOLEAN           NOT NULL DEFAULT true,
    timeout_seconds           INT               NOT NULL DEFAULT 120,
    default_temperature       DOUBLE PRECISION  NOT NULL DEFAULT 0.0,
    default_top_p             DOUBLE PRECISION  NOT NULL DEFAULT 1.0,
    default_max_tokens        INT               NOT NULL DEFAULT 0,
    default_frequency_penalty DOUBLE PRECISION  NOT NULL DEFAULT 0.0,
    created_at                TIMESTAMPTZ       NOT NULL DEFAULT now(),
    updated_at                TIMESTAMPTZ       NOT NULL DEFAULT now()
);

CREATE INDEX idx_llm_providers_user_id ON llm_providers (user_id);
CREATE TRIGGER trg_llm_providers_updated_at BEFORE UPDATE ON llm_providers FOR EACH ROW EXECUTE FUNCTION update_updated_at();

-- ============================================================
-- ADD LLM PROVIDER + PARAMS TO AGENTS
-- ============================================================
ALTER TABLE agents ADD COLUMN IF NOT EXISTS llm_provider_id UUID REFERENCES llm_providers(id) ON DELETE SET NULL;
ALTER TABLE agents ADD COLUMN IF NOT EXISTS temperature DOUBLE PRECISION;
ALTER TABLE agents ADD COLUMN IF NOT EXISTS top_p DOUBLE PRECISION;
ALTER TABLE agents ADD COLUMN IF NOT EXISTS max_tokens INT;
ALTER TABLE agents ADD COLUMN IF NOT EXISTS frequency_penalty DOUBLE PRECISION;

-- ============================================================
-- ADD LLM PROVIDER + PARAMS TO JUDGES
-- ============================================================
ALTER TABLE judges ADD COLUMN IF NOT EXISTS llm_provider_id UUID REFERENCES llm_providers(id) ON DELETE SET NULL;
ALTER TABLE judges ADD COLUMN IF NOT EXISTS top_p DOUBLE PRECISION;
ALTER TABLE judges ADD COLUMN IF NOT EXISTS max_tokens INT;
ALTER TABLE judges ADD COLUMN IF NOT EXISTS frequency_penalty DOUBLE PRECISION;

-- ============================================================
-- SCENARIOS (metadata; file content stored in MinIO)
-- ============================================================
CREATE TABLE scenarios (
    id               UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id          UUID              NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name             VARCHAR(255)      NOT NULL,
    minio_object_key TEXT              NOT NULL,
    created_at       TIMESTAMPTZ       NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ       NOT NULL DEFAULT now()
);

CREATE INDEX idx_scenarios_user_id ON scenarios (user_id);
CREATE TRIGGER trg_scenarios_updated_at BEFORE UPDATE ON scenarios FOR EACH ROW EXECUTE FUNCTION update_updated_at();

-- ============================================================
-- JUDGE PANELS
-- ============================================================
CREATE TABLE judge_panels (
    id             UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id        UUID              NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name           VARCHAR(255)      NOT NULL,
    final_judge_id UUID              NOT NULL REFERENCES judges(id) ON DELETE CASCADE,
    created_at     TIMESTAMPTZ       NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ       NOT NULL DEFAULT now()
);

CREATE INDEX idx_judge_panels_user_id ON judge_panels (user_id);
CREATE TRIGGER trg_judge_panels_updated_at BEFORE UPDATE ON judge_panels FOR EACH ROW EXECUTE FUNCTION update_updated_at();

CREATE TABLE judge_panel_juries (
    id       UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    panel_id UUID NOT NULL REFERENCES judge_panels(id) ON DELETE CASCADE,
    judge_id UUID NOT NULL REFERENCES judges(id) ON DELETE CASCADE,
    UNIQUE(panel_id, judge_id)
);

CREATE INDEX idx_judge_panel_juries_panel_id ON judge_panel_juries (panel_id);

-- ============================================================
-- ADD PANEL + SCENARIO REFERENCES TO EVALUATIONS
-- ============================================================
ALTER TABLE evaluations ADD COLUMN IF NOT EXISTS judge_panel_id UUID REFERENCES judge_panels(id) ON DELETE SET NULL;
ALTER TABLE evaluations ADD COLUMN IF NOT EXISTS scenario_id UUID REFERENCES scenarios(id) ON DELETE SET NULL;
