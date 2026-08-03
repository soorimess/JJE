import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { agentService } from '../services/agent.service';
import { evaluationService } from '../services/evaluation.service';
import { judgeService } from '../services/judge.service';
import { llmProviderService } from '../services/llmProvider.service';
import { judgePanelService } from '../services/judgePanel.service';
import { scenarioService } from '../services/scenario.service';
import type { Evaluation } from '../types/evaluation';
import './Dashboard.css';

export default function Dashboard() {
  const [agentCount, setAgentCount] = useState(0);
  const [chainCount, setChainCount] = useState(0);
  const [evalCount, setEvalCount] = useState(0);
  const [judgeCount, setJudgeCount] = useState(0);
  const [providerCount, setProviderCount] = useState(0);
  const [panelCount, setPanelCount] = useState(0);
  const [scenarioCount, setScenarioCount] = useState(0);
  const [recentEvals, setRecentEvals] = useState<Evaluation[]>([]);

  useEffect(() => {
    Promise.all([
      agentService.getAgents(),
      agentService.getChains(),
      evaluationService.getEvaluations(),
      judgeService.getJudges(),
      llmProviderService.getProviders(),
      judgePanelService.getPanels(),
      scenarioService.getScenarios(),
    ]).then(([agents, chains, evals, judges, providers, panels, scenarios]) => {
      setAgentCount(agents.agents?.length ?? 0);
      setChainCount(chains.chains?.length ?? 0);
      setEvalCount(evals.evaluations?.length ?? 0);
      setJudgeCount(judges.judges?.length ?? 0);
      setProviderCount(providers.providers?.length ?? 0);
      setPanelCount(panels.panels?.length ?? 0);
      setScenarioCount(scenarios.scenarios?.length ?? 0);
      const sorted = (evals.evaluations ?? [])
        .sort((a, b) => new Date(b.created_at).getTime() - new Date(a.created_at).getTime())
        .slice(0, 5);
      setRecentEvals(sorted);
    }).catch(() => {
      setAgentCount(0);
      setChainCount(0);
      setEvalCount(0);
      setJudgeCount(0);
      setProviderCount(0);
      setPanelCount(0);
      setScenarioCount(0);
      setRecentEvals([]);
    });
  }, []);

  function truncateId(id: string) {
    return id ? id.substring(0, 8) : '';
  }

  function formatDate(iso: string) {
    if (!iso) return '';
    const d = new Date(iso);
    return d.toLocaleDateString() + ' ' + d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
  }

  return (
    <>
      <header className="page-header">
        <h1 className="page-title">Dashboard</h1>
      </header>

      <section className="stats-grid">
        <div className="stat-card card">
          <span className="material-icons-outlined stat-icon">smart_toy</span>
          <span className="stat-value">{agentCount}</span>
          <span className="stat-label">Agents</span>
        </div>
        <div className="stat-card card">
          <span className="material-icons-outlined stat-icon">link</span>
          <span className="stat-value">{chainCount}</span>
          <span className="stat-label">Chains</span>
        </div>
        <div className="stat-card card">
          <span className="material-icons-outlined stat-icon">science</span>
          <span className="stat-value">{evalCount}</span>
          <span className="stat-label">Evaluations</span>
        </div>
        <div className="stat-card card">
          <span className="material-icons-outlined stat-icon">gavel</span>
          <span className="stat-value">{judgeCount}</span>
          <span className="stat-label">Judges</span>
        </div>
        <div className="stat-card card">
          <span className="material-icons-outlined stat-icon">dns</span>
          <span className="stat-value">{providerCount}</span>
          <span className="stat-label">LLM Providers</span>
        </div>
        <div className="stat-card card">
          <span className="material-icons-outlined stat-icon">view_list</span>
          <span className="stat-value">{panelCount}</span>
          <span className="stat-label">Judge Panels</span>
        </div>
        <div className="stat-card card">
          <span className="material-icons-outlined stat-icon">quiz</span>
          <span className="stat-value">{scenarioCount}</span>
          <span className="stat-label">Scenarios</span>
        </div>
      </section>

      <section className="recent-section card">
        <h2 className="section-title">Recent Evaluations</h2>
        {recentEvals.length > 0 ? (
          <table className="data-table dashboard-table">
            <thead>
              <tr>
                <th>ID</th>
                <th>Type</th>
                <th>Status</th>
                <th>Created At</th>
                <th>Action</th>
              </tr>
            </thead>
            <tbody>
              {recentEvals.map((ev) => (
                <tr key={ev.id}>
                  <td><code>{truncateId(ev.id)}</code></td>
                  <td>{ev.eval_type}</td>
                  <td><span className={`badge badge-${ev.status}`}>{ev.status}</span></td>
                  <td>{formatDate(ev.created_at)}</td>
                  <td><Link to={`/results/${ev.id}`} className="view-link">View</Link></td>
                </tr>
              ))}
            </tbody>
          </table>
        ) : (
          <div className="empty-state">No evaluations yet.</div>
        )}
      </section>
    </>
  );
}
