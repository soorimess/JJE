import { useEffect, useState, type FormEvent } from 'react';
import { useNavigate, useParams, Link } from 'react-router-dom';
import { agentService } from '../services/agent.service';
import { llmProviderService } from '../services/llmProvider.service';
import type { AgentFormData, LLMModel } from '../types/agent';
import type { LLMProvider } from '../types/llmProvider';
import './AgentForm.css';

const defaultForm: AgentFormData = {
  name: '',
  llm_address: '',
  llm_token: '',
  llm_model_name: '',
  openai_compatible: true,
  system_prompt: '',
  description: '',
  timeout_seconds: 120,
  custom_timeout: false,
  llm_provider_id: '',
};

export default function AgentForm() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const isEdit = !!id;

  const [form, setForm] = useState<AgentFormData>({ ...defaultForm });
  const [loading, setLoading] = useState(false);
  const [errorMessage, setErrorMessage] = useState('');
  const [availableModels, setAvailableModels] = useState<LLMModel[]>([]);
  const [modelsLoading, setModelsLoading] = useState(false);
  const [modelsError, setModelsError] = useState('');
  const [providers, setProviders] = useState<LLMProvider[]>([]);

  const selectedProvider = providers.find((p) => p.id === form.llm_provider_id);
  const useProvider = !!form.llm_provider_id;

  useEffect(() => {
    llmProviderService.getProviders().then((res) => setProviders(res.providers ?? [])).catch(() => {});
  }, []);

  useEffect(() => {
    if (id) {
      setLoading(true);
      agentService.getAgent(id).then((agent) => {
        const ts = agent.timeout_seconds ?? 120;
        const pid = agent.llm_provider_id ?? '';
        const prov = providers.find((p) => p.id === pid);

        const stripDefault = (val: number | undefined, provDefault: number | undefined): number | undefined => {
          if (val == null || val === 0) return undefined;
          if (prov && provDefault != null && val === provDefault) return undefined;
          return val;
        };

        setForm({
          name: agent.name ?? '',
          llm_address: agent.llm_address ?? '',
          llm_token: agent.llm_token ?? '',
          llm_model_name: agent.llm_model_name ?? '',
          openai_compatible: agent.openai_compatible ?? true,
          system_prompt: agent.system_prompt ?? '',
          description: agent.description ?? '',
          timeout_seconds: ts,
          custom_timeout: prov ? ts !== (prov.timeout_seconds || 120) : ts !== 120,
          llm_provider_id: pid,
          temperature: stripDefault(agent.temperature, prov?.default_temperature),
          top_p: stripDefault(agent.top_p, prov?.default_top_p),
          max_tokens: stripDefault(agent.max_tokens, prov?.default_max_tokens),
          frequency_penalty: stripDefault(agent.frequency_penalty, prov?.default_frequency_penalty),
          top_k: stripDefault(agent.top_k, prov?.default_top_k),
          repetition_penalty: stripDefault(agent.repetition_penalty, prov?.default_repetition_penalty),
          presence_penalty: stripDefault(agent.presence_penalty, prov?.default_presence_penalty),
        });
        setLoading(false);
        const addr = agent.llm_address || '';
        if (addr) fetchModels(addr, agent.llm_token ?? '');
      }).catch(() => setLoading(false));
    }
  }, [id, providers]);

  function updateField<K extends keyof AgentFormData>(key: K, value: AgentFormData[K]) {
    setForm((prev) => ({ ...prev, [key]: value }));
  }

  function resolveAddress() {
    if (useProvider && selectedProvider) return selectedProvider.base_url;
    return form.llm_address;
  }

  function resolveToken() {
    if (useProvider && selectedProvider) return selectedProvider.api_token;
    return form.llm_token;
  }

  function fetchModels(address?: string, token?: string) {
    const addr = address ?? resolveAddress();
    const tok = token ?? resolveToken();
    if (!addr) { setModelsError('Enter the LLM address first or select a provider.'); return; }
    setModelsLoading(true);
    setModelsError('');
    agentService.fetchLLMModels(addr, tok).then((res) => {
      setAvailableModels(res.data ?? []);
      setModelsLoading(false);
      if ((res.data ?? []).length === 0) setModelsError('No models returned from this host.');
    }).catch((err) => {
      setModelsLoading(false);
      setModelsError(err?.response?.data?.error ?? 'Could not reach LLM host. Check address and token.');
      setAvailableModels([]);
    });
  }

  function onProviderChange(providerId: string) {
    updateField('llm_provider_id', providerId);
    setAvailableModels([]);
    setModelsError('');
    if (providerId) {
      const p = providers.find((pr) => pr.id === providerId);
      if (p) fetchModels(p.base_url, p.api_token);
    }
  }

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    setLoading(true);
    setErrorMessage('');
    const data = { ...form };
    if (!data.custom_timeout) data.timeout_seconds = 120;

    const promise = isEdit ? agentService.updateAgent(id!, data) : agentService.createAgent(data);
    promise.then(() => navigate('/agents')).catch((err) => {
      setLoading(false);
      setErrorMessage(err?.response?.data?.error ?? `Failed to ${isEdit ? 'update' : 'create'} agent.`);
    });
  }

  return (
    <>
      <header className="page-header">
        <h1 className="page-title">{isEdit ? 'Edit Agent' : 'New Agent'}</h1>
      </header>

      <div className="card form-card">
        {loading && isEdit ? (
          <p className="loading-text">Loading...</p>
        ) : (
          <form onSubmit={onSubmit}>
            <div className="form-group">
              <label className="form-label" htmlFor="name">Name</label>
              <input id="name" type="text" className="form-control" value={form.name} onChange={(e) => updateField('name', e.target.value)} required placeholder="My Agent" />
            </div>

            {/* ── LLM Provider Selector ─────────────────────────── */}
            <div className="form-group">
              <label className="form-label" htmlFor="llm_provider_id">LLM Provider</label>
              <select id="llm_provider_id" className="form-control" value={form.llm_provider_id} onChange={(e) => onProviderChange(e.target.value)}>
                <option value="">-- Manual configuration --</option>
                {providers.map((p) => <option key={p.id} value={p.id}>{p.name}</option>)}
              </select>
              {useProvider && selectedProvider && (
                <small className="form-hint">
                  Using <strong>{selectedProvider.name}</strong> &mdash; {selectedProvider.base_url}
                  {selectedProvider.openai_compatible ? ' (OpenAI compatible)' : ''}
                </small>
              )}
              {!useProvider && (
                <small className="form-hint">Select a saved LLM Provider or configure manually below.</small>
              )}
            </div>

            {/* ── Inline LLM config (only when NO provider selected) ── */}
            {!useProvider && (
              <>
                <div className="form-group">
                  <label className="form-label" htmlFor="llm_address">LLM Host Address</label>
                  <input id="llm_address" type="url" className="form-control" value={form.llm_address} onChange={(e) => updateField('llm_address', e.target.value)} required placeholder="http://localhost:11434/v1" />
                  <small className="form-hint">Base URL of the LLM API (e.g. Ollama, vLLM, OpenAI).</small>
                </div>

                <div className="form-group toggle-group">
                  <label className="toggle-label">
                    <input type="checkbox" checked={form.openai_compatible} onChange={(e) => updateField('openai_compatible', e.target.checked)} />
                    <span>OpenAI-compatible API</span>
                  </label>
                </div>

                <div className="form-group">
                  <label className="form-label" htmlFor="llm_token">LLM API Token</label>
                  <input id="llm_token" type="password" className="form-control" value={form.llm_token} onChange={(e) => updateField('llm_token', e.target.value)} placeholder="sk-... (optional for local models)" />
                </div>
              </>
            )}

            {/* ── Model Selector (always shown) ──────────────────── */}
            <div className="form-group">
              <label className="form-label">LLM Model</label>
              <div className="model-selector-row">
                <select className="form-control model-select" value={form.llm_model_name} onChange={(e) => updateField('llm_model_name', e.target.value)} disabled={modelsLoading}>
                  <option value="">-- Select a model --</option>
                  {availableModels.map((m) => <option key={m.id} value={m.id}>{m.id}</option>)}
                </select>
                <button type="button" className="btn btn-secondary fetch-btn" onClick={() => fetchModels()} disabled={modelsLoading || (!form.llm_address && !useProvider)}>
                  {modelsLoading ? <span className="material-icons-outlined spin">sync</span> : <span className="material-icons-outlined">refresh</span>}
                  Fetch Models
                </button>
              </div>
              {modelsError && <small className="form-error">{modelsError}</small>}
              {!form.llm_model_name && availableModels.length === 0 && !modelsError && (
                <small className="form-hint">Click &quot;Fetch Models&quot; to load available models{useProvider ? ' from the provider' : ' after entering the LLM address'}.</small>
              )}
            </div>

            <div className="form-group">
              <label className="form-label" htmlFor="system_prompt">System Prompt</label>
              <textarea id="system_prompt" className="form-control" value={form.system_prompt} onChange={(e) => updateField('system_prompt', e.target.value)} rows={6} placeholder="You are a helpful assistant..." />
            </div>

            <div className="form-group">
              <label className="form-label" htmlFor="description">Description</label>
              <textarea id="description" className="form-control" value={form.description} onChange={(e) => updateField('description', e.target.value)} rows={3} placeholder="What does this agent do?" />
            </div>

            {/* ── LLM Parameters ─────────────────────────────────── */}
            <h3 style={{ margin: '1.5rem 0 0.25rem', fontSize: 15 }}>LLM Parameters</h3>
            <small className="form-hint" style={{ display: 'block', marginBottom: '1rem' }}>
              {useProvider
                ? `Override provider defaults or leave empty to use "${selectedProvider?.name}" defaults (shown in gray).`
                : 'Configure LLM generation parameters for this agent.'}
            </small>

            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '1rem' }}>
              <div className="form-group">
                <label className="form-label" htmlFor="temperature">Temperature</label>
                <input id="temperature" type="number" className="form-control" value={form.temperature ?? ''} onChange={(e) => updateField('temperature', e.target.value ? Number(e.target.value) : undefined)} min={0} max={2} step="any" placeholder={useProvider ? String(selectedProvider?.default_temperature ?? 0) : '0'} />
              </div>
              <div className="form-group">
                <label className="form-label" htmlFor="top_p">Top P</label>
                <input id="top_p" type="number" className="form-control" value={form.top_p ?? ''} onChange={(e) => updateField('top_p', e.target.value ? Number(e.target.value) : undefined)} min={0} max={1} step="any" placeholder={useProvider ? String(selectedProvider?.default_top_p ?? 1) : '1'} />
              </div>
              <div className="form-group">
                <label className="form-label" htmlFor="max_tokens">Max Tokens</label>
                <input id="max_tokens" type="number" className="form-control" value={form.max_tokens ?? ''} onChange={(e) => updateField('max_tokens', e.target.value ? Number(e.target.value) : undefined)} min={0} placeholder={useProvider ? String(selectedProvider?.default_max_tokens ?? 0) : '0 (model default)'} />
              </div>
              <div className="form-group">
                <label className="form-label" htmlFor="frequency_penalty">Frequency Penalty</label>
                <input id="frequency_penalty" type="number" className="form-control" value={form.frequency_penalty ?? ''} onChange={(e) => updateField('frequency_penalty', e.target.value ? Number(e.target.value) : undefined)} min={-2} max={2} step="any" placeholder={useProvider ? String(selectedProvider?.default_frequency_penalty ?? 0) : '0'} />
              </div>
              <div className="form-group">
                <label className="form-label" htmlFor="top_k">Top K</label>
                <input id="top_k" type="number" className="form-control" value={form.top_k ?? ''} onChange={(e) => updateField('top_k', e.target.value ? Number(e.target.value) : undefined)} min={0} placeholder={useProvider ? String(selectedProvider?.default_top_k ?? 0) : '0 (model default)'} />
              </div>
              <div className="form-group">
                <label className="form-label" htmlFor="repetition_penalty">Repetition Penalty</label>
                <input id="repetition_penalty" type="number" className="form-control" value={form.repetition_penalty ?? ''} onChange={(e) => updateField('repetition_penalty', e.target.value ? Number(e.target.value) : undefined)} min={0} step="any" placeholder={useProvider ? String(selectedProvider?.default_repetition_penalty ?? 0) : '0'} />
              </div>
              <div className="form-group">
                <label className="form-label" htmlFor="presence_penalty">Presence Penalty</label>
                <input id="presence_penalty" type="number" className="form-control" value={form.presence_penalty ?? ''} onChange={(e) => updateField('presence_penalty', e.target.value ? Number(e.target.value) : undefined)} min={-2} max={2} step="any" placeholder={useProvider ? String(selectedProvider?.default_presence_penalty ?? 0) : '0'} />
              </div>
              <div className="form-group">
                <label className="form-label" htmlFor="timeout_seconds">Timeout (seconds)</label>
                <input id="timeout_seconds" type="number" className="form-control" value={form.custom_timeout ? form.timeout_seconds : ''} onChange={(e) => { updateField('timeout_seconds', Number(e.target.value)); updateField('custom_timeout', true); }} min={1} max={3600} placeholder={useProvider ? String(selectedProvider?.timeout_seconds ?? 120) : '120'} />
              </div>
            </div>

            {errorMessage && <p className="auth-error">{errorMessage}</p>}

            <div className="form-actions">
              <button type="submit" className="btn btn-primary" disabled={loading}>{loading ? 'Saving...' : 'Save'}</button>
              <Link to="/agents" className="btn btn-secondary">Cancel</Link>
            </div>
          </form>
        )}
      </div>
    </>
  );
}
