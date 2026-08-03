import { useEffect, useState, type FormEvent } from 'react';
import { useNavigate, Link } from 'react-router-dom';
import { agentService } from '../services/agent.service';
import { evaluationService } from '../services/evaluation.service';
import { scenarioService } from '../services/scenario.service';
import { judgePanelService } from '../services/judgePanel.service';
import FileUpload from '../components/FileUpload';
import type { Agent, Chain } from '../types/agent';
import type { CreateEvaluationRequest } from '../types/evaluation';
import type { Scenario } from '../types/scenario';
import type { JudgePanel } from '../types/judgePanel';
import './EvalCreate.css';

export default function EvalCreate() {
  const navigate = useNavigate();

  const [evalType, setEvalType] = useState<'single_agent' | 'chain'>('single_agent');
  const [selectedAgentId, setSelectedAgentId] = useState('');
  const [selectedChainId, setSelectedChainId] = useState('');
  const [scenarioMode, setScenarioMode] = useState<'saved' | 'upload'>('saved');
  const [selectedScenarioId, setSelectedScenarioId] = useState('');
  const [scenarioFile, setScenarioFile] = useState('');
  const [selectedPanelId, setSelectedPanelId] = useState('');
  const [agents, setAgents] = useState<Agent[]>([]);
  const [chains, setChains] = useState<Chain[]>([]);
  const [scenarios, setScenarios] = useState<Scenario[]>([]);
  const [panels, setPanels] = useState<JudgePanel[]>([]);
  const [loading, setLoading] = useState(false);
  const [errorMessage, setErrorMessage] = useState('');

  useEffect(() => {
    setLoading(true);
    Promise.all([
      agentService.getAgents(),
      agentService.getChains(),
      scenarioService.getScenarios(),
      judgePanelService.getPanels(),
    ]).then(([agRes, chRes, scRes, pnRes]) => {
      setAgents(agRes.agents ?? []);
      setChains(chRes.chains ?? []);
      setScenarios(scRes.scenarios ?? []);
      setPanels(pnRes.panels ?? []);
      setLoading(false);
    }).catch(() => setLoading(false));
  }, []);

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    setErrorMessage('');

    if (scenarioMode === 'saved' && !selectedScenarioId) { setErrorMessage('Please select a scenario.'); return; }
    if (scenarioMode === 'upload' && !scenarioFile) { setErrorMessage('Please select a scenario file.'); return; }
    if (evalType === 'single_agent' && !selectedAgentId) { setErrorMessage('Please select an agent.'); return; }
    if (evalType !== 'single_agent' && !selectedChainId) { setErrorMessage('Please select a chain.'); return; }
    if (!selectedPanelId) { setErrorMessage('Please select a judge panel.'); return; }

    setLoading(true);
    const req: CreateEvaluationRequest = { type: evalType };
    if (evalType === 'single_agent') req.agent_id = selectedAgentId;
    else req.chain_id = selectedChainId;

    if (scenarioMode === 'saved') {
      req.scenario_id = selectedScenarioId;
    } else {
      req.scenario_file = scenarioFile;
    }

    req.judge_panel_id = selectedPanelId;

    evaluationService.createEvaluation(req).then(() => navigate('/evaluations')).catch((err) => {
      setErrorMessage(err?.response?.data?.error ?? err?.response?.data?.message ?? 'Failed to start evaluation.');
      setLoading(false);
    });
  }

  return (
    <>
      <header className="page-header">
        <h1 className="page-title">New Evaluation</h1>
      </header>

      <div className="card form-card eval-form-card">
        <form onSubmit={onSubmit}>
          <div className="form-group eval-type-selector">
            <label className="form-label">Evaluation Type</label>
            <div className="eval-type-options">
              <label className="eval-type-option">
                <input type="radio" name="evalType" value="single_agent" checked={evalType === 'single_agent'} onChange={() => setEvalType('single_agent')} />
                <span className="eval-type-label">
                  <span className="material-icons-outlined">smart_toy</span> Single Agent
                </span>
              </label>
              <label className="eval-type-option">
                <input type="radio" name="evalType" value="chain" checked={evalType === 'chain'} onChange={() => setEvalType('chain')} />
                <span className="eval-type-label">
                  <span className="material-icons-outlined">link</span> Chain
                </span>
              </label>
            </div>
          </div>

          {evalType === 'single_agent' && (
            <div className="form-group">
              <label className="form-label" htmlFor="agent">Agent</label>
              <select id="agent" className="form-control" value={selectedAgentId} onChange={(e) => setSelectedAgentId(e.target.value)} required>
                <option value="">-- Select an agent --</option>
                {agents.map((a) => <option key={a.id} value={a.id}>{a.name}</option>)}
              </select>
            </div>
          )}

          {evalType === 'chain' && (
            <div className="form-group">
              <label className="form-label" htmlFor="chain">Chain</label>
              <select id="chain" className="form-control" value={selectedChainId} onChange={(e) => setSelectedChainId(e.target.value)} required>
                <option value="">-- Select a chain --</option>
                {chains.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}
              </select>
            </div>
          )}

          <div className="form-group">
            <label className="form-label">Scenario</label>
            <div className="eval-type-options" style={{ marginBottom: '0.75rem' }}>
              <label className="eval-type-option">
                <input type="radio" name="scenarioMode" value="saved" checked={scenarioMode === 'saved'} onChange={() => setScenarioMode('saved')} />
                <span className="eval-type-label">
                  <span className="material-icons-outlined">description</span> Saved Scenario
                </span>
              </label>
              <label className="eval-type-option">
                <input type="radio" name="scenarioMode" value="upload" checked={scenarioMode === 'upload'} onChange={() => setScenarioMode('upload')} />
                <span className="eval-type-label">
                  <span className="material-icons-outlined">upload_file</span> Upload New
                </span>
              </label>
            </div>

            {scenarioMode === 'saved' ? (
              scenarios.length === 0 ? (
                <p style={{ color: 'var(--text-secondary)' }}>No saved scenarios. <Link to="/scenarios/new">Upload one first</Link> or switch to "Upload New".</p>
              ) : (
                <select className="form-control" value={selectedScenarioId} onChange={(e) => setSelectedScenarioId(e.target.value)} required>
                  <option value="">-- Select a scenario --</option>
                  {scenarios.map((s) => <option key={s.id} value={s.id}>{s.name}</option>)}
                </select>
              )
            ) : (
              <FileUpload onFileSelected={(b64) => { setScenarioFile(b64); setErrorMessage(''); }} />
            )}
          </div>

          <div className="form-group">
            <label className="form-label" htmlFor="panel">Judge Panel</label>
            {panels.length === 0 ? (
              <p style={{ color: 'var(--text-secondary)' }}>No judge panels yet. <Link to="/judge-panels/new">Create one</Link> to start evaluating.</p>
            ) : (
              <select id="panel" className="form-control" value={selectedPanelId} onChange={(e) => setSelectedPanelId(e.target.value)} required>
                <option value="">-- Select a judge panel --</option>
                {panels.map((p) => (
                  <option key={p.id} value={p.id}>{p.name} ({(p.jury_members ?? []).length} juries + {p.final_judge_name})</option>
                ))}
              </select>
            )}
            <small className="form-hint">The panel defines which jury judges and final judge will evaluate the agent's responses.</small>
          </div>

          {errorMessage && (
            <div className="error-message">
              <span className="material-icons-outlined">error</span> {errorMessage}
            </div>
          )}

          <div className="form-actions">
            <button type="submit" className="btn btn-primary" disabled={loading}>Start Evaluation</button>
            <Link to="/evaluations" className="btn btn-secondary">Cancel</Link>
          </div>
        </form>
      </div>
    </>
  );
}
