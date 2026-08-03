package model

import "time"

type Agent struct {
	ID                string    `json:"id"`
	UserID            string    `json:"user_id"`
	Name              string    `json:"name"`
	LLMAddress        string    `json:"llm_address"`
	SystemPrompt      string    `json:"system_prompt"`
	ConfigJSON        string    `json:"config_json"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
	LLMProviderID     string    `json:"llm_provider_id"`
	Temperature       float64   `json:"temperature"`
	TopP              float64   `json:"top_p"`
	MaxTokens         int       `json:"max_tokens"`
	FrequencyPenalty  float64   `json:"frequency_penalty"`
	TopK              int       `json:"top_k"`
	RepetitionPenalty float64   `json:"repetition_penalty"`
	PresencePenalty   float64   `json:"presence_penalty"`
}

type Chain struct {
	ID          string        `json:"id"`
	UserID      string        `json:"user_id"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Members     []ChainMember `json:"members"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
}

type ChainMember struct {
	AgentID  string `json:"agent_id"`
	Position int    `json:"position"`
}
