CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- ============================================================
-- USERS
-- ============================================================
CREATE TABLE users (
    id         UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    email      VARCHAR(255) NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    name       VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE INDEX idx_users_email ON users (email);

-- ============================================================
-- AGENTS
-- ============================================================
CREATE TABLE agents (
    id            UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id       UUID         NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name          VARCHAR(255) NOT NULL,
    llm_address   TEXT         NOT NULL,
    system_prompt TEXT         NOT NULL DEFAULT '',
    config        JSONB        NOT NULL DEFAULT '{}',
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE INDEX idx_agents_user_id ON agents (user_id);

-- ============================================================
-- AGENT CHAINS
-- ============================================================
CREATE TABLE agent_chains (
    id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id     UUID         NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name        VARCHAR(255) NOT NULL,
    agent_order JSONB        NOT NULL DEFAULT '[]',
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE INDEX idx_agent_chains_user_id ON agent_chains (user_id);

-- ============================================================
-- AGENT CHAIN MEMBERS (join table for ordering)
-- ============================================================
CREATE TABLE agent_chain_members (
    id         UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    chain_id   UUID NOT NULL REFERENCES agent_chains(id) ON DELETE CASCADE,
    agent_id   UUID NOT NULL REFERENCES agents(id) ON DELETE CASCADE,
    position   INT  NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_chain_members_chain_id ON agent_chain_members (chain_id);
CREATE UNIQUE INDEX idx_chain_members_unique_pos ON agent_chain_members (chain_id, position);

-- ============================================================
-- EVALUATIONS
-- ============================================================
CREATE TYPE evaluation_type   AS ENUM ('single_agent', 'chain_end_only', 'chain_full');
CREATE TYPE evaluation_status AS ENUM ('pending', 'running', 'completed', 'failed');

CREATE TABLE evaluations (
    id               UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id          UUID              NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    agent_id         UUID              REFERENCES agents(id) ON DELETE SET NULL,
    chain_id         UUID              REFERENCES agent_chains(id) ON DELETE SET NULL,
    type             evaluation_type   NOT NULL,
    status           evaluation_status NOT NULL DEFAULT 'pending',
    test_whole_chain BOOLEAN           NOT NULL DEFAULT false,
    created_at       TIMESTAMPTZ       NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ       NOT NULL DEFAULT now(),
    completed_at     TIMESTAMPTZ
);

CREATE INDEX idx_evaluations_user_id ON evaluations (user_id);
CREATE INDEX idx_evaluations_status  ON evaluations (status);

-- ============================================================
-- TEST CASES
-- ============================================================
CREATE TABLE test_cases (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    evaluation_id   UUID NOT NULL REFERENCES evaluations(id) ON DELETE CASCADE,
    input_prompt    TEXT NOT NULL,
    sequence_order  INT  NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_test_cases_evaluation_id ON test_cases (evaluation_id);

-- ============================================================
-- EXPECTED INFO
-- ============================================================
CREATE TABLE expected_info (
    id               UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    test_case_id     UUID NOT NULL REFERENCES test_cases(id) ON DELETE CASCADE,
    agent_id         UUID REFERENCES agents(id) ON DELETE SET NULL,
    info_description TEXT NOT NULL,
    max_score        INT  NOT NULL DEFAULT 0,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_expected_info_test_case_id ON expected_info (test_case_id);

-- ============================================================
-- EVALUATION RESULTS
-- ============================================================
CREATE TABLE evaluation_results (
    id                 UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    evaluation_id      UUID NOT NULL REFERENCES evaluations(id) ON DELETE CASCADE,
    agent_id           UUID REFERENCES agents(id) ON DELETE SET NULL,
    total_score        INT  NOT NULL DEFAULT 0,
    max_possible_score INT  NOT NULL DEFAULT 0,
    summary            JSONB NOT NULL DEFAULT '{}',
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_eval_results_evaluation_id ON evaluation_results (evaluation_id);

-- ============================================================
-- SCORE DETAILS
-- ============================================================
CREATE TABLE score_details (
    id               UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    result_id        UUID    NOT NULL REFERENCES evaluation_results(id) ON DELETE CASCADE,
    expected_info_id UUID    NOT NULL REFERENCES expected_info(id) ON DELETE CASCADE,
    passed           BOOLEAN NOT NULL DEFAULT false,
    score_awarded    INT     NOT NULL DEFAULT 0,
    judge_reasoning  TEXT    NOT NULL DEFAULT '',
    vote_breakdown   JSONB   NOT NULL DEFAULT '[]',
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_score_details_result_id ON score_details (result_id);

-- ============================================================
-- HELPER: updated_at trigger
-- ============================================================
CREATE OR REPLACE FUNCTION update_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_users_updated_at       BEFORE UPDATE ON users             FOR EACH ROW EXECUTE FUNCTION update_updated_at();
CREATE TRIGGER trg_agents_updated_at      BEFORE UPDATE ON agents            FOR EACH ROW EXECUTE FUNCTION update_updated_at();
CREATE TRIGGER trg_agent_chains_updated_at BEFORE UPDATE ON agent_chains     FOR EACH ROW EXECUTE FUNCTION update_updated_at();
CREATE TRIGGER trg_evaluations_updated_at  BEFORE UPDATE ON evaluations      FOR EACH ROW EXECUTE FUNCTION update_updated_at();
