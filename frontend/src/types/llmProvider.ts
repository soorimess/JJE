export interface LLMProvider {
  id: string;
  user_id: string;
  name: string;
  base_url: string;
  api_token: string;
  openai_compatible: boolean;
  timeout_seconds: number;
  default_temperature: number;
  default_top_p: number;
  default_max_tokens: number;
  default_frequency_penalty: number;
  default_top_k: number;
  default_repetition_penalty: number;
  default_presence_penalty: number;
  created_at: string;
  updated_at: string;
}

export interface LLMProviderFormData {
  name: string;
  base_url: string;
  api_token: string;
  openai_compatible: boolean;
  timeout_seconds: number;
  default_temperature: number;
  default_top_p: number;
  default_max_tokens: number;
  default_frequency_penalty: number;
  default_top_k: number;
  default_repetition_penalty: number;
  default_presence_penalty: number;
}
