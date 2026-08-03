import api from './api';
import type { Judge, JudgeFormData } from '../types/judge';
import type { LLMModelsResponse } from '../types/agent';

export const judgeService = {
  async getJudges() {
    const { data } = await api.get<{ judges: Judge[]; total: number }>('/judges');
    return data;
  },

  async getJudge(id: string) {
    const { data } = await api.get<Judge>(`/judges/${id}`);
    return data;
  },

  async createJudge(formData: JudgeFormData) {
    const { data } = await api.post<Judge>('/judges', formData);
    return data;
  },

  async updateJudge(id: string, formData: JudgeFormData) {
    const { data } = await api.put<Judge>(`/judges/${id}`, formData);
    return data;
  },

  async deleteJudge(id: string) {
    await api.delete(`/judges/${id}`);
  },

  async fetchLLMModels(address: string, token: string) {
    const { data } = await api.post<LLMModelsResponse>('/llm/models', { address, token });
    return data;
  },
};
