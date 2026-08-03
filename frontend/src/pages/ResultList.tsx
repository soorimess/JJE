import { useEffect, useState, useMemo } from 'react';
import { Link } from 'react-router-dom';
import { resultService } from '../services/result.service';
import { evaluationService } from '../services/evaluation.service';
import { agentService } from '../services/agent.service';
import { judgePanelService } from '../services/judgePanel.service';
import type { Evaluation } from '../types/evaluation';
import type { JudgePanel } from '../types/judgePanel';
import './ResultList.css';

interface ResultRow {
  evalId: string;
  evalType: string;
  agentLabel: string;
  panelName: string;
  score: number | null;
  completedAt: string;
  completedAtMs: number;
}

export default function ResultList() {
  const [allRows, setAllRows] = useState<ResultRow[]>([]);
  const [loading, setLoading] = useState(false);
  const [filterType, setFilterType] = useState('');
  const [filterAgent, setFilterAgent] = useState('');
  const [sortDir, setSortDir] = useState<'asc' | 'desc'>('desc');

  useEffect(() => {
    setLoading(true);
    Promise.all([
      evaluationService.getEvaluations(),
      agentService.getAgents(),
      agentService.getChains(),
      judgePanelService.getPanels(),
    ]).then(([evals, agents, chains, panels]) => {
      const agentMap: Record<string, string> = {};
      const chainMap: Record<string, string> = {};
      const panelMap: Record<string, string> = {};
      for (const a of agents.agents ?? []) agentMap[a.id] = a.name;
      for (const c of chains.chains ?? []) chainMap[c.id] = c.name;
      for (const p of (panels.panels ?? []) as JudgePanel[]) panelMap[p.id] = p.name;

      const completedEvals = (evals.evaluations ?? []).filter(
        (e) => e.status === 'completed' || e.status === 'failed',
      );

      const rows: ResultRow[] = completedEvals.map((e) => {
        let agentLabel = '';
        if (e.eval_type === 'chain' && e.chain_id) {
          agentLabel = chainMap[e.chain_id] || truncateId(e.chain_id);
        } else if (e.agent_id) {
          agentLabel = agentMap[e.agent_id] || truncateId(e.agent_id);
        }
        const completedAt = e.completed_at ?? e.updated_at ?? '';
        const completedAtMs = completedAt ? new Date(completedAt).getTime() : 0;
        return {
          evalId: e.id,
          evalType: e.eval_type,
          agentLabel,
          panelName: (e.judge_panel_id && panelMap[e.judge_panel_id]) || '',
          score: null,
          completedAt,
          completedAtMs: isNaN(completedAtMs) ? 0 : completedAtMs,
        };
      });

      setAllRows(rows);
      setLoading(false);

      for (const e of completedEvals) {
        loadScore(e, rows);
      }
    }).catch(() => {
      setAllRows([]);
      setLoading(false);
    });
  }, []);

  function loadScore(e: Evaluation, rows: ResultRow[]) {
    resultService.getResultsByEvaluation(e.id).then((res) => {
      const results = res.results ?? [];
      if (results.length > 0) {
        const avg = results.reduce(
          (sum, r) => sum + (r.max_possible_score ? r.total_score / r.max_possible_score : 0),
          0,
        ) / results.length;
        setAllRows((prev) =>
          prev.map((r) => (r.evalId === e.id ? { ...r, score: Math.round(avg * 100) } : r)),
        );
      }
    }).catch(() => {});
  }

  const uniqueTypes = useMemo(() => [...new Set(allRows.map((r) => r.evalType))].sort(), [allRows]);
  const uniqueAgents = useMemo(() => [...new Set(allRows.map((r) => r.agentLabel).filter(Boolean))].sort(), [allRows]);

  const filteredRows = useMemo(() => {
    let rows = [...allRows];
    if (filterType) rows = rows.filter((r) => r.evalType === filterType);
    if (filterAgent) rows = rows.filter((r) => r.agentLabel === filterAgent);
    rows.sort((a, b) => sortDir === 'desc' ? b.completedAtMs - a.completedAtMs : a.completedAtMs - b.completedAtMs);
    return rows;
  }, [allRows, filterType, filterAgent, sortDir]);

  function truncateId(id: string) {
    return id ? id.substring(0, 8) : '';
  }

  function formatDate(iso: string) {
    if (!iso) return '—';
    const d = new Date(iso);
    if (isNaN(d.getTime())) return '—';
    return d.toLocaleDateString() + ' ' + d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
  }

  function getScoreDisplay(score: number | null) {
    return score != null ? `${score}%` : '...';
  }

  return (
    <>
      <header className="page-header">
        <h1 className="page-title">Results</h1>
      </header>

      <div className="card">
        {loading ? (
          <p className="loading-text">Loading...</p>
        ) : filteredRows.length > 0 ? (
          <table className="data-table result-table">
            <thead>
              <tr>
                <th>ID</th>
                <th>
                  <div className="th-filter">
                    <span>Type</span>
                    <select className="col-filter" value={filterType} onChange={(e) => setFilterType(e.target.value)}>
                      <option value="">All</option>
                      {uniqueTypes.map((t) => <option key={t} value={t}>{t}</option>)}
                    </select>
                  </div>
                </th>
                <th>
                  <div className="th-filter">
                    <span>Agents</span>
                    <select className="col-filter" value={filterAgent} onChange={(e) => setFilterAgent(e.target.value)}>
                      <option value="">All</option>
                      {uniqueAgents.map((a) => <option key={a} value={a}>{a}</option>)}
                    </select>
                  </div>
                </th>
                <th>Judge Panel</th>
                <th>Score</th>
                <th className="sortable-th" onClick={() => setSortDir((d) => d === 'desc' ? 'asc' : 'desc')}>
                  <span className="sort-inner">
                    <span>Date</span>
                    <span className="material-icons-outlined sort-icon">
                      {sortDir === 'desc' ? 'arrow_downward' : 'arrow_upward'}
                    </span>
                  </span>
                </th>
                <th>Actions</th>
              </tr>
            </thead>
            <tbody>
              {filteredRows.map((row) => (
                <tr key={row.evalId}>
                  <td><code>{truncateId(row.evalId)}</code></td>
                  <td>{row.evalType}</td>
                  <td>{row.agentLabel || '—'}</td>
                  <td>{row.panelName || '—'}</td>
                  <td>{getScoreDisplay(row.score)}</td>
                  <td>{formatDate(row.completedAt)}</td>
                  <td className="actions-cell">
                    <Link to={`/results/${row.evalId}`} className="view-link">
                      <span className="material-icons-outlined">visibility</span> View
                    </Link>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        ) : (
          <div className="empty-state">
            <span className="material-icons-outlined empty-icon">analytics</span>
            <p>No results yet. Run an evaluation first to see results here.</p>
          </div>
        )}
      </div>
    </>
  );
}
