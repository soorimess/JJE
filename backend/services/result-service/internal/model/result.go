package model

import "time"

type EvaluationResult struct {
	ID               string        `json:"id"`
	EvaluationID     string        `json:"evaluation_id"`
	AgentID          string        `json:"agent_id"`
	TotalScore       int           `json:"total_score"`
	MaxPossibleScore int           `json:"max_possible_score"`
	SummaryJSON      string        `json:"summary_json"`
	ScoreDetails     []ScoreDetail `json:"score_details"`
	CreatedAt        time.Time     `json:"created_at"`
}

type ScoreDetail struct {
	ID                      string    `json:"id"`
	ResultID                string    `json:"result_id"`
	ExpectedInfoID          string    `json:"expected_info_id"`
	ExpectedInfoDescription string    `json:"expected_info_description"`
	Passed                  bool      `json:"passed"`
	ScoreAwarded            int       `json:"score_awarded"`
	MaxScore                int       `json:"max_score"`
	JudgeReasoning          string    `json:"judge_reasoning"`
	VoteBreakdownJSON       string    `json:"vote_breakdown_json"`
	InputPrompt             string    `json:"input_prompt"`
	AgentResponse           string    `json:"agent_response"`
	ErrorLog                string    `json:"error_log"`
	CreatedAt               time.Time `json:"created_at"`
}
