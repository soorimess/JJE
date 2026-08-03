package service

import (
	"testing"
)

func TestParseJSONScenario_Valid(t *testing.T) {
	input := `[
		{
			"input": "what is the best gift for a sport dad?",
			"expected_info_with_score": [
				{"info": "at least 3 sport product suggestion", "score": 10},
				{"info": "different type of product and not just one type", "score": 15}
			]
		},
		{
			"input": "recommend a book for a 10 year old",
			"expected_info_with_score": [
				{"info": "age-appropriate recommendation", "score": 5}
			]
		}
	]`

	cases, err := ParseJSONScenario([]byte(input), "eval-123")
	if err != nil {
		t.Fatalf("ParseJSONScenario() error = %v", err)
	}

	if len(cases) != 2 {
		t.Fatalf("expected 2 test cases, got %d", len(cases))
	}

	tc1 := cases[0]
	if tc1.EvaluationID != "eval-123" {
		t.Errorf("EvaluationID = %q, want %q", tc1.EvaluationID, "eval-123")
	}
	if tc1.InputPrompt != "what is the best gift for a sport dad?" {
		t.Errorf("InputPrompt = %q", tc1.InputPrompt)
	}
	if tc1.SequenceOrder != 0 {
		t.Errorf("SequenceOrder = %d, want 0", tc1.SequenceOrder)
	}
	if len(tc1.ExpectedInfo) != 2 {
		t.Fatalf("expected 2 expected_info, got %d", len(tc1.ExpectedInfo))
	}
	if tc1.ExpectedInfo[0].InfoDescription != "at least 3 sport product suggestion" {
		t.Errorf("info[0] = %q", tc1.ExpectedInfo[0].InfoDescription)
	}
	if tc1.ExpectedInfo[0].MaxScore != 10 {
		t.Errorf("score[0] = %d, want 10", tc1.ExpectedInfo[0].MaxScore)
	}
	if tc1.ExpectedInfo[1].MaxScore != 15 {
		t.Errorf("score[1] = %d, want 15", tc1.ExpectedInfo[1].MaxScore)
	}

	tc2 := cases[1]
	if tc2.SequenceOrder != 1 {
		t.Errorf("tc2 SequenceOrder = %d, want 1", tc2.SequenceOrder)
	}
	if len(tc2.ExpectedInfo) != 1 {
		t.Errorf("tc2 expected_info count = %d, want 1", len(tc2.ExpectedInfo))
	}
}

func TestParseJSONScenario_WithAgentID(t *testing.T) {
	input := `[{
		"input": "test",
		"expected_info_with_score": [
			{"info": "something", "score": 5, "agent_id": "agent-abc"}
		]
	}]`

	cases, err := ParseJSONScenario([]byte(input), "eval-1")
	if err != nil {
		t.Fatalf("error = %v", err)
	}
	if cases[0].ExpectedInfo[0].AgentID != "agent-abc" {
		t.Errorf("AgentID = %q, want %q", cases[0].ExpectedInfo[0].AgentID, "agent-abc")
	}
}

func TestParseJSONScenario_InvalidJSON(t *testing.T) {
	_, err := ParseJSONScenario([]byte("not json"), "eval-1")
	if err == nil {
		t.Error("expected error for invalid JSON")
	}
}

func TestParseJSONScenario_EmptyArray(t *testing.T) {
	cases, err := ParseJSONScenario([]byte("[]"), "eval-1")
	if err != nil {
		t.Fatalf("error = %v", err)
	}
	if len(cases) != 0 {
		t.Errorf("expected 0 cases, got %d", len(cases))
	}
}

func TestParseJSONScenario_NoExpectedInfo(t *testing.T) {
	input := `[{"input": "hello", "expected_info_with_score": []}]`
	cases, err := ParseJSONScenario([]byte(input), "eval-1")
	if err != nil {
		t.Fatalf("error = %v", err)
	}
	if len(cases) != 1 {
		t.Fatalf("expected 1 case, got %d", len(cases))
	}
	if len(cases[0].ExpectedInfo) != 0 {
		t.Errorf("expected 0 expected_info, got %d", len(cases[0].ExpectedInfo))
	}
}
