package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/soorimess/JJE/services/agent-service/internal/model"
)

type AgentRepository struct {
	db *pgxpool.Pool
}

func NewAgentRepository(db *pgxpool.Pool) *AgentRepository {
	return &AgentRepository{db: db}
}

const agentSelectCols = `id, user_id, name, llm_address, system_prompt, config::text,
	COALESCE(llm_provider_id::text,''), COALESCE(temperature,0), COALESCE(top_p,0),
	COALESCE(max_tokens,0), COALESCE(frequency_penalty,0),
	COALESCE(top_k,0), COALESCE(repetition_penalty,0), COALESCE(presence_penalty,0),
	created_at, updated_at`

func scanAgent(s interface{ Scan(dest ...any) error }) (*model.Agent, error) {
	a := &model.Agent{}
	err := s.Scan(&a.ID, &a.UserID, &a.Name, &a.LLMAddress, &a.SystemPrompt, &a.ConfigJSON,
		&a.LLMProviderID, &a.Temperature, &a.TopP, &a.MaxTokens, &a.FrequencyPenalty,
		&a.TopK, &a.RepetitionPenalty, &a.PresencePenalty,
		&a.CreatedAt, &a.UpdatedAt)
	return a, err
}

func nilIfZeroF(v float64) *float64 {
	if v == 0 {
		return nil
	}
	return &v
}

func nilIfZeroI(v int) *int {
	if v == 0 {
		return nil
	}
	return &v
}

func (r *AgentRepository) Create(ctx context.Context, a *model.Agent) (*model.Agent, error) {
	err := r.db.QueryRow(ctx,
		`INSERT INTO agents (user_id, name, llm_address, system_prompt, config,
		                     llm_provider_id, temperature, top_p, max_tokens, frequency_penalty,
		                     top_k, repetition_penalty, presence_penalty)
		 VALUES ($1, $2, $3, $4, $5, NULLIF($6,'')::uuid, $7, $8, $9, $10, $11, $12, $13)
		 RETURNING `+agentSelectCols,
		a.UserID, a.Name, a.LLMAddress, a.SystemPrompt, a.ConfigJSON,
		a.LLMProviderID, nilIfZeroF(a.Temperature), nilIfZeroF(a.TopP),
		nilIfZeroI(a.MaxTokens), nilIfZeroF(a.FrequencyPenalty),
		nilIfZeroI(a.TopK), nilIfZeroF(a.RepetitionPenalty), nilIfZeroF(a.PresencePenalty),
	).Scan(&a.ID, &a.UserID, &a.Name, &a.LLMAddress, &a.SystemPrompt, &a.ConfigJSON,
		&a.LLMProviderID, &a.Temperature, &a.TopP, &a.MaxTokens, &a.FrequencyPenalty,
		&a.TopK, &a.RepetitionPenalty, &a.PresencePenalty,
		&a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert agent: %w", err)
	}
	return a, nil
}

func (r *AgentRepository) GetByID(ctx context.Context, id, userID string) (*model.Agent, error) {
	a, err := scanAgent(r.db.QueryRow(ctx,
		`SELECT `+agentSelectCols+` FROM agents WHERE id = $1 AND user_id = $2`, id, userID))
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get agent: %w", err)
	}
	return a, nil
}

func (r *AgentRepository) List(ctx context.Context, userID string, page, limit int) ([]*model.Agent, int, error) {
	if limit <= 0 {
		limit = 20
	}
	offset := (page - 1) * limit
	if offset < 0 {
		offset = 0
	}

	var total int
	if err := r.db.QueryRow(ctx, `SELECT count(*) FROM agents WHERE user_id = $1`, userID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count agents: %w", err)
	}

	rows, err := r.db.Query(ctx,
		`SELECT `+agentSelectCols+` FROM agents WHERE user_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		userID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list agents: %w", err)
	}
	defer rows.Close()

	var agents []*model.Agent
	for rows.Next() {
		a, err := scanAgent(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan agent: %w", err)
		}
		agents = append(agents, a)
	}
	return agents, total, nil
}

func (r *AgentRepository) Update(ctx context.Context, a *model.Agent) (*model.Agent, error) {
	err := r.db.QueryRow(ctx,
		`UPDATE agents SET name=$1, llm_address=$2, system_prompt=$3, config=$4,
		        llm_provider_id=NULLIF($5,'')::uuid, temperature=$6, top_p=$7, max_tokens=$8, frequency_penalty=$9,
		        top_k=$10, repetition_penalty=$11, presence_penalty=$12
		 WHERE id=$13 AND user_id=$14
		 RETURNING `+agentSelectCols,
		a.Name, a.LLMAddress, a.SystemPrompt, a.ConfigJSON,
		a.LLMProviderID, nilIfZeroF(a.Temperature), nilIfZeroF(a.TopP),
		nilIfZeroI(a.MaxTokens), nilIfZeroF(a.FrequencyPenalty),
		nilIfZeroI(a.TopK), nilIfZeroF(a.RepetitionPenalty), nilIfZeroF(a.PresencePenalty),
		a.ID, a.UserID,
	).Scan(&a.ID, &a.UserID, &a.Name, &a.LLMAddress, &a.SystemPrompt, &a.ConfigJSON,
		&a.LLMProviderID, &a.Temperature, &a.TopP, &a.MaxTokens, &a.FrequencyPenalty,
		&a.TopK, &a.RepetitionPenalty, &a.PresencePenalty,
		&a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("update agent: %w", err)
	}
	return a, nil
}

func (r *AgentRepository) Delete(ctx context.Context, id, userID string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM agents WHERE id=$1 AND user_id=$2`, id, userID)
	if err != nil {
		return fmt.Errorf("delete agent: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("agent not found")
	}
	return nil
}
