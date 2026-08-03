import api from './api';
import type { LLMProvider, LLMProviderFormData } from '../types/llmProvider';

export const llmProviderService = {
  async getProviders() {
    const { data } = await api.get<{ providers: LLMProvider[]; total: number }>('/llm-providers');
    return data;
  },

  async getProvider(id: string) {
    const { data } = await api.get<LLMProvider>(`/llm-providers/${id}`);
    return data;
  },

  async createProvider(formData: LLMProviderFormData) {
    const { data } = await api.post<LLMProvider>('/llm-providers', formData);
    return data;
  },

  async updateProvider(id: string, formData: LLMProviderFormData) {
    const { data } = await api.put<LLMProvider>(`/llm-providers/${id}`, formData);
    return data;
  },

  async deleteProvider(id: string) {
    await api.delete(`/llm-providers/${id}`);
  },
};
