package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/soorimess/JJE/services/agent-service/internal/model"
)

type ChainRepository struct {
	db *pgxpool.Pool
}

func NewChainRepository(db *pgxpool.Pool) *ChainRepository {
	return &ChainRepository{db: db}
}

func (r *ChainRepository) Create(ctx context.Context, c *model.Chain) (*model.Chain, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	err = tx.QueryRow(ctx,
		`INSERT INTO agent_chains (user_id, name, description) VALUES ($1, $2, $3)
		 RETURNING id, user_id, name, description, created_at, updated_at`,
		c.UserID, c.Name, c.Description,
	).Scan(&c.ID, &c.UserID, &c.Name, &c.Description, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert chain: %w", err)
	}

	for _, m := range c.Members {
		_, err := tx.Exec(ctx,
			`INSERT INTO agent_chain_members (chain_id, agent_id, position) VALUES ($1, $2, $3)`,
			c.ID, m.AgentID, m.Position,
		)
		if err != nil {
			return nil, fmt.Errorf("insert chain member: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit tx: %w", err)
	}
	return c, nil
}

func (r *ChainRepository) GetByID(ctx context.Context, id, userID string) (*model.Chain, error) {
	c := &model.Chain{}
	err := r.db.QueryRow(ctx,
		`SELECT id, user_id, name, description, created_at, updated_at
		 FROM agent_chains WHERE id=$1 AND user_id=$2`, id, userID,
	).Scan(&c.ID, &c.UserID, &c.Name, &c.Description, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get chain: %w", err)
	}

	members, err := r.getMembers(ctx, c.ID)
	if err != nil {
		return nil, err
	}
	c.Members = members
	return c, nil
}

func (r *ChainRepository) List(ctx context.Context, userID string, page, limit int) ([]*model.Chain, int, error) {
	if limit <= 0 {
		limit = 20
	}
	offset := (page - 1) * limit
	if offset < 0 {
		offset = 0
	}

	var total int
	if err := r.db.QueryRow(ctx, `SELECT count(*) FROM agent_chains WHERE user_id=$1`, userID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count chains: %w", err)
	}

	rows, err := r.db.Query(ctx,
		`SELECT id, user_id, name, description, created_at, updated_at
		 FROM agent_chains WHERE user_id=$1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		userID, limit, offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("list chains: %w", err)
	}
	defer rows.Close()

	var chains []*model.Chain
	for rows.Next() {
		c := &model.Chain{}
		if err := rows.Scan(&c.ID, &c.UserID, &c.Name, &c.Description, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, 0, fmt.Errorf("scan chain: %w", err)
		}
		members, err := r.getMembers(ctx, c.ID)
		if err != nil {
			return nil, 0, err
		}
		c.Members = members
		chains = append(chains, c)
	}
	return chains, total, nil
}

func (r *ChainRepository) Update(ctx context.Context, c *model.Chain) (*model.Chain, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	err = tx.QueryRow(ctx,
		`UPDATE agent_chains SET name=$1, description=$2 WHERE id=$3 AND user_id=$4
		 RETURNING id, user_id, name, description, created_at, updated_at`,
		c.Name, c.Description, c.ID, c.UserID,
	).Scan(&c.ID, &c.UserID, &c.Name, &c.Description, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("update chain: %w", err)
	}

	if _, err := tx.Exec(ctx, `DELETE FROM agent_chain_members WHERE chain_id=$1`, c.ID); err != nil {
		return nil, fmt.Errorf("delete old members: %w", err)
	}
	for _, m := range c.Members {
		if _, err := tx.Exec(ctx,
			`INSERT INTO agent_chain_members (chain_id, agent_id, position) VALUES ($1, $2, $3)`,
			c.ID, m.AgentID, m.Position,
		); err != nil {
			return nil, fmt.Errorf("insert chain member: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit tx: %w", err)
	}
	return c, nil
}

func (r *ChainRepository) Delete(ctx context.Context, id, userID string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM agent_chains WHERE id=$1 AND user_id=$2`, id, userID)
	if err != nil {
		return fmt.Errorf("delete chain: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("chain not found")
	}
	return nil
}

func (r *ChainRepository) getMembers(ctx context.Context, chainID string) ([]model.ChainMember, error) {
	rows, err := r.db.Query(ctx,
		`SELECT agent_id, position FROM agent_chain_members WHERE chain_id=$1 ORDER BY position`, chainID,
	)
	if err != nil {
		return nil, fmt.Errorf("get chain members: %w", err)
	}
	defer rows.Close()

	var members []model.ChainMember
	for rows.Next() {
		var m model.ChainMember
		if err := rows.Scan(&m.AgentID, &m.Position); err != nil {
			return nil, fmt.Errorf("scan member: %w", err)
		}
		members = append(members, m)
	}
	return members, nil
}
