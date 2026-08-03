import api from './api';
import type { EvaluationResult } from '../types/result';

export const resultService = {
  async getResult(id: string) {
    const { data } = await api.get<EvaluationResult>(`/results/${id}`);
    return data;
  },

  async getResultsByEvaluation(evalId: string) {
    const { data } = await api.get<{
      results: EvaluationResult[];
      overall_total_score: number;
      overall_max_score: number;
    }>(`/results/evaluation/${evalId}`);
    return data;
  },
};
