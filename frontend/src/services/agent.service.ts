import api from './api';
import type { Agent, AgentFormData, Chain, ChainFormData, LLMModelsResponse } from '../types/agent';

export const agentService = {
  async getAgents() {
    const { data } = await api.get<{ agents: Agent[] }>('/agents');
    return data;
  },

  async getAgent(id: string) {
    const { data } = await api.get<Agent>(`/agents/${id}`);
    return data;
  },

  async createAgent(formData: AgentFormData) {
    const { data } = await api.post<Agent>('/agents', formData);
    return data;
  },

  async updateAgent(id: string, formData: AgentFormData) {
    const { data } = await api.put<Agent>(`/agents/${id}`, formData);
    return data;
  },

  async deleteAgent(id: string) {
    await api.delete(`/agents/${id}`);
  },

  async fetchLLMModels(address: string, token: string) {
    const { data } = await api.post<LLMModelsResponse>('/llm/models', { address, token });
    return data;
  },

  async getChains() {
    const { data } = await api.get<{ chains: Chain[] }>('/chains');
    return data;
  },

  async getChain(id: string) {
    const { data } = await api.get<Chain>(`/chains/${id}`);
    return data;
  },

  async createChain(formData: ChainFormData) {
    const { data } = await api.post<Chain>('/chains', formData);
    return data;
  },

  async updateChain(id: string, formData: ChainFormData) {
    const { data } = await api.put<Chain>(`/chains/${id}`, formData);
    return data;
  },

  async deleteChain(id: string) {
    await api.delete(`/chains/${id}`);
  },
};
