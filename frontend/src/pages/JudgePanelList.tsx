import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { judgePanelService } from '../services/judgePanel.service';
import ConfirmDialog from '../components/ConfirmDialog';
import type { JudgePanel } from '../types/judgePanel';

export default function JudgePanelList() {
  const [panels, setPanels] = useState<JudgePanel[]>([]);
  const [loading, setLoading] = useState(true);
  const [deleteTarget, setDeleteTarget] = useState<JudgePanel | null>(null);

  useEffect(() => {
    judgePanelService.getPanels().then((res) => {
      setPanels(res.panels ?? []);
      setLoading(false);
    }).catch(() => setLoading(false));
  }, []);

  function handleDelete() {
    if (!deleteTarget) return;
    judgePanelService.deletePanel(deleteTarget.id).then(() => {
      setPanels((prev) => prev.filter((p) => p.id !== deleteTarget.id));
      setDeleteTarget(null);
    });
  }

  return (
    <>
      <header className="page-header">
        <h1 className="page-title">Judge Panels</h1>
        <Link to="/judge-panels/new" className="btn btn-primary">
          <span className="material-icons-outlined">add</span> New Panel
        </Link>
      </header>

      {loading ? (
        <p className="loading-text">Loading...</p>
      ) : panels.length === 0 ? (
        <div className="empty-state">
          <span className="material-icons-outlined empty-icon">groups</span>
          <p>No judge panels yet.</p>
          <Link to="/judge-panels/new" className="btn btn-primary">Create your first panel</Link>
        </div>
      ) : (
        <div className="table-container">
          <table className="data-table">
            <thead>
              <tr>
                <th>Name</th>
                <th>Final Judge</th>
                <th>Jury Members</th>
                <th>Actions</th>
              </tr>
            </thead>
            <tbody>
              {panels.map((p) => (
                <tr key={p.id}>
                  <td><Link to={`/judge-panels/edit/${p.id}`} className="row-link">{p.name}</Link></td>
                  <td>{p.final_judge_name}</td>
                  <td>{(p.jury_members ?? []).map((m) => m.judge_name).join(', ') || '—'}</td>
                  <td>
                    <div className="row-actions">
                      <Link to={`/judge-panels/edit/${p.id}`} className="icon-btn" title="Edit">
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
        title="Delete Panel"
        message={`Delete "${deleteTarget?.name}"? Evaluations using this panel will lose the reference.`}
        onConfirm={handleDelete}
        onCancel={() => setDeleteTarget(null)}
      />
    </>
  );
}
