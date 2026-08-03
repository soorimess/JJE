import api from './api';
import type { JudgePanel, JudgePanelFormData } from '../types/judgePanel';

export const judgePanelService = {
  async getPanels() {
    const { data } = await api.get<{ panels: JudgePanel[]; total: number }>('/judge-panels');
    return data;
  },

  async getPanel(id: string) {
    const { data } = await api.get<JudgePanel>(`/judge-panels/${id}`);
    return data;
  },

  async createPanel(formData: JudgePanelFormData) {
    const { data } = await api.post<JudgePanel>('/judge-panels', formData);
    return data;
  },

  async updatePanel(id: string, formData: JudgePanelFormData) {
    const { data } = await api.put<JudgePanel>(`/judge-panels/${id}`, formData);
    return data;
  },

  async deletePanel(id: string) {
    await api.delete(`/judge-panels/${id}`);
  },
};
