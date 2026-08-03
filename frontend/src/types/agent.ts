export interface Agent {
  id: string;
  user_id: string;
  name: string;
  llm_address: string;
  llm_token: string;
  llm_model_name: string;
  openai_compatible: boolean;
  system_prompt: string;
  description: string;
  timeout_seconds: number;
  llm_provider_id: string;
  temperature?: number;
  top_p?: number;
  max_tokens?: number;
  frequency_penalty?: number;
  top_k?: number;
  repetition_penalty?: number;
  presence_penalty?: number;
  created_at: string;
  updated_at: string;
}

export interface AgentFormData {
  name: string;
  llm_address: string;
  llm_token: string;
  llm_model_name: string;
  openai_compatible: boolean;
  system_prompt: string;
  description: string;
  timeout_seconds: number;
  custom_timeout: boolean;
  llm_provider_id: string;
  temperature?: number;
  top_p?: number;
  max_tokens?: number;
  frequency_penalty?: number;
  top_k?: number;
  repetition_penalty?: number;
  presence_penalty?: number;
}

export interface LLMModel {
  id: string;
  object: string;
  owned_by: string;
}

export interface LLMModelsResponse {
  data: LLMModel[];
}

export interface Chain {
  id: string;
  user_id: string;
  name: string;
  description: string;
  agents: ChainAgent[];
  created_at: string;
}

export interface ChainAgent {
  agent_id: string;
  agent_name: string;
  sequence_order: number;
}

export interface ChainFormData {
  name: string;
  description: string;
  agent_ids: string[];
}
