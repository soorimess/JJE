export interface ScenarioExpectedInfo {
  info: string;
  score: number;
}

export interface ScenarioQuestion {
  input: string;
  expected_info: ScenarioExpectedInfo[];
}

export interface Scenario {
  id: string;
  user_id: string;
  name: string;
  created_at: string;
  updated_at: string;
}

export interface ScenarioDetail extends Scenario {
  questions: ScenarioQuestion[];
}
