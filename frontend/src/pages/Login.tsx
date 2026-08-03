import { useState, type FormEvent } from 'react';
import { useNavigate, Link } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';
import './Login.css';

export default function Login() {
  const { login, ldapLogin } = useAuth();
  const navigate = useNavigate();

  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [errorMessage, setErrorMessage] = useState('');
  const [loading, setLoading] = useState(false);

  const [ldapUsername, setLdapUsername] = useState('');
  const [ldapPassword, setLdapPassword] = useState('');
  const [ldapError, setLdapError] = useState('');
  const [ldapLoading, setLdapLoading] = useState(false);

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    setErrorMessage('');
    setLoading(true);
    try {
      await login({ email, password });
      navigate('/dashboard');
    } catch (err: any) {
      setErrorMessage(
        err?.response?.data?.error ?? err?.response?.data?.message ?? 'Login failed. Please try again.',
      );
    } finally {
      setLoading(false);
    }
  }

  async function onLdapSubmit(e: FormEvent) {
    e.preventDefault();
    setLdapError('');
    setLdapLoading(true);
    try {
      await ldapLogin({ username: ldapUsername, password: ldapPassword });
      navigate('/dashboard');
    } catch (err: any) {
      setLdapError(
        err?.response?.data?.error ?? err?.response?.data?.message ?? 'LDAP login failed. Please try again.',
      );
    } finally {
      setLdapLoading(false);
    }
  }

  return (
    <div className="auth-layout">
      <div className="auth-card card">
        <h1 className="auth-title">Sign In</h1>
        <p className="auth-subtitle">LLM Agent Evaluation Platform</p>

        <form onSubmit={onSubmit}>
          <div className="form-group">
            <label className="form-label" htmlFor="email">Email</label>
            <input
              id="email"
              type="email"
              className="form-control"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              required
              autoComplete="email"
              disabled={loading}
              placeholder="you@example.com"
            />
          </div>

          <div className="form-group">
            <label className="form-label" htmlFor="password">Password</label>
            <input
              id="password"
              type="password"
              className="form-control"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              required
              autoComplete="current-password"
              disabled={loading}
              placeholder="••••••••"
            />
          </div>

          {errorMessage && <p className="auth-error">{errorMessage}</p>}

          <button type="submit" className="btn btn-primary auth-submit" disabled={loading || !email || !password}>
            {loading ? 'Signing in...' : 'Sign In'}
          </button>
        </form>

        <div className="auth-divider"><span>or</span></div>

        <form onSubmit={onLdapSubmit} className="ldap-form">
          <h3 className="ldap-title">Login with LDAP</h3>

          <div className="form-group">
            <label className="form-label" htmlFor="ldap-username">Username</label>
            <input
              id="ldap-username"
              type="text"
              className="form-control"
              value={ldapUsername}
              onChange={(e) => setLdapUsername(e.target.value)}
              required
              autoComplete="username"
              disabled={ldapLoading}
              placeholder="your.username"
            />
          </div>

          <div className="form-group">
            <label className="form-label" htmlFor="ldap-password">Password</label>
            <input
              id="ldap-password"
              type="password"
              className="form-control"
              value={ldapPassword}
              onChange={(e) => setLdapPassword(e.target.value)}
              required
              autoComplete="current-password"
              disabled={ldapLoading}
              placeholder="••••••••"
            />
          </div>

          {ldapError && <p className="auth-error">{ldapError}</p>}

          <button type="submit" className="btn btn-outline auth-submit" disabled={ldapLoading || !ldapUsername || !ldapPassword}>
            {ldapLoading ? 'Signing in...' : 'Sign In with LDAP'}
          </button>
        </form>

        <p className="auth-footer">
          Don&apos;t have an account? <Link to="/auth/register">Register</Link>
        </p>
      </div>
    </div>
  );
}
