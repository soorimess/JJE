package model

import "time"

type Evaluation struct {
	ID           string     `json:"id"`
	UserID       string     `json:"user_id"`
	AgentID      string     `json:"agent_id"`
	ChainID      string     `json:"chain_id"`
	Type         string     `json:"type"`
	Status       string     `json:"status"`
	JudgePanelID string     `json:"judge_panel_id"`
	ScenarioID   string     `json:"scenario_id"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	CompletedAt  *time.Time `json:"completed_at"`
}
