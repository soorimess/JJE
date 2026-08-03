import api from './api';
import type { Scenario, ScenarioDetail } from '../types/scenario';

export const scenarioService = {
  async getScenarios() {
    const { data } = await api.get<{ scenarios: Scenario[]; total: number }>('/scenarios');
    return data;
  },

  async getScenario(id: string) {
    const { data } = await api.get<ScenarioDetail>(`/scenarios/${id}`);
    return data;
  },

  async createScenario(name: string, fileContent: string) {
    const { data } = await api.post<Scenario>('/scenarios', { name, file_content: fileContent });
    return data;
  },

  async updateScenario(id: string, name: string, fileContent?: string) {
    const body: Record<string, string> = { name };
    if (fileContent) body.file_content = fileContent;
    const { data } = await api.put<Scenario>(`/scenarios/${id}`, body);
    return data;
  },

  async deleteScenario(id: string) {
    await api.delete(`/scenarios/${id}`);
  },
};
