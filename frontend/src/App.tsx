import { Routes, Route, Navigate } from 'react-router-dom';
import { lazy, Suspense } from 'react';
import Layout from './components/Layout';
import ProtectedRoute from './components/ProtectedRoute';

const Login = lazy(() => import('./pages/Login'));
const Register = lazy(() => import('./pages/Register'));
const Dashboard = lazy(() => import('./pages/Dashboard'));
const AgentList = lazy(() => import('./pages/AgentList'));
const AgentForm = lazy(() => import('./pages/AgentForm'));
const ChainList = lazy(() => import('./pages/ChainList'));
const ChainForm = lazy(() => import('./pages/ChainForm'));
const JudgeList = lazy(() => import('./pages/JudgeList'));
const JudgeForm = lazy(() => import('./pages/JudgeForm'));
const EvalList = lazy(() => import('./pages/EvalList'));
const EvalCreate = lazy(() => import('./pages/EvalCreate'));
const ResultList = lazy(() => import('./pages/ResultList'));
const ResultDetail = lazy(() => import('./pages/ResultDetail'));
const LLMProviderList = lazy(() => import('./pages/LLMProviderList'));
const LLMProviderForm = lazy(() => import('./pages/LLMProviderForm'));
const ScenarioList = lazy(() => import('./pages/ScenarioList'));
const ScenarioForm = lazy(() => import('./pages/ScenarioForm'));
const JudgePanelList = lazy(() => import('./pages/JudgePanelList'));
const JudgePanelForm = lazy(() => import('./pages/JudgePanelForm'));

function Loading() {
  return <p className="loading-text">Loading...</p>;
}

export default function App() {
  return (
    <Suspense fallback={<Loading />}>
      <Routes>
        <Route path="/auth/login" element={<Login />} />
        <Route path="/auth/register" element={<Register />} />
        <Route element={<ProtectedRoute />}>
          <Route element={<Layout />}>
            <Route path="/dashboard" element={<Dashboard />} />
            <Route path="/llm-providers" element={<LLMProviderList />} />
            <Route path="/llm-providers/new" element={<LLMProviderForm />} />
            <Route path="/llm-providers/edit/:id" element={<LLMProviderForm />} />
            <Route path="/agents" element={<AgentList />} />
            <Route path="/agents/new" element={<AgentForm />} />
            <Route path="/agents/edit/:id" element={<AgentForm />} />
            <Route path="/chains" element={<ChainList />} />
            <Route path="/chains/new" element={<ChainForm />} />
            <Route path="/chains/edit/:id" element={<ChainForm />} />
            <Route path="/judges" element={<JudgeList />} />
            <Route path="/judges/new" element={<JudgeForm />} />
            <Route path="/judges/edit/:id" element={<JudgeForm />} />
            <Route path="/judge-panels" element={<JudgePanelList />} />
            <Route path="/judge-panels/new" element={<JudgePanelForm />} />
            <Route path="/judge-panels/edit/:id" element={<JudgePanelForm />} />
            <Route path="/scenarios" element={<ScenarioList />} />
            <Route path="/scenarios/new" element={<ScenarioForm />} />
            <Route path="/evaluations" element={<EvalList />} />
            <Route path="/evaluations/new" element={<EvalCreate />} />
            <Route path="/results" element={<ResultList />} />
            <Route path="/results/:evalId" element={<ResultDetail />} />
            <Route path="/" element={<Navigate to="/dashboard" replace />} />
          </Route>
        </Route>
        <Route path="*" element={<Navigate to="/dashboard" replace />} />
      </Routes>
    </Suspense>
  );
}
