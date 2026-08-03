import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { llmProviderService } from '../services/llmProvider.service';
import ConfirmDialog from '../components/ConfirmDialog';
import type { LLMProvider } from '../types/llmProvider';

export default function LLMProviderList() {
  const [providers, setProviders] = useState<LLMProvider[]>([]);
  const [loading, setLoading] = useState(true);
  const [deleteTarget, setDeleteTarget] = useState<LLMProvider | null>(null);

  useEffect(() => {
    llmProviderService.getProviders().then((res) => {
      setProviders(res.providers ?? []);
      setLoading(false);
    }).catch(() => setLoading(false));
  }, []);

  function handleDelete() {
    if (!deleteTarget) return;
    llmProviderService.deleteProvider(deleteTarget.id).then(() => {
      setProviders((prev) => prev.filter((p) => p.id !== deleteTarget.id));
      setDeleteTarget(null);
    });
  }

  return (
    <>
      <header className="page-header">
        <h1 className="page-title">LLM Providers</h1>
        <Link to="/llm-providers/new" className="btn btn-primary">
          <span className="material-icons-outlined">add</span> New Provider
        </Link>
      </header>

      {loading ? (
        <p className="loading-text">Loading...</p>
      ) : providers.length === 0 ? (
        <div className="empty-state">
          <span className="material-icons-outlined empty-icon">hub</span>
          <p>No LLM providers yet.</p>
          <Link to="/llm-providers/new" className="btn btn-primary">Create your first provider</Link>
        </div>
      ) : (
        <div className="table-container">
          <table className="data-table">
            <thead>
              <tr>
                <th>Name</th>
                <th>Base URL</th>
                <th>OpenAI Compatible</th>
                <th>Timeout</th>
                <th>Actions</th>
              </tr>
            </thead>
            <tbody>
              {providers.map((p) => (
                <tr key={p.id}>
                  <td><Link to={`/llm-providers/edit/${p.id}`} className="row-link">{p.name}</Link></td>
                  <td className="monospace">{p.base_url}</td>
                  <td>{p.openai_compatible ? 'Yes' : 'No'}</td>
                  <td>{p.timeout_seconds}s</td>
                  <td>
                    <div className="row-actions">
                      <Link to={`/llm-providers/edit/${p.id}`} className="icon-btn" title="Edit">
                        <span className="material-icons-outlined">edit</span>
                      </Link>
                      <button className="icon-btn danger" title="Delete" onClick={() => setDeleteTarget(p)}>
                        <span className="material-icons-outlined">delete</span>
                      </button>
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      <ConfirmDialog
        visible={!!deleteTarget}
        title="Delete Provider"
        message={`Delete "${deleteTarget?.name}"? Agents and judges using this provider will lose the reference.`}
        onConfirm={handleDelete}
        onCancel={() => setDeleteTarget(null)}
      />
    </>
  );
}
