import { useEffect, useState, type FormEvent } from 'react';
import { useNavigate, useParams, Link } from 'react-router-dom';
import { llmProviderService } from '../services/llmProvider.service';
import type { LLMProviderFormData } from '../types/llmProvider';

const defaultForm: LLMProviderFormData = {
  name: '',
  base_url: '',
  api_token: '',
  openai_compatible: true,
  timeout_seconds: 120,
  default_temperature: 0,
  default_top_p: 0,
  default_max_tokens: 0,
  default_frequency_penalty: 0,
  default_top_k: 0,
  default_repetition_penalty: 0,
  default_presence_penalty: 0,
};

export default function LLMProviderForm() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const isEdit = !!id;

  const [form, setForm] = useState<LLMProviderFormData>({ ...defaultForm });
  const [loading, setLoading] = useState(false);
  const [errorMessage, setErrorMessage] = useState('');

  useEffect(() => {
    if (id) {
      setLoading(true);
      llmProviderService.getProvider(id).then((p) => {
        setForm({
          name: p.name,
          base_url: p.base_url,
          api_token: p.api_token,
          openai_compatible: p.openai_compatible,
          timeout_seconds: p.timeout_seconds,
          default_temperature: p.default_temperature,
          default_top_p: p.default_top_p,
          default_max_tokens: p.default_max_tokens,
          default_frequency_penalty: p.default_frequency_penalty,
          default_top_k: p.default_top_k ?? 0,
          default_repetition_penalty: p.default_repetition_penalty ?? 0,
          default_presence_penalty: p.default_presence_penalty ?? 0,
        });
        setLoading(false);
      }).catch(() => setLoading(false));
    }
  }, [id]);

  function updateField<K extends keyof LLMProviderFormData>(key: K, value: LLMProviderFormData[K]) {
    setForm((prev) => ({ ...prev, [key]: value }));
  }

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    setLoading(true);
    setErrorMessage('');
    const promise = isEdit
      ? llmProviderService.updateProvider(id!, form)
      : llmProviderService.createProvider(form);
    promise.then(() => navigate('/llm-providers')).catch((err) => {
      setLoading(false);
      setErrorMessage(err?.response?.data?.error ?? `Failed to ${isEdit ? 'update' : 'create'} provider.`);
    });
  }

  return (
    <>
      <header className="page-header">
        <h1 className="page-title">{isEdit ? 'Edit LLM Provider' : 'New LLM Provider'}</h1>
      </header>

      <div className="card form-card">
        {loading && isEdit ? (
          <p className="loading-text">Loading...</p>
        ) : (
          <form onSubmit={onSubmit}>
            <div className="form-group">
              <label className="form-label" htmlFor="name">Name</label>
              <input id="name" type="text" className="form-control" value={form.name} onChange={(e) => updateField('name', e.target.value)} required placeholder="e.g. Production vLLM" />
            </div>

            <div className="form-group">
              <label className="form-label" htmlFor="base_url">Base URL</label>
              <input id="base_url" type="url" className="form-control" value={form.base_url} onChange={(e) => updateField('base_url', e.target.value)} required placeholder="http://localhost:11434/v1" />
            </div>

            <div className="form-group">
              <label className="form-label" htmlFor="api_token">API Token</label>
              <input id="api_token" type="password" className="form-control" value={form.api_token} onChange={(e) => updateField('api_token', e.target.value)} placeholder="sk-... (optional)" />
            </div>

            <div className="form-group toggle-group">
              <label className="toggle-label">
                <input type="checkbox" checked={form.openai_compatible} onChange={(e) => updateField('openai_compatible', e.target.checked)} />
                <span>OpenAI-compatible API</span>
              </label>
            </div>

            <div className="form-group">
              <label className="form-label" htmlFor="timeout_seconds">Timeout (seconds)</label>
              <input id="timeout_seconds" type="number" className="form-control" style={{ maxWidth: 160 }} value={form.timeout_seconds} onChange={(e) => updateField('timeout_seconds', Number(e.target.value))} min={1} max={3600} />
            </div>

            <h3 style={{ margin: '1.5rem 0 0.75rem' }}>Default LLM Parameters</h3>
            <small className="form-hint" style={{ display: 'block', marginBottom: '1rem' }}>
              These defaults apply to all agents/judges using this provider unless overridden individually.
            </small>

            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '1rem' }}>
              <div className="form-group">
                <label className="form-label" htmlFor="default_temperature">Temperature</label>
                <input id="default_temperature" type="number" className="form-control" value={form.default_temperature} onChange={(e) => updateField('default_temperature', Number(e.target.value))} min={0} max={2} step="any" />
              </div>

              <div className="form-group">
                <label className="form-label" htmlFor="default_top_p">Top P</label>
                <input id="default_top_p" type="number" className="form-control" value={form.default_top_p} onChange={(e) => updateField('default_top_p', Number(e.target.value))} min={0} max={1} step="any" />
              </div>

              <div className="form-group">
                <label className="form-label" htmlFor="default_max_tokens">Max Tokens</label>
                <input id="default_max_tokens" type="number" className="form-control" value={form.default_max_tokens} onChange={(e) => updateField('default_max_tokens', Number(e.target.value))} min={0} />
                <small className="form-hint">0 = model default</small>
              </div>

              <div className="form-group">
                <label className="form-label" htmlFor="default_frequency_penalty">Frequency Penalty</label>
                <input id="default_frequency_penalty" type="number" className="form-control" value={form.default_frequency_penalty} onChange={(e) => updateField('default_frequency_penalty', Number(e.target.value))} min={-2} max={2} step="any" />
              </div>

              <div className="form-group">
                <label className="form-label" htmlFor="default_top_k">Top K</label>
                <input id="default_top_k" type="number" className="form-control" value={form.default_top_k} onChange={(e) => updateField('default_top_k', Number(e.target.value))} min={0} />
                <small className="form-hint">0 = model default</small>
              </div>

              <div className="form-group">
                <label className="form-label" htmlFor="default_repetition_penalty">Repetition Penalty</label>
                <input id="default_repetition_penalty" type="number" className="form-control" value={form.default_repetition_penalty} onChange={(e) => updateField('default_repetition_penalty', Number(e.target.value))} min={0} step="any" />
                <small className="form-hint">0 = model default</small>
              </div>

              <div className="form-group">
                <label className="form-label" htmlFor="default_presence_penalty">Presence Penalty</label>
                <input id="default_presence_penalty" type="number" className="form-control" value={form.default_presence_penalty} onChange={(e) => updateField('default_presence_penalty', Number(e.target.value))} min={-2} max={2} step="any" />
              </div>
            </div>

            {errorMessage && <p className="auth-error">{errorMessage}</p>}

            <div className="form-actions">
              <button type="submit" className="btn btn-primary" disabled={loading}>{loading ? 'Saving...' : 'Save'}</button>
              <Link to="/llm-providers" className="btn btn-secondary">Cancel</Link>
            </div>
          </form>
        )}
      </div>
    </>
  );
}
