package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Panel struct {
	ID             string
	UserID         string
	Name           string
	FinalJudgeID   string
	FinalJudgeName string
	JuryMembers    []PanelJury
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type PanelJury struct {
	JudgeID   string
	JudgeName string
}

type PanelRepository struct {
	pool *pgxpool.Pool
}

func NewPanelRepository(pool *pgxpool.Pool) *PanelRepository {
	return &PanelRepository{pool: pool}
}

func (r *PanelRepository) Create(ctx context.Context, p *Panel) (*Panel, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	err = tx.QueryRow(ctx,
		`INSERT INTO judge_panels (user_id, name, final_judge_id)
		 VALUES ($1, $2, $3)
		 RETURNING id, created_at, updated_at`,
		p.UserID, p.Name, p.FinalJudgeID,
	).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert panel: %w", err)
	}

	for _, m := range p.JuryMembers {
		_, err := tx.Exec(ctx,
			`INSERT INTO judge_panel_juries (panel_id, judge_id) VALUES ($1, $2)`,
			p.ID, m.JudgeID)
		if err != nil {
			return nil, fmt.Errorf("insert panel jury: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit: %w", err)
	}

	return r.GetByID(ctx, p.ID, p.UserID)
}

func (r *PanelRepository) GetByID(ctx context.Context, id, userID string) (*Panel, error) {
	p := &Panel{}
	err := r.pool.QueryRow(ctx,
		`SELECT jp.id, jp.user_id, jp.name, jp.final_judge_id, j.name, jp.created_at, jp.updated_at
		 FROM judge_panels jp
		 JOIN judges j ON j.id = jp.final_judge_id
		 WHERE jp.id = $1 AND jp.user_id = $2`, id, userID,
	).Scan(&p.ID, &p.UserID, &p.Name, &p.FinalJudgeID, &p.FinalJudgeName, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get panel: %w", err)
	}

	rows, err := r.pool.Query(ctx,
		`SELECT jpj.judge_id, j.name
		 FROM judge_panel_juries jpj
		 JOIN judges j ON j.id = jpj.judge_id
		 WHERE jpj.panel_id = $1`, p.ID)
	if err != nil {
		return nil, fmt.Errorf("get panel juries: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var m PanelJury
		if err := rows.Scan(&m.JudgeID, &m.JudgeName); err != nil {
			return nil, fmt.Errorf("scan panel jury: %w", err)
		}
		p.JuryMembers = append(p.JuryMembers, m)
	}
	return p, nil
}

func (r *PanelRepository) List(ctx context.Context, userID string, limit, offset int) ([]*Panel, int, error) {
	var total int
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM judge_panels WHERE user_id=$1`, userID).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := r.pool.Query(ctx,
		`SELECT jp.id, jp.user_id, jp.name, jp.final_judge_id, j.name, jp.created_at, jp.updated_at
		 FROM judge_panels jp
		 JOIN judges j ON j.id = jp.final_judge_id
		 WHERE jp.user_id = $1
		 ORDER BY jp.created_at DESC LIMIT $2 OFFSET $3`, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var panels []*Panel
	for rows.Next() {
		p := &Panel{}
		if err := rows.Scan(&p.ID, &p.UserID, &p.Name, &p.FinalJudgeID, &p.FinalJudgeName, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, 0, err
		}
		panels = append(panels, p)
	}

	for _, p := range panels {
		juryRows, err := r.pool.Query(ctx,
			`SELECT jpj.judge_id, j.name FROM judge_panel_juries jpj
			 JOIN judges j ON j.id = jpj.judge_id WHERE jpj.panel_id = $1`, p.ID)
		if err != nil {
			return nil, 0, err
		}
		for juryRows.Next() {
			var m PanelJury
			if err := juryRows.Scan(&m.JudgeID, &m.JudgeName); err != nil {
				juryRows.Close()
				return nil, 0, err
			}
			p.JuryMembers = append(p.JuryMembers, m)
		}
		juryRows.Close()
	}
	return panels, total, nil
}

func (r *PanelRepository) Update(ctx context.Context, p *Panel) (*Panel, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx,
		`UPDATE judge_panels SET name=$1, final_judge_id=$2 WHERE id=$3 AND user_id=$4`,
		p.Name, p.FinalJudgeID, p.ID, p.UserID)
	if err != nil {
		return nil, fmt.Errorf("update panel: %w", err)
	}

	_, err = tx.Exec(ctx, `DELETE FROM judge_panel_juries WHERE panel_id=$1`, p.ID)
	if err != nil {
		return nil, fmt.Errorf("delete panel juries: %w", err)
	}

	for _, m := range p.JuryMembers {
		_, err := tx.Exec(ctx,
			`INSERT INTO judge_panel_juries (panel_id, judge_id) VALUES ($1, $2)`,
			p.ID, m.JudgeID)
		if err != nil {
			return nil, fmt.Errorf("insert panel jury: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit: %w", err)
	}

	return r.GetByID(ctx, p.ID, p.UserID)
}

func (r *PanelRepository) Delete(ctx context.Context, id, userID string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM judge_panels WHERE id=$1 AND user_id=$2`, id, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("panel not found")
	}
	return nil
}

// ── LLM Provider Lookup ─────────────────────────────────────

type ProviderInfo struct {
	BaseURL                  string
	APIToken                 string
	OpenAICompatible         bool
	TimeoutSeconds           int
	DefaultTemperature       float64
	DefaultTopP              float64
	DefaultMaxTokens         int
	DefaultFrequencyPenalty  float64
	DefaultTopK              int
	DefaultRepetitionPenalty float64
	DefaultPresencePenalty   float64
}

func (r *PanelRepository) GetProviderByID(ctx context.Context, id string) (*ProviderInfo, error) {
	p := &ProviderInfo{}
	err := r.pool.QueryRow(ctx,
		`SELECT base_url, api_token, openai_compatible, timeout_seconds,
		        COALESCE(default_temperature,0), COALESCE(default_top_p,0),
		        COALESCE(default_max_tokens,0), COALESCE(default_frequency_penalty,0),
		        COALESCE(default_top_k,0), COALESCE(default_repetition_penalty,0), COALESCE(default_presence_penalty,0)
		 FROM llm_providers WHERE id = $1`, id,
	).Scan(&p.BaseURL, &p.APIToken, &p.OpenAICompatible, &p.TimeoutSeconds,
		&p.DefaultTemperature, &p.DefaultTopP, &p.DefaultMaxTokens, &p.DefaultFrequencyPenalty,
		&p.DefaultTopK, &p.DefaultRepetitionPenalty, &p.DefaultPresencePenalty)
	if err != nil {
		return nil, fmt.Errorf("get provider: %w", err)
	}
	return p, nil
}

func (r *PanelRepository) GetJudgesByPanelID(ctx context.Context, panelID string) (juries []*Judge, final *Judge, err error) {
	p := &Panel{}
	err = r.pool.QueryRow(ctx,
		`SELECT final_judge_id FROM judge_panels WHERE id = $1`, panelID,
	).Scan(&p.FinalJudgeID)
	if err != nil {
		return nil, nil, fmt.Errorf("get panel: %w", err)
	}

	juryRows, err := r.pool.Query(ctx,
		`SELECT `+judgeColsAliased+` FROM judges j
		 JOIN judge_panel_juries jpj ON jpj.judge_id = j.id
		 WHERE jpj.panel_id = $1`, panelID)
	if err != nil {
		return nil, nil, fmt.Errorf("get panel juries: %w", err)
	}
	defer juryRows.Close()
	for juryRows.Next() {
		j, err := scanJudge(juryRows)
		if err != nil {
			return nil, nil, err
		}
		juries = append(juries, j)
	}

	final, err = scanJudge(r.pool.QueryRow(ctx,
		`SELECT `+judgeCols+` FROM judges WHERE id = $1`, p.FinalJudgeID))
	if err != nil {
		return nil, nil, fmt.Errorf("get final judge: %w", err)
	}

	return juries, final, nil
}
