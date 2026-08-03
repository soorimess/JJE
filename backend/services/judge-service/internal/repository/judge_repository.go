package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Judge struct {
	ID                string
	UserID            string
	Name              string
	Role              string
	LLMEndpoint       string
	LLMModel          string
	LLMToken          string
	SystemPrompt      string
	Temperature       float64
	OpenAICompatible  bool
	TimeoutSeconds    int
	LLMProviderID     string
	TopP              float64
	MaxTokens         int
	FrequencyPenalty  float64
	TopK              int
	RepetitionPenalty float64
	PresencePenalty   float64
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type JudgeRepository struct {
	pool *pgxpool.Pool
}

func NewJudgeRepository(pool *pgxpool.Pool) *JudgeRepository {
	return &JudgeRepository{pool: pool}
}

const judgeCols = `id, user_id, name, role, llm_endpoint, llm_model, llm_token, system_prompt,
	temperature, openai_compatible, timeout_seconds,
	COALESCE(llm_provider_id::text,''), COALESCE(top_p,0), COALESCE(max_tokens,0), COALESCE(frequency_penalty,0),
	COALESCE(top_k,0), COALESCE(repetition_penalty,0), COALESCE(presence_penalty,0),
	created_at, updated_at`

const judgeColsAliased = `j.id, j.user_id, j.name, j.role, j.llm_endpoint, j.llm_model, j.llm_token, j.system_prompt,
	j.temperature, j.openai_compatible, j.timeout_seconds,
	COALESCE(j.llm_provider_id::text,''), COALESCE(j.top_p,0), COALESCE(j.max_tokens,0), COALESCE(j.frequency_penalty,0),
	COALESCE(j.top_k,0), COALESCE(j.repetition_penalty,0), COALESCE(j.presence_penalty,0),
	j.created_at, j.updated_at`

func scanJudge(s interface{ Scan(dest ...any) error }) (*Judge, error) {
	j := &Judge{}
	err := s.Scan(&j.ID, &j.UserID, &j.Name, &j.Role, &j.LLMEndpoint, &j.LLMModel, &j.LLMToken,
		&j.SystemPrompt, &j.Temperature, &j.OpenAICompatible, &j.TimeoutSeconds,
		&j.LLMProviderID, &j.TopP, &j.MaxTokens, &j.FrequencyPenalty,
		&j.TopK, &j.RepetitionPenalty, &j.PresencePenalty,
		&j.CreatedAt, &j.UpdatedAt)
	return j, err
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

func (r *JudgeRepository) Create(ctx context.Context, j *Judge) (*Judge, error) {
	if j.TimeoutSeconds <= 0 {
		j.TimeoutSeconds = 120
	}
	row := r.pool.QueryRow(ctx,
		`INSERT INTO judges (user_id, name, role, llm_endpoint, llm_model, llm_token, system_prompt,
		                     temperature, openai_compatible, timeout_seconds,
		                     llm_provider_id, top_p, max_tokens, frequency_penalty,
		                     top_k, repetition_penalty, presence_penalty)
		 VALUES ($1, $2, $3::judge_role, $4, $5, $6, $7, $8, $9, $10,
		         NULLIF($11,'')::uuid, $12, $13, $14, $15, $16, $17)
		 RETURNING id, created_at, updated_at`,
		j.UserID, j.Name, j.Role, j.LLMEndpoint, j.LLMModel, j.LLMToken, j.SystemPrompt,
		j.Temperature, j.OpenAICompatible, j.TimeoutSeconds,
		j.LLMProviderID, nilIfZeroF(j.TopP), nilIfZeroI(j.MaxTokens), nilIfZeroF(j.FrequencyPenalty),
		nilIfZeroI(j.TopK), nilIfZeroF(j.RepetitionPenalty), nilIfZeroF(j.PresencePenalty),
	)
	if err := row.Scan(&j.ID, &j.CreatedAt, &j.UpdatedAt); err != nil {
		return nil, err
	}
	return j, nil
}

func (r *JudgeRepository) GetByID(ctx context.Context, id, userID string) (*Judge, error) {
	return scanJudge(r.pool.QueryRow(ctx,
		`SELECT `+judgeCols+` FROM judges WHERE id = $1 AND user_id = $2`, id, userID,
	))
}

func (r *JudgeRepository) ListByUser(ctx context.Context, userID string, limit, offset int) ([]*Judge, int, error) {
	var total int
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM judges WHERE user_id = $1`, userID).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := r.pool.Query(ctx,
		`SELECT `+judgeCols+` FROM judges WHERE user_id = $1 ORDER BY role, created_at DESC LIMIT $2 OFFSET $3`,
		userID, limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var judges []*Judge
	for rows.Next() {
		j, err := scanJudge(rows)
		if err != nil {
			return nil, 0, err
		}
		judges = append(judges, j)
	}
	return judges, total, nil
}

func (r *JudgeRepository) ListByUserAndRole(ctx context.Context, userID, role string) ([]*Judge, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+judgeCols+` FROM judges WHERE user_id = $1 AND role = $2::judge_role ORDER BY created_at`,
		userID, role,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var judges []*Judge
	for rows.Next() {
		j, err := scanJudge(rows)
		if err != nil {
			return nil, err
		}
		judges = append(judges, j)
	}
	return judges, nil
}

func (r *JudgeRepository) GetByIDs(ctx context.Context, ids []string) ([]*Judge, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := r.pool.Query(ctx,
		`SELECT `+judgeCols+` FROM judges WHERE id = ANY($1)`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var judges []*Judge
	for rows.Next() {
		j, err := scanJudge(rows)
		if err != nil {
			return nil, err
		}
		judges = append(judges, j)
	}
	return judges, nil
}

func (r *JudgeRepository) Update(ctx context.Context, j *Judge) (*Judge, error) {
	if j.TimeoutSeconds <= 0 {
		j.TimeoutSeconds = 120
	}
	err := r.pool.QueryRow(ctx,
		`UPDATE judges SET name=$1, role=$2::judge_role, llm_endpoint=$3, llm_model=$4, llm_token=$5,
		        system_prompt=$6, temperature=$7, openai_compatible=$8, timeout_seconds=$9,
		        llm_provider_id=NULLIF($10,'')::uuid, top_p=$11, max_tokens=$12, frequency_penalty=$13,
		        top_k=$14, repetition_penalty=$15, presence_penalty=$16
		 WHERE id=$17 AND user_id=$18
		 RETURNING updated_at`,
		j.Name, j.Role, j.LLMEndpoint, j.LLMModel, j.LLMToken,
		j.SystemPrompt, j.Temperature, j.OpenAICompatible, j.TimeoutSeconds,
		j.LLMProviderID, nilIfZeroF(j.TopP), nilIfZeroI(j.MaxTokens), nilIfZeroF(j.FrequencyPenalty),
		nilIfZeroI(j.TopK), nilIfZeroF(j.RepetitionPenalty), nilIfZeroF(j.PresencePenalty),
		j.ID, j.UserID,
	).Scan(&j.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return j, nil
}

func (r *JudgeRepository) Delete(ctx context.Context, id, userID string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM judges WHERE id = $1 AND user_id = $2`, id, userID)
	return err
}
