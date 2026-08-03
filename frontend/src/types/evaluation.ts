export interface Evaluation {
  id: string;
  user_id: string;
  agent_id: string;
  chain_id: string;
  status: 'pending' | 'running' | 'completed' | 'failed';
  eval_type: string;
  judge_panel_id: string;
  scenario_id: string;
  created_at: string;
  updated_at: string;
  completed_at?: string;
}

export interface CreateEvaluationRequest {
  type: 'single_agent' | 'chain';
  agent_id?: string;
  chain_id?: string;
  scenario_file?: string;
  judge_panel_id?: string;
  scenario_id?: string;
}
