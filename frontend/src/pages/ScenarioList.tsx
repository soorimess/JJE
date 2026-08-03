import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { scenarioService } from '../services/scenario.service';
import ConfirmDialog from '../components/ConfirmDialog';
import type { Scenario, ScenarioDetail, ScenarioQuestion, ScenarioExpectedInfo } from '../types/scenario';

export default function ScenarioList() {
  const [scenarios, setScenarios] = useState<Scenario[]>([]);
  const [loading, setLoading] = useState(true);
  const [deleteTarget, setDeleteTarget] = useState<Scenario | null>(null);
  const [expandedId, setExpandedId] = useState<string | null>(null);
  const [detail, setDetail] = useState<ScenarioDetail | null>(null);
  const [detailLoading, setDetailLoading] = useState(false);
  const [editingQuestion, setEditingQuestion] = useState<{ qIdx: number } | null>(null);
  const [editForm, setEditForm] = useState<ScenarioQuestion | null>(null);
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    scenarioService.getScenarios().then((res) => {
      setScenarios(res.scenarios ?? []);
      setLoading(false);
    }).catch(() => setLoading(false));
  }, []);

  function toggleExpand(s: Scenario) {
    if (expandedId === s.id) {
      setExpandedId(null);
      setDetail(null);
      return;
    }
    setExpandedId(s.id);
    setDetailLoading(true);
    scenarioService.getScenario(s.id).then((d) => {
      setDetail(d);
      setDetailLoading(false);
    }).catch(() => setDetailLoading(false));
  }

  function handleDelete() {
    if (!deleteTarget) return;
    scenarioService.deleteScenario(deleteTarget.id).then(() => {
      setScenarios((prev) => prev.filter((s) => s.id !== deleteTarget.id));
      if (expandedId === deleteTarget.id) { setExpandedId(null); setDetail(null); }
      setDeleteTarget(null);
    });
  }

  function startEditQuestion(qIdx: number) {
    if (!detail) return;
    setEditingQuestion({ qIdx });
    setEditForm({ ...detail.questions[qIdx], expected_info: detail.questions[qIdx].expected_info.map((ei) => ({ ...ei })) });
  }

  function buildAndSave(updatedQuestions: ScenarioQuestion[]) {
    if (!detail) return;
    setSaving(true);
    const scenarioJSON = updatedQuestions.map((q) => ({
      input: q.input,
      expected_info_with_score: q.expected_info.map((ei) => ({ info: ei.info, score: ei.score })),
    }));
    const raw = JSON.stringify(scenarioJSON);
    const encoder = new TextEncoder();
    const bytes = encoder.encode(raw);
    let binary = '';
    for (let i = 0; i < bytes.length; i++) {
      binary += String.fromCharCode(bytes[i]);
    }
    const base64 = btoa(binary);
    scenarioService.updateScenario(detail.id, detail.name, base64).then(() => {
      setDetail({ ...detail, questions: updatedQuestions });
      setEditingQuestion(null);
      setEditForm(null);
      setSaving(false);
    }).catch(() => setSaving(false));
  }

  function saveEditQuestion() {
    if (!detail || !editForm || editingQuestion === null) return;
    const updatedQuestions = [...detail.questions];
    updatedQuestions[editingQuestion.qIdx] = editForm;
    buildAndSave(updatedQuestions);
  }

  function addNewQuestion() {
    if (!detail) return;
    const newQ: ScenarioQuestion = { input: '', expected_info: [{ info: '', score: 10 }] };
    const updatedQuestions = [...detail.questions, newQ];
    setDetail({ ...detail, questions: updatedQuestions });
    setEditingQuestion({ qIdx: updatedQuestions.length - 1 });
    setEditForm({ ...newQ, expected_info: [{ info: '', score: 10 }] });
  }

  function removeQuestion(qIdx: number) {
    if (!detail) return;
    const updatedQuestions = detail.questions.filter((_, i) => i !== qIdx);
    buildAndSave(updatedQuestions);
  }

  function updateEditExpectedInfo(eiIdx: number, field: keyof ScenarioExpectedInfo, value: string | number) {
    if (!editForm) return;
    const updated = [...editForm.expected_info];
    updated[eiIdx] = { ...updated[eiIdx], [field]: value };
    setEditForm({ ...editForm, expected_info: updated });
  }

  function addEditExpectedInfo() {
    if (!editForm) return;
    setEditForm({ ...editForm, expected_info: [...editForm.expected_info, { info: '', score: 10 }] });
  }

  function removeEditExpectedInfo(eiIdx: number) {
    if (!editForm) return;
    setEditForm({ ...editForm, expected_info: editForm.expected_info.filter((_, i) => i !== eiIdx) });
  }

  return (
    <>
      <header className="page-header">
        <h1 className="page-title">Scenarios</h1>
        <Link to="/scenarios/new" className="btn btn-primary">
          <span className="material-icons-outlined">add</span> New Scenario
        </Link>
      </header>

      {loading ? (
        <p className="loading-text">Loading...</p>
      ) : scenarios.length === 0 ? (
        <div className="empty-state">
          <span className="material-icons-outlined empty-icon">description</span>
          <p>No scenarios yet.</p>
          <Link to="/scenarios/new" className="btn btn-primary">Create your first scenario</Link>
        </div>
      ) : (
        <div className="card">
          {scenarios.map((s) => (
            <div key={s.id} style={{ borderBottom: '1px solid var(--border)' }}>
              <div style={{ display: 'flex', alignItems: 'center', padding: '0.75rem 1rem', cursor: 'pointer', gap: '0.75rem' }} onClick={() => toggleExpand(s)}>
                <span className="material-icons-outlined" style={{ fontSize: 20, transition: 'transform 0.2s', transform: expandedId === s.id ? 'rotate(90deg)' : 'none' }}>chevron_right</span>
                <div style={{ flex: 1 }}>
                  <strong>{s.name}</strong>
                  <small style={{ display: 'block', color: 'var(--text-secondary)' }}>
                    Created: {new Date(s.created_at).toLocaleDateString()}
                  </small>
                </div>
                <div className="row-actions" onClick={(e) => e.stopPropagation()}>
                  <button className="icon-btn danger" title="Delete" onClick={() => setDeleteTarget(s)}>
                    <span className="material-icons-outlined">delete</span>
                  </button>
                </div>
              </div>

              {expandedId === s.id && (
                <div style={{ padding: '0 1rem 1rem 2.5rem' }}>
                  {detailLoading ? (
                    <p className="loading-text">Loading questions...</p>
                  ) : detail ? (
                    <>
                      {detail.questions?.length > 0 ? (
                        detail.questions.map((q, qIdx) => (
                          <div key={qIdx} style={{ marginBottom: '1rem', padding: '0.75rem', borderRadius: 8, background: 'var(--bg-tertiary)' }}>
                            {editingQuestion?.qIdx === qIdx && editForm ? (
                              <>
                                <label className="form-label">Question</label>
                                <textarea className="form-control" rows={2} value={editForm.input} onChange={(e) => setEditForm({ ...editForm, input: e.target.value })} style={{ marginBottom: '0.5rem' }} />
                                <label className="form-label">Expected Info</label>
                                {editForm.expected_info.map((ei, eiIdx) => (
                                  <div key={eiIdx} style={{ display: 'flex', gap: '0.5rem', marginBottom: '0.25rem', alignItems: 'center' }}>
                                    <input className="form-control" style={{ flex: 1 }} value={ei.info} onChange={(e) => updateEditExpectedInfo(eiIdx, 'info', e.target.value)} placeholder="Expected info description..." />
                                    <input className="form-control" style={{ width: 80 }} type="number" value={ei.score} onChange={(e) => updateEditExpectedInfo(eiIdx, 'score', Number(e.target.value))} min={0} />
                                    {editForm.expected_info.length > 1 && (
                                      <button type="button" className="icon-btn danger" title="Remove" onClick={() => removeEditExpectedInfo(eiIdx)}>
                                        <span className="material-icons-outlined" style={{ fontSize: 16 }}>remove_circle_outline</span>
                                      </button>
                                    )}
                                  </div>
                                ))}
                                <button type="button" style={{ display: 'inline-flex', alignItems: 'center', gap: 4, border: 'none', background: 'transparent', color: 'var(--primary)', cursor: 'pointer', fontSize: '0.8rem', fontWeight: 500, padding: '4px 0', marginTop: 2 }} onClick={addEditExpectedInfo}>
                                  <span className="material-icons-outlined" style={{ fontSize: 16 }}>add</span> Add expected info
                                </button>
                                <div style={{ display: 'flex', gap: '0.5rem', marginTop: '0.5rem' }}>
                                  <button className="btn btn-primary" style={{ fontSize: 13 }} onClick={saveEditQuestion} disabled={saving}>{saving ? 'Saving...' : 'Save'}</button>
                                  <button className="btn btn-secondary" style={{ fontSize: 13 }} onClick={() => { setEditingQuestion(null); setEditForm(null); }}>Cancel</button>
                                </div>
                              </>
                            ) : (
                              <>
                                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start' }}>
                                  <strong style={{ fontSize: 14 }}>Q{qIdx + 1}: {q.input}</strong>
                                  <div style={{ display: 'flex', gap: 4 }}>
                                    <button className="icon-btn" title="Edit" onClick={() => startEditQuestion(qIdx)}>
                                      <span className="material-icons-outlined" style={{ fontSize: 18 }}>edit</span>
                                    </button>
                                    <button className="icon-btn danger" title="Remove question" onClick={() => { if (window.confirm(`Remove question Q${qIdx + 1}?`)) removeQuestion(qIdx); }}>
                                      <span className="material-icons-outlined" style={{ fontSize: 18 }}>delete</span>
                                    </button>
                                  </div>
                                </div>
                                <ul style={{ margin: '0.25rem 0 0', paddingLeft: '1.25rem', fontSize: 13 }}>
                                  {q.expected_info.map((ei, eiIdx) => (
                                    <li key={eiIdx}>{ei.info} <span style={{ color: 'var(--text-secondary)' }}>(score: {ei.score})</span></li>
                                  ))}
                                </ul>
                              </>
                            )}
                          </div>
                        ))
                      ) : (
                        <p style={{ color: 'var(--text-secondary)' }}>No questions in this scenario yet.</p>
                      )}

                      {!editingQuestion && (
                        <button type="button" onClick={addNewQuestion} style={{ display: 'inline-flex', alignItems: 'center', gap: 6, border: '2px dashed var(--border)', borderRadius: 8, background: 'transparent', color: 'var(--text-secondary)', cursor: 'pointer', fontSize: '0.85rem', fontWeight: 500, padding: '8px 16px', width: '100%', justifyContent: 'center', transition: 'border-color 0.15s, color 0.15s' }} onMouseEnter={(e) => { e.currentTarget.style.borderColor = 'var(--primary)'; e.currentTarget.style.color = 'var(--primary)'; }} onMouseLeave={(e) => { e.currentTarget.style.borderColor = 'var(--border)'; e.currentTarget.style.color = 'var(--text-secondary)'; }}>
                          <span className="material-icons-outlined" style={{ fontSize: 18 }}>add_circle_outline</span>
                          Add Question
                        </button>
                      )}
                    </>
                  ) : (
                    <p style={{ color: 'var(--text-secondary)' }}>Failed to load scenario details.</p>
                  )}
                </div>
              )}
            </div>
          ))}
        </div>
      )}

      <ConfirmDialog
        visible={!!deleteTarget}
        title="Delete Scenario"
        message={`Delete "${deleteTarget?.name}"? This cannot be undone.`}
        onConfirm={handleDelete}
        onCancel={() => setDeleteTarget(null)}
      />
    </>
  );
}
