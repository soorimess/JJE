package service

import (
	"encoding/json"
	"fmt"

	"github.com/soorimess/JJE/services/test-service/internal/model"
)

// ScenarioRow matches the JSON structure users upload.
type ScenarioRow struct {
	Input        string             `json:"input"`
	ExpectedInfo []ExpectedInfoJSON `json:"expected_info_with_score"`
}

type ExpectedInfoJSON struct {
	Info    string `json:"info"`
	Score   int    `json:"score"`
	AgentID string `json:"agent_id,omitempty"`
}

func ParseJSONScenario(data []byte, evaluationID string) ([]*model.TestCase, error) {
	var rows []ScenarioRow
	if err := json.Unmarshal(data, &rows); err != nil {
		return nil, fmt.Errorf("parse scenario JSON: %w", err)
	}

	var cases []*model.TestCase
	for i, row := range rows {
		tc := &model.TestCase{
			EvaluationID:  evaluationID,
			InputPrompt:   row.Input,
			SequenceOrder: i,
		}
		for _, ei := range row.ExpectedInfo {
			tc.ExpectedInfo = append(tc.ExpectedInfo, model.ExpectedInfo{
				InfoDescription: ei.Info,
				MaxScore:        ei.Score,
				AgentID:         ei.AgentID,
			})
		}
		cases = append(cases, tc)
	}
	return cases, nil
}
