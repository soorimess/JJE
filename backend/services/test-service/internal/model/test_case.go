package model

import "time"

type TestCase struct {
	ID            string         `json:"id"`
	EvaluationID  string         `json:"evaluation_id"`
	InputPrompt   string         `json:"input_prompt"`
	SequenceOrder int            `json:"sequence_order"`
	ExpectedInfo  []ExpectedInfo `json:"expected_info"`
	CreatedAt     time.Time      `json:"created_at"`
}

type ExpectedInfo struct {
	ID              string    `json:"id"`
	TestCaseID      string    `json:"test_case_id"`
	AgentID         string    `json:"agent_id"`
	InfoDescription string    `json:"info_description"`
	MaxScore        int       `json:"max_score"`
	CreatedAt       time.Time `json:"created_at"`
}
