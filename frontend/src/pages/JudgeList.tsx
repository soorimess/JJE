import { useEffect, useState, useMemo } from 'react';
import { Link } from 'react-router-dom';
import { judgeService } from '../services/judge.service';
import { llmProviderService } from '../services/llmProvider.service';
import ConfirmDialog from '../components/ConfirmDialog';
import type { Judge } from '../types/judge';
import type { LLMProvider } from '../types/llmProvider';
import './JudgeList.css';

export default function JudgeList() {
  const [judges, setJudges] = useState<Judge[]>([]);
  const [providers, setProviders] = useState<LLMProvider[]>([]);
  const [showConfirm, setShowConfirm] = useState(false);
  const [deleteId, setDeleteId] = useState('');

  useEffect(() => {
    loadJudges();
    llmProviderService.getProviders().then((res) => setProviders(res.providers ?? [])).catch(() => {});
  }, []);

  const providerMap = useMemo(() => new Map(providers.map((p) => [p.id, p.name])), [providers]);

  const juryJudges = useMemo(() => judges.filter((j) => j.role === 'jury'), [judges]);
  const finalJudges = useMemo(() => judges.filter((j) => j.role === 'final'), [judges]);

  function loadJudges() {
    judgeService.getJudges().then((res) => setJudges(res.judges ?? [])).catch(() => setJudges([]));
  }

  function handleDelete(id: string) {
    setDeleteId(id);
    setShowConfirm(true);
  }

  function onConfirmDelete() {
    if (!deleteId) return;
    judgeService.deleteJudge(deleteId).then(() => { setShowConfirm(false); setDeleteId(''); loadJudges(); }).catch(() => { setShowConfirm(false); setDeleteId(''); });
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

  function getProviderName(judge: Judge) {
    if (judge.llm_provider_id && providerMap.has(judge.llm_provider_id)) {
      return providerMap.get(judge.llm_provider_id)!;
    }
    return '—';
  }

  function renderTable(list: Judge[], emptyIcon: string, emptyText: string) {
    if (list.length > 0) {
      return (
        <table className="data-table judge-table">
          <thead>
            <tr><th>Name</th><th>LLM Provider</th><th>Model</th><th>Temp</th><th>Created</th><th>Actions</th></tr>
          </thead>
          <tbody>
            {list.map((judge) => (
              <tr key={judge.id}>
                <td>{judge.name}</td>
                <td>{getProviderName(judge)}</td>
                <td><code>{judge.llm_model || '—'}</code></td>
                <td>{judge.temperature}</td>
                <td>{formatDate(judge.created_at)}</td>
                <td className="actions-cell">
                  <Link to={`/judges/edit/${judge.id}`} className="btn btn-secondary btn-sm">
                    <span className="material-icons-outlined">edit</span> Edit
                  </Link>
                  <button type="button" className="btn btn-danger btn-sm" onClick={() => handleDelete(judge.id)}>
                    <span className="material-icons-outlined">delete</span> Delete
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      );
    }
    return (
      <div className="empty-state">
        <span className="material-icons-outlined empty-icon">{emptyIcon}</span>
        <p>{emptyText}</p>
      </div>
    );
  }

  return (
    <>
      <header className="page-header">
        <h1 className="page-title">Judges</h1>
        <Link to="/judges/new" className="btn btn-primary">
          <span className="material-icons-outlined">add</span> New Judge
        </Link>
      </header>

      <section className="judge-section">
        <h2 className="section-title-judges">
          <span className="material-icons-outlined">groups</span>
          Jury Judges
          <span className="badge badge-info">{juryJudges.length}</span>
        </h2>
        <div className="card">
          {renderTable(juryJudges, 'groups', 'No jury judges yet. Click New Judge above to add one.')}
        </div>
      </section>

      <section className="judge-section">
        <h2 className="section-title-judges">
          <span className="material-icons-outlined">gavel</span>
          Final Judge
          <span className="badge badge-warning">{finalJudges.length}</span>
        </h2>
        <div className="card">
          {renderTable(finalJudges, 'gavel', 'No final judge yet. Add one to make the final ruling on evaluations.')}
        </div>
      </section>

      <ConfirmDialog
        title="Delete Judge"
        message="Are you sure you want to delete this judge?"
        visible={showConfirm}
        onConfirm={onConfirmDelete}
        onCancel={() => { setShowConfirm(false); setDeleteId(''); }}
      />
    </>
  );
}
