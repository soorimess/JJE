export interface EvaluationResult {
  id: string;
  evaluation_id: string;
  agent_id: string;
  total_score: number;
  max_possible_score: number;
  summary_json: string;
  score_details: ScoreDetail[];
  created_at: string;
}

export interface ScoreDetail {
  id: string;
  expected_info_id: string;
  expected_info_description: string;
  passed: boolean;
  score_awarded: number;
  max_score: number;
  judge_reasoning: string;
  vote_breakdown_json: string;
  input_prompt: string;
  agent_response: string;
  error_log: string;
}

export interface JuryVote {
  judge_id: string;
  judge_name: string;
  vote: boolean;
  confidence: number;
  reasoning: string;
}
