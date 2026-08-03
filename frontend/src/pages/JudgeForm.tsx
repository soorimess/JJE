import { useEffect, useState, type FormEvent } from 'react';
import { useNavigate, useParams, Link } from 'react-router-dom';
import { judgeService } from '../services/judge.service';
import { llmProviderService } from '../services/llmProvider.service';
import type { JudgeFormData } from '../types/judge';
import type { LLMModel } from '../types/agent';
import type { LLMProvider } from '../types/llmProvider';

const defaultForm: JudgeFormData = {
  name: '',
  role: 'jury',
  llm_endpoint: '',
  llm_model: '',
  llm_token: '',
  openai_compatible: true,
  system_prompt: '',
  temperature: 0,
  timeout_seconds: 120,
  custom_timeout: false,
  llm_provider_id: '',
};

export default function JudgeForm() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const isEdit = !!id;

  const [form, setForm] = useState<JudgeFormData>({ ...defaultForm });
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
      judgeService.getJudge(id).then((judge) => {
        const ts = judge.timeout_seconds ?? 120;
        setForm({
          name: judge.name ?? '',
          role: judge.role ?? 'jury',
          llm_endpoint: judge.llm_endpoint ?? '',
          llm_model: judge.llm_model ?? '',
          llm_token: judge.llm_token ?? '',
          openai_compatible: judge.openai_compatible ?? true,
          system_prompt: judge.system_prompt ?? '',
          temperature: judge.temperature ?? 0,
          timeout_seconds: ts,
          custom_timeout: ts !== 120,
          llm_provider_id: judge.llm_provider_id ?? '',
          top_p: judge.top_p || undefined,
          max_tokens: judge.max_tokens || undefined,
          frequency_penalty: judge.frequency_penalty || undefined,
          top_k: judge.top_k || undefined,
          repetition_penalty: judge.repetition_penalty || undefined,
          presence_penalty: judge.presence_penalty || undefined,
        });
        setLoading(false);
        if (judge.llm_endpoint) fetchModels(judge.llm_endpoint, judge.llm_token ?? '');
      }).catch(() => setLoading(false));
    }
  }, [id]);

  function updateField<K extends keyof JudgeFormData>(key: K, value: JudgeFormData[K]) {
    setForm((prev) => ({ ...prev, [key]: value }));
  }

  function resolveAddress() {
    if (useProvider && selectedProvider) return selectedProvider.base_url;
    return form.llm_endpoint;
  }

  function resolveToken() {
    if (useProvider && selectedProvider) return selectedProvider.api_token;
    return form.llm_token;
  }

  function fetchModels(endpoint?: string, token?: string) {
    const ep = endpoint ?? resolveAddress();
    const tok = token ?? resolveToken();
    if (!ep) { setModelsError('Enter the LLM endpoint first or select a provider.'); return; }
    setModelsLoading(true);
    setModelsError('');
    judgeService.fetchLLMModels(ep, tok).then((res) => {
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
    const promise = isEdit ? judgeService.updateJudge(id!, data) : judgeService.createJudge(data);
    promise.then(() => navigate('/judges')).catch((err) => {
      setLoading(false);
      setErrorMessage(err?.response?.data?.error ?? `Failed to ${isEdit ? 'update' : 'create'} judge.`);
    });
  }

  return (
    <>
      <header className="page-header">
        <h1 className="page-title">{isEdit ? 'Edit Judge' : 'New Judge'}</h1>
      </header>

      <div className="card form-card">
        {loading && isEdit ? (
          <p className="loading-text">Loading...</p>
        ) : (
          <form onSubmit={onSubmit}>
            <div className="form-group">
              <label className="form-label" htmlFor="name">Name</label>
              <input id="name" type="text" className="form-control" value={form.name} onChange={(e) => updateField('name', e.target.value)} required placeholder="e.g. Strict Evaluator" />
            </div>

            <div className="form-group">
              <label className="form-label" htmlFor="role">Role</label>
              <select id="role" className="form-control" value={form.role} onChange={(e) => updateField('role', e.target.value as 'jury' | 'final')} required>
                <option value="jury">Jury — votes on each expected info item</option>
                <option value="final">Final — makes the final ruling based on jury votes</option>
              </select>
              <small className="form-hint">
                {form.role === 'jury'
                  ? 'Jury judges evaluate the agent\'s response independently and cast a vote.'
                  : 'The final judge reviews all jury votes and makes the definitive pass/fail decision.'}
              </small>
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
                  <label className="form-label" htmlFor="llm_endpoint">LLM Host Address</label>
                  <input id="llm_endpoint" type="url" className="form-control" value={form.llm_endpoint} onChange={(e) => updateField('llm_endpoint', e.target.value)} required placeholder="http://localhost:11434/v1" />
                  <small className="form-hint">Base URL of the LLM API.</small>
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
                <select className="form-control model-select" value={form.llm_model} onChange={(e) => updateField('llm_model', e.target.value)} disabled={modelsLoading}>
                  <option value="">-- Select a model --</option>
                  {availableModels.map((m) => <option key={m.id} value={m.id}>{m.id}</option>)}
                </select>
                <button type="button" className="btn btn-secondary fetch-btn" onClick={() => fetchModels()} disabled={modelsLoading || (!form.llm_endpoint && !useProvider)}>
                  {modelsLoading ? <span className="material-icons-outlined spin">sync</span> : <span className="material-icons-outlined">refresh</span>}
                  Fetch Models
                </button>
              </div>
              {modelsError && <small className="form-error">{modelsError}</small>}
              {!form.llm_model && availableModels.length === 0 && !modelsError && (
                <small className="form-hint">Click &quot;Fetch Models&quot; to load available models{useProvider ? ' from the provider' : ' after entering the LLM address'}.</small>
              )}
            </div>

            <div className="form-group">
              <label className="form-label" htmlFor="system_prompt">System Prompt (optional)</label>
              <textarea id="system_prompt" className="form-control" value={form.system_prompt} onChange={(e) => updateField('system_prompt', e.target.value)} rows={6} placeholder="Leave empty to use the default judge prompt. Override to customize evaluation criteria." />
              <small className="form-hint">
                {form.role === 'jury'
                  ? 'Default: evaluates if the agent\'s response contains the expected information and returns a vote.'
                  : 'Default: reviews all jury votes and makes a final pass/fail decision.'}
              </small>
            </div>

            {/* ── LLM Parameters ─────────────────────────────────── */}
            <h3 style={{ margin: '1.5rem 0 0.25rem', fontSize: 15 }}>LLM Parameters</h3>
            <small className="form-hint" style={{ display: 'block', marginBottom: '1rem' }}>
              {useProvider
                ? `Override provider defaults or leave empty to use "${selectedProvider?.name}" defaults (shown in gray).`
                : 'Configure LLM generation parameters for this judge.'}
            </small>

            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '1rem' }}>
              <div className="form-group">
                <label className="form-label" htmlFor="temperature">Temperature</label>
                <input id="temperature" type="number" className="form-control" value={form.temperature ?? ''} onChange={(e) => updateField('temperature', e.target.value ? Number(e.target.value) : 0)} min={0} max={2} step="any" placeholder={useProvider ? String(selectedProvider?.default_temperature ?? 0) : '0'} />
                <small className="form-hint">0 = deterministic. Recommended: 0 for judges.</small>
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
              <Link to="/judges" className="btn btn-secondary">Cancel</Link>
            </div>
          </form>
        )}
      </div>
    </>
  );
}
