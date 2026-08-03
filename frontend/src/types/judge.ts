export interface Judge {
  id: string;
  user_id: string;
  name: string;
  role: 'jury' | 'final';
  llm_endpoint: string;
  llm_model: string;
  llm_token: string;
  openai_compatible: boolean;
  system_prompt: string;
  temperature: number;
  timeout_seconds: number;
  llm_provider_id: string;
  top_p: number;
  max_tokens: number;
  frequency_penalty: number;
  top_k: number;
  repetition_penalty: number;
  presence_penalty: number;
  created_at: string;
  updated_at: string;
}

export interface JudgeFormData {
  name: string;
  role: 'jury' | 'final';
  llm_endpoint: string;
  llm_model: string;
  llm_token: string;
  openai_compatible: boolean;
  system_prompt: string;
  temperature: number;
  timeout_seconds: number;
  custom_timeout: boolean;
  llm_provider_id: string;
  top_p?: number;
  max_tokens?: number;
  frequency_penalty?: number;
  top_k?: number;
  repetition_penalty?: number;
  presence_penalty?: number;
}
