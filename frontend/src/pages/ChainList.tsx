import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { agentService } from '../services/agent.service';
import ConfirmDialog from '../components/ConfirmDialog';
import type { Chain } from '../types/agent';
import './ChainList.css';

export default function ChainList() {
  const [chains, setChains] = useState<Chain[]>([]);
  const [showConfirm, setShowConfirm] = useState(false);
  const [deleteId, setDeleteId] = useState('');

  useEffect(() => { loadChains(); }, []);

  function loadChains() {
    agentService.getChains().then((res) => setChains(res.chains ?? [])).catch(() => setChains([]));
  }

  function handleDelete(id: string) {
    setDeleteId(id);
    setShowConfirm(true);
  }

  function onConfirmDelete() {
    if (!deleteId) return;
    agentService.deleteChain(deleteId).then(() => { setShowConfirm(false); setDeleteId(''); loadChains(); }).catch(() => { setShowConfirm(false); setDeleteId(''); });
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

  return (
    <>
      <header className="page-header">
        <h1 className="page-title">Chains</h1>
        <Link to="/chains/new" className="btn btn-primary">
          <span className="material-icons-outlined">add</span> New Chain
        </Link>
      </header>

      <div className="card">
        {chains.length > 0 ? (
          <table className="data-table chain-table">
            <thead>
              <tr>
                <th>Name</th>
                <th>Agents Count</th>
                <th>Description</th>
                <th>Created</th>
                <th>Actions</th>
              </tr>
            </thead>
            <tbody>
              {chains.map((chain) => (
                <tr key={chain.id}>
                  <td>{chain.name}</td>
                  <td>{chain.agents?.length ?? 0}</td>
                  <td>{truncate(chain.description, 60)}</td>
                  <td>{formatDate(chain.created_at)}</td>
                  <td className="actions-cell">
                    <Link to={`/chains/edit/${chain.id}`} className="btn btn-secondary btn-sm">
                      <span className="material-icons-outlined">edit</span> Edit
                    </Link>
                    <button type="button" className="btn btn-danger btn-sm" onClick={() => handleDelete(chain.id)}>
                      <span className="material-icons-outlined">delete</span> Delete
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        ) : (
          <div className="empty-state">
            <span className="material-icons-outlined empty-icon">link</span>
            <p>No chains yet. Click <strong>New Chain</strong> above to get started.</p>
          </div>
        )}
      </div>

      <ConfirmDialog
        title="Delete Chain"
        message="Are you sure you want to delete this chain?"
        visible={showConfirm}
        onConfirm={onConfirmDelete}
        onCancel={() => { setShowConfirm(false); setDeleteId(''); }}
      />
    </>
  );
}
