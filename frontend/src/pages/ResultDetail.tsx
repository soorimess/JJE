import { useEffect, useState, useCallback } from 'react';
import { useParams, Link } from 'react-router-dom';
import { resultService } from '../services/result.service';
import { agentService } from '../services/agent.service';
import { evaluationService } from '../services/evaluation.service';
import type { EvaluationResult, ScoreDetail, JuryVote } from '../types/result';
import type { Agent, Chain } from '../types/agent';
import './ResultDetail.css';

interface GroupedTestCase {
  key: string;
  inputPrompt: string;
  agentResponse: string;
  errorLog: string;
  details: ScoreDetail[];
  totalAwarded: number;
  totalMaxScore: number;
  allPassed: boolean;
}

export default function ResultDetail() {
  const { evalId } = useParams<{ evalId: string }>();
  const [results, setResults] = useState<EvaluationResult[]>([]);
  const [agentMap, setAgentMap] = useState<Record<string, Agent>>({});
  const [loading, setLoading] = useState(false);
  const [expandedTestCases, setExpandedTestCases] = useState<Record<string, boolean>>({});
  const [expandedDetails, setExpandedDetails] = useState<Record<string, boolean>>({});
  const [overallTotalScore, setOverallTotalScore] = useState(0);
  const [overallMaxScore, setOverallMaxScore] = useState(0);
  const [isChain, setIsChain] = useState(false);
  const [chainAgentOrder, setChainAgentOrder] = useState<string[]>([]);

  useEffect(() => {
    if (!evalId) return;

    evaluationService.getEvaluation(evalId).then((ev) => {
      if (ev.eval_type === 'chain' && ev.chain_id) {
        setIsChain(true);
        agentService.getChain(ev.chain_id).then((chain: Chain) => {
          setChainAgentOrder(
            (chain.agents ?? [])
              .sort((a, b) => (a.sequence_order ?? 0) - (b.sequence_order ?? 0))
              .map((a) => a.agent_id),
          );
        }).catch(() => {});
      }
    }).catch(() => {});

    setLoading(true);
    resultService.getResultsByEvaluation(evalId).then((res) => {
      setResults(res.results ?? []);
      setOverallTotalScore(res.overall_total_score ?? 0);
      setOverallMaxScore(res.overall_max_score ?? 0);
      const agentIds = [...new Set((res.results ?? []).map((r) => r.agent_id).filter(Boolean))];
      agentIds.forEach((id) => {
        agentService.getAgent(id).then((agent) => {
          setAgentMap((prev) => ({ ...prev, [id]: agent }));
        }).catch(() => {});
      });
      setLoading(false);
    }).catch(() => { setResults([]); setLoading(false); });
  }, [evalId]);

  const getAgentName = useCallback((agentId: string) => {
    return agentMap[agentId]?.name ?? truncateId(agentId);
  }, [agentMap]);

  function getAgentResponseLabel(agentId: string) {
    const name = getAgentName(agentId);
    if (!isChain || chainAgentOrder.length === 0) return `${name} Response`;
    const idx = chainAgentOrder.indexOf(agentId);
    if (idx < 0) return `${name} Response`;
    if (idx < chainAgentOrder.length - 1) {
      const nextName = getAgentName(chainAgentOrder[idx + 1]);
      return `${name} Response (input of ${nextName})`;
    }
    return `${name} Response (final output)`;
  }

  function getScorePercentage(total: number, max: number) {
    if (!max) return 0;
    return Math.round((total / max) * 100);
  }

  function groupByTestCase(result: EvaluationResult): GroupedTestCase[] {
    const groups: GroupedTestCase[] = [];
    const map = new Map<string, GroupedTestCase>();
    for (const d of result.score_details ?? []) {
      const key = d.input_prompt || d.id;
      if (!map.has(key)) {
        const group: GroupedTestCase = {
          key,
          inputPrompt: d.input_prompt || '(no input recorded)',
          agentResponse: d.agent_response || '',
          errorLog: d.error_log || '',
          details: [],
          totalAwarded: 0,
          totalMaxScore: 0,
          allPassed: true,
        };
        map.set(key, group);
        groups.push(group);
      }
      const group = map.get(key)!;
      group.details.push(d);
      group.totalAwarded += d.score_awarded ?? 0;
      group.totalMaxScore += d.max_score ?? 0;
      if (!d.passed) group.allPassed = false;
      if (d.agent_response && !group.agentResponse) group.agentResponse = d.agent_response;
      if (d.error_log && !group.errorLog) group.errorLog = d.error_log;
    }
    return groups;
  }

  function parseVotes(json: string): JuryVote[] | null {
    if (!json) return null;
    try {
      const parsed = JSON.parse(json);
      return Array.isArray(parsed) ? parsed : null;
    } catch { return null; }
  }

  function parseChainResponses(agentResponse: string): { agent_id: string; agent_name: string; response: string }[] | null {
    if (!agentResponse || !agentResponse.startsWith('[')) return null;
    try {
      const parsed = JSON.parse(agentResponse);
      return Array.isArray(parsed) ? parsed : null;
    } catch { return null; }
  }

  function getChainResponseLabel(responses: { agent_name: string }[], idx: number) {
    const name = responses[idx].agent_name || 'Agent';
    if (idx < responses.length - 1) {
      const nextName = responses[idx + 1].agent_name || 'Agent';
      return `${name} Response (input for ${nextName})`;
    }
    return `${name} Response`;
  }

  function toggleTestCase(key: string) {
    setExpandedTestCases((prev) => ({ ...prev, [key]: !prev[key] }));
  }

  function toggleDetail(key: string) {
    setExpandedDetails((prev) => ({ ...prev, [key]: !prev[key] }));
  }

  function truncateId(id: string) {
    return id ? id.substring(0, 8) : '';
  }

  function truncateText(text: string, maxLen: number) {
    if (!text) return '';
    return text.length > maxLen ? text.slice(0, maxLen) + '...' : text;
  }

  function parseFinalJudgeReasoning(reasoning: string): { name: string; text: string } {
    if (!reasoning) return { name: '', text: '(no reasoning)' };
    const match = reasoning.match(/^\[(.+?)\]\s*([\s\S]*)$/);
    if (match) return { name: match[1], text: match[2] || '(no reasoning)' };
    return { name: '', text: reasoning };
  }

  function safeScore(val: number | undefined | null) {
    return val ?? 0;
  }

  return (
    <>
      <header className="page-header detail-header">
        <Link to="/results" className="back-link">
          <span className="material-icons-outlined">arrow_back</span> Back to Results
        </Link>
        <h1 className="page-title">Evaluation Results</h1>
      </header>

      {loading ? (
        <div className="card"><p className="loading-text">Loading...</p></div>
      ) : results.length === 0 ? (
        <div className="card">
          <div className="empty-state">
            <span className="material-icons-outlined empty-icon">analytics</span>
            <p>No results yet.</p>
          </div>
        </div>
      ) : (
        <>
          <div className="card overall-summary">
            <div className="summary-row">
              <div className="summary-label">Overall Score</div>
              <div className={`summary-score ${getScorePercentage(overallTotalScore, overallMaxScore) >= 70 ? 'score-good' : 'score-bad'}`}>
                {overallTotalScore} / {overallMaxScore}
                <span className="score-pct">({getScorePercentage(overallTotalScore, overallMaxScore)}%)</span>
              </div>
            </div>
            <div className="progress-bar progress-bar-lg">
              <div className="progress-fill" style={{ width: `${getScorePercentage(overallTotalScore, overallMaxScore)}%` }} />
            </div>
          </div>

          {results.map((result) => (
            <div key={result.id} className="result-card card">
              <div className="result-header">
                <div className="agent-info">
                  <span className="material-icons-outlined agent-icon">smart_toy</span>
                  <span className="agent-name-label">{getAgentName(result.agent_id)}</span>
                </div>
                <div className="score-display">
                  <span className={`score-value ${getScorePercentage(result.total_score, result.max_possible_score) >= 70 ? 'score-good' : 'score-bad'}`}>
                    {result.total_score} / {result.max_possible_score}
                  </span>
                  <div className="progress-bar">
                    <div className="progress-fill" style={{ width: `${getScorePercentage(result.total_score, result.max_possible_score)}%` }} />
                  </div>
                </div>
              </div>

              <h3 className="section-title">Scenario Questions</h3>

              {groupByTestCase(result).map((tc, i) => {
                const tcKey = result.id + '-' + i;
                const chainResps = parseChainResponses(tc.agentResponse);

                return (
                  <div key={tcKey} className={`test-case-card ${tc.errorLog ? 'has-error' : ''}`}>
                    <div className="test-case-header" onClick={() => toggleTestCase(tcKey)}>
                      <div className="tc-left">
                        <span className="material-icons-outlined expand-icon">
                          {expandedTestCases[tcKey] ? 'expand_more' : 'chevron_right'}
                        </span>
                        <span className={`tc-badge ${tc.allPassed ? 'badge-pass' : 'badge-fail'}`}>
                          {tc.details.filter((d) => d.passed).length}/{tc.details.length} passed
                        </span>
                        <span className="tc-score">Score: {tc.totalAwarded} / {tc.totalMaxScore}</span>
                      </div>
                      <div className="tc-prompt-preview">{truncateText(tc.inputPrompt, 120)}</div>
                      {tc.errorLog && <span className="material-icons-outlined error-badge" title="Errors occurred">warning</span>}
                    </div>

                    {expandedTestCases[tcKey] && (
                      <div className="test-case-body">
                        <div className="io-section">
                          <div className="io-label">
                            <span className="material-icons-outlined">input</span> Input Prompt
                          </div>
                          <pre className="io-content">{tc.inputPrompt}</pre>
                        </div>

                        {chainResps ? chainResps.map((cr, ci) => (
                          <div key={cr.agent_id} className="io-section">
                            <div className="io-label">
                              <span className="material-icons-outlined">smart_toy</span> {getChainResponseLabel(chainResps, ci)}
                            </div>
                            <pre className="io-content agent-response">{cr.response || '(no response recorded)'}</pre>
                          </div>
                        )) : (
                          <div className="io-section">
                            <div className="io-label">
                              <span className="material-icons-outlined">smart_toy</span> {getAgentResponseLabel(result.agent_id)}
                            </div>
                            <pre className="io-content agent-response">{tc.agentResponse || '(no response recorded)'}</pre>
                          </div>
                        )}

                        {tc.errorLog && (
                          <div className="io-section error-section">
                            <div className="io-label error-label">
                              <span className="material-icons-outlined">error</span> Errors
                            </div>
                            <pre className="io-content error-content">{tc.errorLog}</pre>
                          </div>
                        )}

                        <div className="expected-items-section">
                          <h4 className="subsection-title">Expected Information Checks</h4>
                          {tc.details.map((detail) => (
                            <div key={detail.id} className={`expected-item ${detail.passed ? 'item-pass' : 'item-fail'}`}>
                              <div className="item-header" onClick={() => toggleDetail(detail.id)}>
                                <div className="item-left">
                                  {detail.passed
                                    ? <span className="material-icons-outlined icon-pass">check_circle</span>
                                    : <span className="material-icons-outlined icon-fail">cancel</span>}
                                  <span className="item-desc">{detail.expected_info_description || truncateId(detail.expected_info_id)}</span>
                                  <span className={`item-score ${!detail.passed ? 'score-zero' : ''}`}>
                                    {safeScore(detail.score_awarded)} / {safeScore(detail.max_score)}
                                  </span>
                                </div>
                                <div className="item-right">
                                  <span className="item-reasoning-preview">{truncateText(detail.judge_reasoning, 80)}</span>
                                  <span className="material-icons-outlined expand-icon-sm">
                                    {expandedDetails[detail.id] ? 'expand_more' : 'chevron_right'}
                                  </span>
                                </div>
                              </div>

                              {expandedDetails[detail.id] && (() => {
                                const fjr = parseFinalJudgeReasoning(detail.judge_reasoning);
                                return (
                                <div className="item-body">
                                  <div className="reasoning-section">
                                    <div className="reasoning-label">
                                      {fjr.name
                                        ? <>Final Judge Reasoning <span className="final-judge-name">[{fjr.name}]</span></>
                                        : 'Final Judge Reasoning'}
                                    </div>
                                    <div className="reasoning-text">{fjr.text}</div>
                                  </div>

                                  {(() => {
                                    const votes = parseVotes(detail.vote_breakdown_json);
                                    if (!votes) return null;
                                    return (
                                      <div className="votes-section">
                                        <div className="votes-label">Jury Votes ({votes.length})</div>
                                        <div className="votes-grid">
                                          {votes.map((vote) => (
                                            <div key={vote.judge_id} className={`vote-card ${vote.vote ? 'vote-pass' : 'vote-fail'}`}>
                                              <div className="vote-header">
                                                <span className="vote-judge-id">{vote.judge_name || truncateId(vote.judge_id)}</span>
                                                <span className="vote-verdict">{vote.vote ? 'PASS' : 'FAIL'}</span>
                                                {vote.confidence > 0 && <span className="vote-confidence">{(vote.confidence * 100).toFixed(0)}%</span>}
                                              </div>
                                              <div className="vote-reasoning">{vote.reasoning}</div>
                                            </div>
                                          ))}
                                        </div>
                                      </div>
                                    );
                                  })()}
                                </div>
                                );
                              })()}
                            </div>
                          ))}
                        </div>
                      </div>
                    )}
                  </div>
                );
              })}
            </div>
          ))}
        </>
      )}
    </>
  );
}
