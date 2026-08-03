import { useState, type FormEvent } from 'react';
import { useNavigate, Link } from 'react-router-dom';
import { scenarioService } from '../services/scenario.service';
import FileUpload from '../components/FileUpload';
import type { ScenarioQuestion } from '../types/scenario';
import './ScenarioForm.css';

const emptyExpectedInfo = () => ({ info: '', score: 10 });
const emptyQuestion = (): ScenarioQuestion => ({ input: '', expected_info: [emptyExpectedInfo()] });

type Mode = 'upload' | 'create';

export default function ScenarioForm() {
  const navigate = useNavigate();
  const [name, setName] = useState('');
  const [mode, setMode] = useState<Mode>('create');
  const [fileContent, setFileContent] = useState('');
  const [questions, setQuestions] = useState<ScenarioQuestion[]>([emptyQuestion()]);
  const [loading, setLoading] = useState(false);
  const [errorMessage, setErrorMessage] = useState('');

  function buildBase64FromQuestions(): string {
    const json = questions.map((q) => ({
      input: q.input,
      expected_info_with_score: q.expected_info.map((ei) => ({ info: ei.info, score: ei.score })),
    }));
    const raw = JSON.stringify(json);
    const encoder = new TextEncoder();
    const bytes = encoder.encode(raw);
    let binary = '';
    for (let i = 0; i < bytes.length; i++) {
      binary += String.fromCharCode(bytes[i]);
    }
    return btoa(binary);
  }

  function validate(): string | null {
    if (!name.trim()) return 'Please enter a scenario name.';
    if (mode === 'upload') {
      if (!fileContent) return 'Please select a scenario JSON file.';
    } else {
      if (questions.length === 0) return 'Add at least one question.';
      for (let i = 0; i < questions.length; i++) {
        if (!questions[i].input.trim()) return `Question ${i + 1} has no input text.`;
        if (questions[i].expected_info.length === 0) return `Question ${i + 1} has no expected info.`;
        for (let j = 0; j < questions[i].expected_info.length; j++) {
          if (!questions[i].expected_info[j].info.trim()) return `Question ${i + 1}, expected info ${j + 1} is empty.`;
        }
      }
    }
    return null;
  }

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    const err = validate();
    if (err) { setErrorMessage(err); return; }
    setLoading(true);
    setErrorMessage('');
    const content = mode === 'upload' ? fileContent : buildBase64FromQuestions();
    scenarioService.createScenario(name, content).then(() => navigate('/scenarios')).catch((err) => {
      setLoading(false);
      setErrorMessage(err?.response?.data?.error ?? 'Failed to create scenario.');
    });
  }

  function updateQuestion(idx: number, field: keyof ScenarioQuestion, value: string) {
    setQuestions((prev) => prev.map((q, i) => i === idx ? { ...q, [field]: value } : q));
  }

  function addQuestion() {
    setQuestions((prev) => [...prev, emptyQuestion()]);
  }

  function removeQuestion(idx: number) {
    setQuestions((prev) => prev.filter((_, i) => i !== idx));
  }

  function duplicateQuestion(idx: number) {
    setQuestions((prev) => {
      const copy: ScenarioQuestion = {
        input: prev[idx].input,
        expected_info: prev[idx].expected_info.map((ei) => ({ ...ei })),
      };
      const next = [...prev];
      next.splice(idx + 1, 0, copy);
      return next;
    });
  }

  function updateExpectedInfo(qIdx: number, eiIdx: number, field: 'info' | 'score', value: string | number) {
    setQuestions((prev) => prev.map((q, qi) => {
      if (qi !== qIdx) return q;
      const ei = q.expected_info.map((e, ei2) => ei2 === eiIdx ? { ...e, [field]: value } : e);
      return { ...q, expected_info: ei };
    }));
  }

  function addExpectedInfo(qIdx: number) {
    setQuestions((prev) => prev.map((q, i) => i === qIdx ? { ...q, expected_info: [...q.expected_info, emptyExpectedInfo()] } : q));
  }

  function removeExpectedInfo(qIdx: number, eiIdx: number) {
    setQuestions((prev) => prev.map((q, i) => {
      if (i !== qIdx) return q;
      return { ...q, expected_info: q.expected_info.filter((_, j) => j !== eiIdx) };
    }));
  }

  return (
    <>
      <header className="page-header">
        <h1 className="page-title">New Scenario</h1>
      </header>

      <div className="card form-card">
        <form onSubmit={onSubmit}>
          <div className="form-group">
            <label className="form-label" htmlFor="name">Scenario Name</label>
            <input id="name" type="text" className="form-control" value={name} onChange={(e) => setName(e.target.value)} required placeholder="e.g. Customer Service v2" />
          </div>

          {/* Mode toggle */}
          <div className="scenario-mode-toggle">
            <button type="button" className={`mode-btn${mode === 'create' ? ' active' : ''}`} onClick={() => setMode('create')}>
              <span className="material-icons-outlined">edit_note</span>
              Create from scratch
            </button>
            <button type="button" className={`mode-btn${mode === 'upload' ? ' active' : ''}`} onClick={() => setMode('upload')}>
              <span className="material-icons-outlined">upload_file</span>
              Upload JSON
            </button>
          </div>

          {mode === 'upload' ? (
            <div className="form-group">
              <FileUpload onFileSelected={(b64) => { setFileContent(b64); setErrorMessage(''); }} />
              <small className="form-hint">
                Upload a JSON array where each item has <code>"input"</code> and <code>"expected_info_with_score"</code> (array of <code>{'{'}info, score{'}'}</code>).
              </small>
            </div>
          ) : (
            <div className="scenario-builder">
              {questions.map((q, qIdx) => (
                <div key={qIdx} className="scenario-question-card">
                  <div className="sq-header">
                    <span className="sq-badge">Q{qIdx + 1}</span>
                    <div className="sq-actions">
                      <button type="button" className="icon-btn" title="Duplicate question" onClick={() => duplicateQuestion(qIdx)}>
                        <span className="material-icons-outlined" style={{ fontSize: 18 }}>content_copy</span>
                      </button>
                      {questions.length > 1 && (
                        <button type="button" className="icon-btn danger" title="Remove question" onClick={() => removeQuestion(qIdx)}>
                          <span className="material-icons-outlined" style={{ fontSize: 18 }}>close</span>
                        </button>
                      )}
                    </div>
                  </div>

                  <div className="form-group">
                    <label className="form-label">Input / Question</label>
                    <textarea className="form-control" rows={2} value={q.input} onChange={(e) => updateQuestion(qIdx, 'input', e.target.value)} placeholder="The question or prompt to send to the agent..." />
                  </div>

                  <div className="form-group">
                    <label className="form-label">Expected Information</label>
                    {q.expected_info.map((ei, eiIdx) => (
                      <div key={eiIdx} className="ei-row">
                        <input className="form-control ei-info" value={ei.info} onChange={(e) => updateExpectedInfo(qIdx, eiIdx, 'info', e.target.value)} placeholder="Expected info description..." />
                        <input className="form-control ei-score" type="number" value={ei.score} onChange={(e) => updateExpectedInfo(qIdx, eiIdx, 'score', Number(e.target.value))} min={0} title="Score" />
                        {q.expected_info.length > 1 && (
                          <button type="button" className="icon-btn danger ei-remove" title="Remove" onClick={() => removeExpectedInfo(qIdx, eiIdx)}>
                            <span className="material-icons-outlined" style={{ fontSize: 16 }}>remove_circle_outline</span>
                          </button>
                        )}
                      </div>
                    ))}
                    <button type="button" className="btn-add-ei" onClick={() => addExpectedInfo(qIdx)}>
                      <span className="material-icons-outlined" style={{ fontSize: 16 }}>add</span>
                      Add expected info
                    </button>
                  </div>
                </div>
              ))}

              <button type="button" className="btn-add-question" onClick={addQuestion}>
                <span className="material-icons-outlined">add_circle_outline</span>
                Add Question
              </button>
            </div>
          )}

          {errorMessage && (
            <div className="error-message">
              <span className="material-icons-outlined">error</span> {errorMessage}
            </div>
          )}

          <div className="form-actions">
            <button type="submit" className="btn btn-primary" disabled={loading}>{loading ? 'Saving...' : 'Save Scenario'}</button>
            <Link to="/scenarios" className="btn btn-secondary">Cancel</Link>
          </div>
        </form>
      </div>
    </>
  );
}
