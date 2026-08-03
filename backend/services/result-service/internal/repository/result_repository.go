package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/soorimess/JJE/services/result-service/internal/model"
)

type ResultRepository struct {
	db *pgxpool.Pool
}

func NewResultRepository(db *pgxpool.Pool) *ResultRepository {
	return &ResultRepository{db: db}
}

func (r *ResultRepository) Store(ctx context.Context, res *model.EvaluationResult) (*model.EvaluationResult, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	// Remove any previous results for this evaluation+agent to prevent duplicates from retries
	_, _ = tx.Exec(ctx,
		`DELETE FROM evaluation_results WHERE evaluation_id = $1 AND COALESCE(agent_id::text,'') = $2`,
		res.EvaluationID, res.AgentID,
	)

	err = tx.QueryRow(ctx,
		`INSERT INTO evaluation_results (evaluation_id, agent_id, total_score, max_possible_score, summary)
		 VALUES ($1, NULLIF($2,'')::uuid, $3, $4, $5)
		 RETURNING id, created_at`,
		res.EvaluationID, res.AgentID, res.TotalScore, res.MaxPossibleScore, res.SummaryJSON,
	).Scan(&res.ID, &res.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert result: %w", err)
	}

	for i := range res.ScoreDetails {
		sd := &res.ScoreDetails[i]
		err = tx.QueryRow(ctx,
			`INSERT INTO score_details (result_id, expected_info_id, passed, score_awarded, judge_reasoning, vote_breakdown, input_prompt, agent_response, error_log, expected_info_description, max_score)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
			 RETURNING id, created_at`,
			res.ID, sd.ExpectedInfoID, sd.Passed, sd.ScoreAwarded, sd.JudgeReasoning, sd.VoteBreakdownJSON,
			sd.InputPrompt, sd.AgentResponse, sd.ErrorLog, sd.ExpectedInfoDescription, sd.MaxScore,
		).Scan(&sd.ID, &sd.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("insert score_detail: %w", err)
		}
		sd.ResultID = res.ID
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit: %w", err)
	}
	return res, nil
}

func (r *ResultRepository) GetByID(ctx context.Context, id string) (*model.EvaluationResult, error) {
	res := &model.EvaluationResult{}
	var agentID *string
	err := r.db.QueryRow(ctx,
		`SELECT id, evaluation_id, COALESCE(agent_id::text,''), total_score, max_possible_score, summary::text, created_at
		 FROM evaluation_results WHERE id=$1`, id,
	).Scan(&res.ID, &res.EvaluationID, &agentID, &res.TotalScore, &res.MaxPossibleScore, &res.SummaryJSON, &res.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get result: %w", err)
	}
	if agentID != nil {
		res.AgentID = *agentID
	}
	details, err := r.getDetails(ctx, res.ID)
	if err != nil {
		return nil, err
	}
	res.ScoreDetails = details
	return res, nil
}

func (r *ResultRepository) GetByEvaluation(ctx context.Context, evaluationID string) ([]*model.EvaluationResult, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, evaluation_id, COALESCE(agent_id::text,''), total_score, max_possible_score, summary::text, created_at
		 FROM evaluation_results WHERE evaluation_id=$1 ORDER BY created_at`, evaluationID,
	)
	if err != nil {
		return nil, fmt.Errorf("list results: %w", err)
	}
	defer rows.Close()

	var results []*model.EvaluationResult
	for rows.Next() {
		res := &model.EvaluationResult{}
		if err := rows.Scan(&res.ID, &res.EvaluationID, &res.AgentID,
			&res.TotalScore, &res.MaxPossibleScore, &res.SummaryJSON, &res.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan result: %w", err)
		}
		details, err := r.getDetails(ctx, res.ID)
		if err != nil {
			return nil, err
		}
		res.ScoreDetails = details
		results = append(results, res)
	}
	return results, nil
}

func (r *ResultRepository) getDetails(ctx context.Context, resultID string) ([]model.ScoreDetail, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, result_id, expected_info_id, passed, score_awarded, judge_reasoning, vote_breakdown::text,
		        input_prompt, agent_response, error_log, expected_info_description, max_score, created_at
		 FROM score_details WHERE result_id=$1`, resultID,
	)
	if err != nil {
		return nil, fmt.Errorf("get score_details: %w", err)
	}
	defer rows.Close()

	var details []model.ScoreDetail
	for rows.Next() {
		var sd model.ScoreDetail
		if err := rows.Scan(&sd.ID, &sd.ResultID, &sd.ExpectedInfoID, &sd.Passed,
			&sd.ScoreAwarded, &sd.JudgeReasoning, &sd.VoteBreakdownJSON,
			&sd.InputPrompt, &sd.AgentResponse, &sd.ErrorLog,
			&sd.ExpectedInfoDescription, &sd.MaxScore, &sd.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan score_detail: %w", err)
		}
		details = append(details, sd)
	}
	return details, nil
}
