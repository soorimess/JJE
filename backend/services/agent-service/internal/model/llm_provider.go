package model

import "time"

type LLMProvider struct {
	ID                       string    `json:"id"`
	UserID                   string    `json:"user_id"`
	Name                     string    `json:"name"`
	BaseURL                  string    `json:"base_url"`
	APIToken                 string    `json:"api_token"`
	OpenAICompatible         bool      `json:"openai_compatible"`
	TimeoutSeconds           int       `json:"timeout_seconds"`
	DefaultTemperature       float64   `json:"default_temperature"`
	DefaultTopP              float64   `json:"default_top_p"`
	DefaultMaxTokens         int       `json:"default_max_tokens"`
	DefaultFrequencyPenalty  float64   `json:"default_frequency_penalty"`
	DefaultTopK              int       `json:"default_top_k"`
	DefaultRepetitionPenalty float64   `json:"default_repetition_penalty"`
	DefaultPresencePenalty   float64   `json:"default_presence_penalty"`
	CreatedAt                time.Time `json:"created_at"`
	UpdatedAt                time.Time `json:"updated_at"`
}
