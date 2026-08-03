import { useEffect, useState, useCallback, type FormEvent } from 'react';
import { useNavigate, useParams, Link } from 'react-router-dom';
import { agentService } from '../services/agent.service';
import type { Agent, ChainFormData } from '../types/agent';
import ChainBuilder from '../components/ChainBuilder/ChainBuilder';
import './ChainForm.css';

export default function ChainForm() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const isEdit = !!id;

  const [name, setName] = useState('');
  const [description, setDescription] = useState('');
  const [chainAgentIds, setChainAgentIds] = useState<string[]>([]);
  const [availableAgents, setAvailableAgents] = useState<Agent[]>([]);
  const [loading, setLoading] = useState(false);
  const [errorMessage, setErrorMessage] = useState('');
  const [ready, setReady] = useState(false);

  useEffect(() => {
    const loadData = async () => {
      try {
        const agentsRes = await agentService.getAgents();
        setAvailableAgents(agentsRes.agents ?? []);

        if (id) {
          setLoading(true);
          const chain = await agentService.getChain(id);
          setName(chain.name ?? '');
          setDescription(chain.description ?? '');
          setChainAgentIds(
            (chain.agents ?? [])
              .sort((a, b) => (a.sequence_order ?? 0) - (b.sequence_order ?? 0))
              .map((a) => a.agent_id),
          );
          setLoading(false);
        }
      } catch {
        setLoading(false);
      }
      setReady(true);
    };
    loadData();
  }, [id]);

  const onChainChange = useCallback((ids: string[]) => {
    setChainAgentIds(ids);
  }, []);

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    if (chainAgentIds.length === 0) {
      setErrorMessage('Add at least one agent to the chain.');
      return;
    }
    setLoading(true);
    setErrorMessage('');
    const data: ChainFormData = { name, description, agent_ids: chainAgentIds };
    const promise = isEdit ? agentService.updateChain(id!, data) : agentService.createChain(data);
    promise.then(() => navigate('/chains')).catch((err) => {
      setLoading(false);
      setErrorMessage(err?.response?.data?.error ?? `Failed to ${isEdit ? 'update' : 'create'} chain.`);
    });
  }

  if (!ready) {
    return (
      <>
        <header className="page-header">
          <h1 className="page-title">{isEdit ? 'Edit Chain' : 'New Chain'}</h1>
        </header>
        <div className="card"><p className="loading-text">Loading...</p></div>
      </>
    );
  }

  return (
    <>
      <header className="page-header">
        <h1 className="page-title">{isEdit ? 'Edit Chain' : 'New Chain'}</h1>
      </header>

      <form onSubmit={onSubmit} className="chain-form-layout">
        {/* ── Top bar: name, description, actions ───── */}
        <div className="chain-form-topbar card">
          <div className="chain-form-fields">
            <div className="chain-field">
              <label className="form-label" htmlFor="chain-name">Name</label>
              <input
                id="chain-name"
                type="text"
                className="form-control"
                value={name}
                onChange={(e) => setName(e.target.value)}
                required
                placeholder="My Chain"
              />
            </div>
            <div className="chain-field chain-field-desc">
              <label className="form-label" htmlFor="chain-desc">Description</label>
              <input
                id="chain-desc"
                type="text"
                className="form-control"
                value={description}
                onChange={(e) => setDescription(e.target.value)}
                placeholder="What does this chain do?"
              />
            </div>
          </div>
          <div className="chain-form-actions">
            <span className="chain-agent-count">
              <span className="material-icons-outlined">account_tree</span>
              {chainAgentIds.length} agent{chainAgentIds.length !== 1 ? 's' : ''}
            </span>
            <button type="submit" className="btn btn-primary" disabled={loading}>
              {loading ? 'Saving...' : 'Save Chain'}
            </button>
            <Link to="/chains" className="btn btn-secondary">Cancel</Link>
          </div>
        </div>

        {errorMessage && <p className="auth-error" style={{ margin: '0 0 8px' }}>{errorMessage}</p>}

        {/* ── Visual Builder ──────────────────────── */}
        <ChainBuilder
          agents={availableAgents}
          initialAgentIds={chainAgentIds}
          onChainChange={onChainChange}
        />
      </form>
    </>
  );
}
