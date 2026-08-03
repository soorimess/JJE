import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { evaluationService } from '../services/evaluation.service';
import { judgePanelService } from '../services/judgePanel.service';
import type { Evaluation } from '../types/evaluation';
import type { JudgePanel } from '../types/judgePanel';
import './EvalList.css';

export default function EvalList() {
  const [evaluations, setEvaluations] = useState<Evaluation[]>([]);
  const [panels, setPanels] = useState<JudgePanel[]>([]);

  useEffect(() => {
    evaluationService.getEvaluations().then((res) => setEvaluations(res.evaluations ?? [])).catch(() => setEvaluations([]));
    judgePanelService.getPanels().then((res) => setPanels(res.panels ?? [])).catch(() => {});
  }, []);

  const panelMap = new Map(panels.map((p) => [p.id, p.name]));

  function truncateId(id: string) {
    return id ? id.substring(0, 8) : '';
  }

  function formatDate(date: string) {
    if (!date) return '';
    const d = new Date(date);
    if (isNaN(d.getTime())) return '';
    return d.toLocaleDateString() + ' ' + d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
  }

  function getDuration(ev: Evaluation) {
    if (!ev.completed_at || !ev.created_at) return '—';
    const start = new Date(ev.created_at).getTime();
    const end = new Date(ev.completed_at).getTime();
    if (isNaN(start) || isNaN(end)) return '—';
    const diffMs = end - start;
    if (diffMs < 0) return '—';
    const secs = Math.floor(diffMs / 1000);
    if (secs < 60) return `${secs}s`;
    const mins = Math.floor(secs / 60);
    const remSecs = secs % 60;
    if (mins < 60) return `${mins}m ${remSecs}s`;
    const hours = Math.floor(mins / 60);
    const remMins = mins % 60;
    return `${hours}h ${remMins}m`;
  }

  function getStatusClass(status: string) {
    const map: Record<string, string> = {
      pending: 'badge-pending',
      running: 'badge-running',
      completed: 'badge-completed',
      failed: 'badge-failed',
    };
    return map[status] ?? 'badge-pending';
  }

  function getPanelName(ev: Evaluation) {
    if (ev.judge_panel_id && panelMap.has(ev.judge_panel_id)) {
      return panelMap.get(ev.judge_panel_id)!;
    }
    return '';
  }

  return (
    <>
      <header className="page-header">
        <h1 className="page-title">Evaluations</h1>
        <Link to="/evaluations/new" className="btn btn-primary">
          <span className="material-icons-outlined">add</span> New Evaluation
        </Link>
      </header>

      <div className="card">
        {evaluations.length > 0 ? (
          <table className="data-table eval-table">
            <thead>
              <tr>
                <th>ID</th>
                <th>Type</th>
                <th>Judge Panel</th>
                <th>Status</th>
                <th>Created</th>
                <th>Duration</th>
                <th>Actions</th>
              </tr>
            </thead>
            <tbody>
              {evaluations.map((ev) => (
                <tr key={ev.id}>
                  <td><code>{truncateId(ev.id)}</code></td>
                  <td>{ev.eval_type}</td>
                  <td>{getPanelName(ev) || '—'}</td>
                  <td><span className={`badge ${getStatusClass(ev.status)}`}>{ev.status}</span></td>
                  <td>{formatDate(ev.created_at)}</td>
                  <td>{getDuration(ev)}</td>
                  <td className="actions-cell">
                    <Link to={`/results/${ev.id}`} className="view-link">
                      <span className="material-icons-outlined">visibility</span> View Results
                    </Link>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        ) : (
          <div className="empty-state">
            <span className="material-icons-outlined empty-icon">science</span>
            <p>No evaluations yet. Click <strong>New Evaluation</strong> above to get started.</p>
          </div>
        )}
      </div>
    </>
  );
}
