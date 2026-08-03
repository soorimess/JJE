import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { agentService } from '../services/agent.service';
import { llmProviderService } from '../services/llmProvider.service';
import ConfirmDialog from '../components/ConfirmDialog';
import type { Agent } from '../types/agent';
import type { LLMProvider } from '../types/llmProvider';
import './AgentList.css';

export default function AgentList() {
  const [agents, setAgents] = useState<Agent[]>([]);
  const [providers, setProviders] = useState<LLMProvider[]>([]);
  const [showConfirm, setShowConfirm] = useState(false);
  const [deleteId, setDeleteId] = useState('');

  useEffect(() => {
    loadAgents();
    llmProviderService.getProviders().then((res) => setProviders(res.providers ?? [])).catch(() => {});
  }, []);

  const providerMap = new Map(providers.map((p) => [p.id, p.name]));

  function loadAgents() {
    agentService.getAgents().then((res) => setAgents(res.agents ?? [])).catch(() => setAgents([]));
  }

  function handleDelete(id: string) {
    setDeleteId(id);
    setShowConfirm(true);
  }

  function onConfirmDelete() {
    if (!deleteId) return;
    agentService.deleteAgent(deleteId).then(() => { setShowConfirm(false); setDeleteId(''); loadAgents(); }).catch(() => { setShowConfirm(false); setDeleteId(''); });
  }

  function truncate(value: string, maxLen: number) {
    if (!value) return '';
    return value.length > maxLen ? value.slice(0, maxLen) + '...' : value;
  }

  function formatDate(iso: string) {
    if (!iso) return '';
    const d = new Date(iso);
    return d.toLocaleDateString() + ' ' + d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
  }

  function getProviderName(agent: Agent) {
    if (agent.llm_provider_id && providerMap.has(agent.llm_provider_id)) {
      return providerMap.get(agent.llm_provider_id)!;
    }
    return '—';
  }

  return (
    <>
      <header className="page-header">
        <h1 className="page-title">Agents</h1>
        <Link to="/agents/new" className="btn btn-primary">
          <span className="material-icons-outlined">add</span> New Agent
        </Link>
      </header>

      <div className="card">
        {agents.length > 0 ? (
          <table className="data-table agent-table">
            <thead>
              <tr>
                <th>Name</th>
                <th>LLM Provider</th>
                <th>Model</th>
                <th>Description</th>
                <th>Created</th>
                <th>Actions</th>
              </tr>
            </thead>
            <tbody>
              {agents.map((agent) => (
                <tr key={agent.id}>
                  <td>{agent.name}</td>
                  <td>{getProviderName(agent)}</td>
                  <td><code>{agent.llm_model_name || '—'}</code></td>
                  <td>{truncate(agent.description, 40)}</td>
                  <td>{formatDate(agent.created_at)}</td>
                  <td className="actions-cell">
                    <Link to={`/agents/edit/${agent.id}`} className="btn btn-secondary btn-sm">
                      <span className="material-icons-outlined">edit</span> Edit
                    </Link>
                    <button type="button" className="btn btn-danger btn-sm" onClick={() => handleDelete(agent.id)}>
                      <span className="material-icons-outlined">delete</span> Delete
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        ) : (
          <div className="empty-state">
            <span className="material-icons-outlined empty-icon">smart_toy</span>
            <p>No agents yet. Click <strong>New Agent</strong> above to get started.</p>
          </div>
        )}
      </div>

      <ConfirmDialog
        title="Delete Agent"
        message="Are you sure you want to delete this agent?"
        visible={showConfirm}
        onConfirm={onConfirmDelete}
        onCancel={() => { setShowConfirm(false); setDeleteId(''); }}
      />
    </>
  );
}
