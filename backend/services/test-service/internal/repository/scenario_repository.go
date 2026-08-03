package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Scenario struct {
	ID             string
	UserID         string
	Name           string
	MinioObjectKey string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type ScenarioRepository struct {
	db *pgxpool.Pool
}

func NewScenarioRepository(db *pgxpool.Pool) *ScenarioRepository {
	return &ScenarioRepository{db: db}
}

func (r *ScenarioRepository) Create(ctx context.Context, s *Scenario) (*Scenario, error) {
	err := r.db.QueryRow(ctx,
		`INSERT INTO scenarios (user_id, name, minio_object_key)
		 VALUES ($1, $2, $3)
		 RETURNING id, created_at, updated_at`,
		s.UserID, s.Name, s.MinioObjectKey,
	).Scan(&s.ID, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert scenario: %w", err)
	}
	return s, nil
}

func (r *ScenarioRepository) GetByID(ctx context.Context, id, userID string) (*Scenario, error) {
	s := &Scenario{}
	err := r.db.QueryRow(ctx,
		`SELECT id, user_id, name, minio_object_key, created_at, updated_at
		 FROM scenarios WHERE id=$1 AND user_id=$2`, id, userID,
	).Scan(&s.ID, &s.UserID, &s.Name, &s.MinioObjectKey, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get scenario: %w", err)
	}
	return s, nil
}

func (r *ScenarioRepository) List(ctx context.Context, userID string, limit, offset int) ([]*Scenario, int, error) {
	var total int
	if err := r.db.QueryRow(ctx, `SELECT count(*) FROM scenarios WHERE user_id=$1`, userID).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := r.db.Query(ctx,
		`SELECT id, user_id, name, minio_object_key, created_at, updated_at
		 FROM scenarios WHERE user_id=$1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var scenarios []*Scenario
	for rows.Next() {
		s := &Scenario{}
		if err := rows.Scan(&s.ID, &s.UserID, &s.Name, &s.MinioObjectKey, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, 0, err
		}
		scenarios = append(scenarios, s)
	}
	return scenarios, total, nil
}

func (r *ScenarioRepository) Update(ctx context.Context, s *Scenario) (*Scenario, error) {
	err := r.db.QueryRow(ctx,
		`UPDATE scenarios SET name=$1, minio_object_key=$2 WHERE id=$3 AND user_id=$4
		 RETURNING updated_at`,
		s.Name, s.MinioObjectKey, s.ID, s.UserID,
	).Scan(&s.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("update scenario: %w", err)
	}
	return s, nil
}

func (r *ScenarioRepository) Delete(ctx context.Context, id, userID string) (string, error) {
	var objectKey string
	err := r.db.QueryRow(ctx,
		`DELETE FROM scenarios WHERE id=$1 AND user_id=$2 RETURNING minio_object_key`,
		id, userID).Scan(&objectKey)
	if err != nil {
		if err == pgx.ErrNoRows {
			return "", fmt.Errorf("scenario not found")
		}
		return "", fmt.Errorf("delete scenario: %w", err)
	}
	return objectKey, nil
}
