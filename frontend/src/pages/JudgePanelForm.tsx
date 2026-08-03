import { useEffect, useState, type FormEvent } from 'react';
import { useNavigate, useParams, Link } from 'react-router-dom';
import { judgePanelService } from '../services/judgePanel.service';
import { judgeService } from '../services/judge.service';
import type { JudgePanelFormData } from '../types/judgePanel';
import type { Judge } from '../types/judge';

export default function JudgePanelForm() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const isEdit = !!id;

  const [form, setForm] = useState<JudgePanelFormData>({ name: '', final_judge_id: '', jury_judge_ids: [] });
  const [allJudges, setAllJudges] = useState<Judge[]>([]);
  const [loading, setLoading] = useState(false);
  const [errorMessage, setErrorMessage] = useState('');

  useEffect(() => {
    setLoading(true);
    const promises: Promise<void>[] = [
      judgeService.getJudges().then((res) => setAllJudges(res.judges ?? [])),
    ];
    if (id) {
      promises.push(
        judgePanelService.getPanel(id).then((p) => {
          setForm({
            name: p.name,
            final_judge_id: p.final_judge_id,
            jury_judge_ids: (p.jury_members ?? []).map((m) => m.judge_id),
          });
        })
      );
    }
    Promise.all(promises).then(() => setLoading(false)).catch(() => setLoading(false));
  }, [id]);

  const juryJudges = allJudges.filter((j) => j.role === 'jury');
  const finalJudges = allJudges.filter((j) => j.role === 'final');

  function toggleJury(judgeId: string) {
    setForm((prev) => ({
      ...prev,
      jury_judge_ids: prev.jury_judge_ids.includes(judgeId)
        ? prev.jury_judge_ids.filter((id) => id !== judgeId)
        : [...prev.jury_judge_ids, judgeId],
    }));
  }

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    if (form.jury_judge_ids.length === 0) { setErrorMessage('Select at least one jury member.'); return; }
    if (!form.final_judge_id) { setErrorMessage('Select a final judge.'); return; }
    setLoading(true);
    setErrorMessage('');
    const promise = isEdit
      ? judgePanelService.updatePanel(id!, form)
      : judgePanelService.createPanel(form);
    promise.then(() => navigate('/judge-panels')).catch((err) => {
      setLoading(false);
      setErrorMessage(err?.response?.data?.error ?? `Failed to ${isEdit ? 'update' : 'create'} panel.`);
    });
  }

  return (
    <>
      <header className="page-header">
        <h1 className="page-title">{isEdit ? 'Edit Judge Panel' : 'New Judge Panel'}</h1>
      </header>

      <div className="card form-card">
        {loading && isEdit ? (
          <p className="loading-text">Loading...</p>
        ) : (
          <form onSubmit={onSubmit}>
            <div className="form-group">
              <label className="form-label" htmlFor="name">Panel Name</label>
              <input id="name" type="text" className="form-control" value={form.name} onChange={(e) => setForm((prev) => ({ ...prev, name: e.target.value }))} required placeholder="e.g. Strict Evaluation Panel" />
            </div>

            <div className="form-group">
              <label className="form-label">Jury Members</label>
              <small className="form-hint" style={{ display: 'block', marginBottom: '0.5rem' }}>Select one or more jury judges who will vote on each expected info item.</small>
              {juryJudges.length === 0 ? (
                <p style={{ color: 'var(--text-secondary)' }}>No jury judges found. <Link to="/judges/new">Create one first.</Link></p>
              ) : (
                <div style={{ display: 'flex', flexDirection: 'column', gap: '0.25rem' }}>
                  {juryJudges.map((j) => (
                    <label key={j.id} style={{ display: 'flex', alignItems: 'center', gap: '0.5rem', padding: '0.375rem 0.5rem', borderRadius: 6, background: form.jury_judge_ids.includes(j.id) ? 'var(--primary-bg)' : 'transparent', cursor: 'pointer' }}>
                      <input type="checkbox" checked={form.jury_judge_ids.includes(j.id)} onChange={() => toggleJury(j.id)} />
                      <span>{j.name}</span>
                      <span style={{ color: 'var(--text-secondary)', fontSize: 12 }}>({j.llm_model || 'no model'})</span>
                    </label>
                  ))}
                </div>
              )}
            </div>

            <div className="form-group">
              <label className="form-label" htmlFor="final_judge">Final Judge</label>
              <small className="form-hint" style={{ display: 'block', marginBottom: '0.5rem' }}>The final judge reviews all jury votes and makes the definitive ruling.</small>
              {finalJudges.length === 0 ? (
                <p style={{ color: 'var(--text-secondary)' }}>No final judges found. <Link to="/judges/new">Create one first.</Link></p>
              ) : (
                <select id="final_judge" className="form-control" value={form.final_judge_id} onChange={(e) => setForm((prev) => ({ ...prev, final_judge_id: e.target.value }))} required>
                  <option value="">-- Select a final judge --</option>
                  {finalJudges.map((j) => <option key={j.id} value={j.id}>{j.name}</option>)}
                </select>
              )}
            </div>

            {errorMessage && <p className="auth-error">{errorMessage}</p>}

            <div className="form-actions">
              <button type="submit" className="btn btn-primary" disabled={loading}>{loading ? 'Saving...' : 'Save'}</button>
              <Link to="/judge-panels" className="btn btn-secondary">Cancel</Link>
            </div>
          </form>
        )}
      </div>
    </>
  );
}
