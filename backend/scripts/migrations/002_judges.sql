-- ============================================================
-- JUDGES (user-managed judge agents for evaluation voting)
-- ============================================================
CREATE TYPE judge_role AS ENUM ('jury', 'final');

CREATE TABLE judges (
    id            UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id       UUID              NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name          VARCHAR(255)      NOT NULL,
    role          judge_role        NOT NULL DEFAULT 'jury',
    llm_endpoint  TEXT              NOT NULL,
    llm_model     VARCHAR(255)      NOT NULL DEFAULT '',
    llm_token     TEXT              NOT NULL DEFAULT '',
    system_prompt TEXT              NOT NULL DEFAULT '',
    temperature   DOUBLE PRECISION  NOT NULL DEFAULT 0.0,
    created_at    TIMESTAMPTZ       NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ       NOT NULL DEFAULT now()
);

CREATE INDEX idx_judges_user_id ON judges (user_id);
CREATE INDEX idx_judges_user_role ON judges (user_id, role);

CREATE TRIGGER trg_judges_updated_at BEFORE UPDATE ON judges FOR EACH ROW EXECUTE FUNCTION update_updated_at();
