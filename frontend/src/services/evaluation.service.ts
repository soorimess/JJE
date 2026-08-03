import api from './api';
import type { Evaluation, CreateEvaluationRequest } from '../types/evaluation';

export const evaluationService = {
  async createEvaluation(req: CreateEvaluationRequest) {
    const { data } = await api.post<Evaluation>('/evaluations', req);
    return data;
  },

  async getEvaluation(id: string) {
    const { data } = await api.get<Evaluation>(`/evaluations/${id}`);
    return data;
  },

  async getEvaluations() {
    const { data } = await api.get<{ evaluations: Evaluation[] }>('/evaluations');
    return data;
  },
};
