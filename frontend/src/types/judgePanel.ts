export interface PanelJuryMember {
  judge_id: string;
  judge_name: string;
}

export interface JudgePanel {
  id: string;
  user_id: string;
  name: string;
  final_judge_id: string;
  final_judge_name: string;
  jury_members: PanelJuryMember[];
  created_at: string;
  updated_at: string;
}

export interface JudgePanelFormData {
  name: string;
  final_judge_id: string;
  jury_judge_ids: string[];
}
