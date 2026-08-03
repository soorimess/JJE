package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/soorimess/JJE/services/agent-service/internal/model"
)

type LLMProviderRepository struct {
	db *pgxpool.Pool
}

func NewLLMProviderRepository(db *pgxpool.Pool) *LLMProviderRepository {
	return &LLMProviderRepository{db: db}
}

const providerCols = `id, user_id, name, base_url, api_token, openai_compatible, timeout_seconds,
	default_temperature, default_top_p, default_max_tokens, default_frequency_penalty,
	COALESCE(default_top_k,0), COALESCE(default_repetition_penalty,0), COALESCE(default_presence_penalty,0),
	created_at, updated_at`

func scanProvider(s interface{ Scan(dest ...any) error }) (*model.LLMProvider, error) {
	p := &model.LLMProvider{}
	err := s.Scan(&p.ID, &p.UserID, &p.Name, &p.BaseURL, &p.APIToken, &p.OpenAICompatible,
		&p.TimeoutSeconds, &p.DefaultTemperature, &p.DefaultTopP, &p.DefaultMaxTokens,
		&p.DefaultFrequencyPenalty, &p.DefaultTopK, &p.DefaultRepetitionPenalty, &p.DefaultPresencePenalty,
		&p.CreatedAt, &p.UpdatedAt)
	return p, err
}

func (r *LLMProviderRepository) Create(ctx context.Context, p *model.LLMProvider) (*model.LLMProvider, error) {
	if p.TimeoutSeconds <= 0 {
		p.TimeoutSeconds = 120
	}
	err := r.db.QueryRow(ctx,
		`INSERT INTO llm_providers (user_id, name, base_url, api_token, openai_compatible, timeout_seconds,
			default_temperature, default_top_p, default_max_tokens, default_frequency_penalty,
			default_top_k, default_repetition_penalty, default_presence_penalty)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
		 RETURNING id, created_at, updated_at`,
		p.UserID, p.Name, p.BaseURL, p.APIToken, p.OpenAICompatible, p.TimeoutSeconds,
		p.DefaultTemperature, p.DefaultTopP, p.DefaultMaxTokens, p.DefaultFrequencyPenalty,
		nilIfZeroI(p.DefaultTopK), nilIfZeroF(p.DefaultRepetitionPenalty), nilIfZeroF(p.DefaultPresencePenalty),
	).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert llm_provider: %w", err)
	}
	return p, nil
}

func (r *LLMProviderRepository) GetByID(ctx context.Context, id, userID string) (*model.LLMProvider, error) {
	p, err := scanProvider(r.db.QueryRow(ctx,
		`SELECT `+providerCols+` FROM llm_providers WHERE id=$1 AND user_id=$2`, id, userID))
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get llm_provider: %w", err)
	}
	return p, nil
}

func (r *LLMProviderRepository) List(ctx context.Context, userID string, page, limit int) ([]*model.LLMProvider, int, error) {
	if limit <= 0 {
		limit = 50
	}
	offset := (page - 1) * limit
	if offset < 0 {
		offset = 0
	}

	var total int
	if err := r.db.QueryRow(ctx, `SELECT count(*) FROM llm_providers WHERE user_id=$1`, userID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count llm_providers: %w", err)
	}

	rows, err := r.db.Query(ctx,
		`SELECT `+providerCols+` FROM llm_providers WHERE user_id=$1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		userID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list llm_providers: %w", err)
	}
	defer rows.Close()

	var providers []*model.LLMProvider
	for rows.Next() {
		p, err := scanProvider(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan llm_provider: %w", err)
		}
		providers = append(providers, p)
	}
	return providers, total, nil
}

func (r *LLMProviderRepository) Update(ctx context.Context, p *model.LLMProvider) (*model.LLMProvider, error) {
	if p.TimeoutSeconds <= 0 {
		p.TimeoutSeconds = 120
	}
	err := r.db.QueryRow(ctx,
		`UPDATE llm_providers SET name=$1, base_url=$2, api_token=$3, openai_compatible=$4, timeout_seconds=$5,
			default_temperature=$6, default_top_p=$7, default_max_tokens=$8, default_frequency_penalty=$9,
			default_top_k=$10, default_repetition_penalty=$11, default_presence_penalty=$12
		 WHERE id=$13 AND user_id=$14
		 RETURNING `+providerCols,
		p.Name, p.BaseURL, p.APIToken, p.OpenAICompatible, p.TimeoutSeconds,
		p.DefaultTemperature, p.DefaultTopP, p.DefaultMaxTokens, p.DefaultFrequencyPenalty,
		nilIfZeroI(p.DefaultTopK), nilIfZeroF(p.DefaultRepetitionPenalty), nilIfZeroF(p.DefaultPresencePenalty),
		p.ID, p.UserID,
	).Scan(&p.ID, &p.UserID, &p.Name, &p.BaseURL, &p.APIToken, &p.OpenAICompatible,
		&p.TimeoutSeconds, &p.DefaultTemperature, &p.DefaultTopP, &p.DefaultMaxTokens,
		&p.DefaultFrequencyPenalty, &p.DefaultTopK, &p.DefaultRepetitionPenalty, &p.DefaultPresencePenalty,
		&p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("update llm_provider: %w", err)
	}
	return p, nil
}

func (r *LLMProviderRepository) Delete(ctx context.Context, id, userID string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM llm_providers WHERE id=$1 AND user_id=$2`, id, userID)
	if err != nil {
		return fmt.Errorf("delete llm_provider: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("llm_provider not found")
	}
	return nil
}
