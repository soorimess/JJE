package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/soorimess/JJE/services/evaluation-service/internal/model"
)

type EvalRepository struct {
	db *pgxpool.Pool
}

func NewEvalRepository(db *pgxpool.Pool) *EvalRepository {
	return &EvalRepository{db: db}
}

func (r *EvalRepository) Create(ctx context.Context, e *model.Evaluation) (*model.Evaluation, error) {
	err := r.db.QueryRow(ctx,
		`INSERT INTO evaluations (user_id, agent_id, chain_id, type, status, judge_panel_id, scenario_id)
		 VALUES ($1, NULLIF($2,'')::uuid, NULLIF($3,'')::uuid, $4::evaluation_type, $5::evaluation_status,
		         NULLIF($6,'')::uuid, NULLIF($7,'')::uuid)
		 RETURNING id, created_at, updated_at`,
		e.UserID, e.AgentID, e.ChainID, e.Type, e.Status, e.JudgePanelID, e.ScenarioID,
	).Scan(&e.ID, &e.CreatedAt, &e.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert evaluation: %w", err)
	}
	return e, nil
}

func (r *EvalRepository) GetByID(ctx context.Context, id, userID string) (*model.Evaluation, error) {
	e := &model.Evaluation{}
	var agentID, chainID *string

	query := `SELECT id, user_id, agent_id::text, chain_id::text, type::text, status::text,
	                 COALESCE(judge_panel_id::text,''), COALESCE(scenario_id::text,''),
	                 created_at, updated_at, completed_at
	          FROM evaluations WHERE id=$1`
	var args []interface{}
	args = append(args, id)

	if userID != "" {
		query += " AND user_id=$2"
		args = append(args, userID)
	}

	err := r.db.QueryRow(ctx, query, args...).Scan(
		&e.ID, &e.UserID, &agentID, &chainID, &e.Type, &e.Status,
		&e.JudgePanelID, &e.ScenarioID,
		&e.CreatedAt, &e.UpdatedAt, &e.CompletedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get evaluation: %w", err)
	}
	if agentID != nil {
		e.AgentID = *agentID
	}
	if chainID != nil {
		e.ChainID = *chainID
	}
	return e, nil
}

func (r *EvalRepository) List(ctx context.Context, userID string, page, limit int) ([]*model.Evaluation, int, error) {
	if limit <= 0 {
		limit = 20
	}
	offset := (page - 1) * limit
	if offset < 0 {
		offset = 0
	}

	var total int
	if err := r.db.QueryRow(ctx, `SELECT count(*) FROM evaluations WHERE user_id=$1`, userID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count evaluations: %w", err)
	}

	rows, err := r.db.Query(ctx,
		`SELECT id, user_id, COALESCE(agent_id::text,''), COALESCE(chain_id::text,''),
		        type::text, status::text, COALESCE(judge_panel_id::text,''), COALESCE(scenario_id::text,''),
		        created_at, updated_at, completed_at
		 FROM evaluations WHERE user_id=$1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		userID, limit, offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("list evaluations: %w", err)
	}
	defer rows.Close()

	var evals []*model.Evaluation
	for rows.Next() {
		e := &model.Evaluation{}
		if err := rows.Scan(&e.ID, &e.UserID, &e.AgentID, &e.ChainID,
			&e.Type, &e.Status, &e.JudgePanelID, &e.ScenarioID,
			&e.CreatedAt, &e.UpdatedAt, &e.CompletedAt); err != nil {
			return nil, 0, fmt.Errorf("scan evaluation: %w", err)
		}
		evals = append(evals, e)
	}
	return evals, total, nil
}

func (r *EvalRepository) UpdateStatus(ctx context.Context, id, status string) error {
	var completedAt *time.Time
	if status == "completed" || status == "failed" {
		now := time.Now()
		completedAt = &now
	}
	_, err := r.db.Exec(ctx,
		`UPDATE evaluations SET status=$1::evaluation_status, completed_at=$2 WHERE id=$3`,
		status, completedAt, id,
	)
	if err != nil {
		return fmt.Errorf("update status: %w", err)
	}
	return nil
}
