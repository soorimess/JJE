package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/soorimess/JJE/services/test-service/internal/model"
)

type TestRepository struct {
	db *pgxpool.Pool
}

func NewTestRepository(db *pgxpool.Pool) *TestRepository {
	return &TestRepository{db: db}
}

func (r *TestRepository) CreateTestCase(ctx context.Context, tc *model.TestCase) (*model.TestCase, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	err = tx.QueryRow(ctx,
		`INSERT INTO test_cases (evaluation_id, input_prompt, sequence_order)
		 VALUES ($1, $2, $3) RETURNING id, created_at`,
		tc.EvaluationID, tc.InputPrompt, tc.SequenceOrder,
	).Scan(&tc.ID, &tc.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert test_case: %w", err)
	}

	for i := range tc.ExpectedInfo {
		ei := &tc.ExpectedInfo[i]
		err = tx.QueryRow(ctx,
			`INSERT INTO expected_info (test_case_id, agent_id, info_description, max_score)
			 VALUES ($1, NULLIF($2,'')::uuid, $3, $4) RETURNING id, created_at`,
			tc.ID, ei.AgentID, ei.InfoDescription, ei.MaxScore,
		).Scan(&ei.ID, &ei.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("insert expected_info: %w", err)
		}
		ei.TestCaseID = tc.ID
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit: %w", err)
	}
	return tc, nil
}

func (r *TestRepository) GetByID(ctx context.Context, id string) (*model.TestCase, error) {
	tc := &model.TestCase{}
	err := r.db.QueryRow(ctx,
		`SELECT id, evaluation_id, input_prompt, sequence_order, created_at
		 FROM test_cases WHERE id = $1`, id,
	).Scan(&tc.ID, &tc.EvaluationID, &tc.InputPrompt, &tc.SequenceOrder, &tc.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get test_case: %w", err)
	}
	ei, err := r.getExpectedInfo(ctx, tc.ID)
	if err != nil {
		return nil, err
	}
	tc.ExpectedInfo = ei
	return tc, nil
}

func (r *TestRepository) ListByEvaluation(ctx context.Context, evaluationID string) ([]*model.TestCase, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, evaluation_id, input_prompt, sequence_order, created_at
		 FROM test_cases WHERE evaluation_id = $1 ORDER BY sequence_order`, evaluationID,
	)
	if err != nil {
		return nil, fmt.Errorf("list test_cases: %w", err)
	}
	defer rows.Close()

	var cases []*model.TestCase
	for rows.Next() {
		tc := &model.TestCase{}
		if err := rows.Scan(&tc.ID, &tc.EvaluationID, &tc.InputPrompt, &tc.SequenceOrder, &tc.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan test_case: %w", err)
		}
		ei, err := r.getExpectedInfo(ctx, tc.ID)
		if err != nil {
			return nil, err
		}
		tc.ExpectedInfo = ei
		cases = append(cases, tc)
	}
	return cases, nil
}

func (r *TestRepository) getExpectedInfo(ctx context.Context, testCaseID string) ([]model.ExpectedInfo, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, test_case_id, COALESCE(agent_id::text,''), info_description, max_score, created_at
		 FROM expected_info WHERE test_case_id = $1`, testCaseID,
	)
	if err != nil {
		return nil, fmt.Errorf("get expected_info: %w", err)
	}
	defer rows.Close()

	var items []model.ExpectedInfo
	for rows.Next() {
		var ei model.ExpectedInfo
		if err := rows.Scan(&ei.ID, &ei.TestCaseID, &ei.AgentID, &ei.InfoDescription, &ei.MaxScore, &ei.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan expected_info: %w", err)
		}
		items = append(items, ei)
	}
	return items, nil
}
