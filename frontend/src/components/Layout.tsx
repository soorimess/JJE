import { NavLink, Outlet, useNavigate } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';
import './Layout.css';

const navItems = [
  { to: '/dashboard', icon: 'dashboard', label: 'Dashboard' },
  { to: '/llm-providers', icon: 'hub', label: 'LLM Providers' },
  { to: '/agents', icon: 'smart_toy', label: 'Agents' },
  { to: '/chains', icon: 'link', label: 'Chains' },
  { to: '/judges', icon: 'gavel', label: 'Judges' },
  { to: '/judge-panels', icon: 'groups', label: 'Judge Panels' },
  { to: '/scenarios', icon: 'description', label: 'Scenarios' },
  { to: '/evaluations', icon: 'science', label: 'Evaluations' },
  { to: '/results', icon: 'analytics', label: 'Results' },
];

export default function Layout() {
  const { logout } = useAuth();
  const navigate = useNavigate();

  function handleLogout() {
    logout();
    navigate('/auth/login');
  }

  return (
    <>
      <aside className="sidebar">
        <div className="logo">
          JJE Platform
          <span className="logo-tagline">Judge, Jury, Executioner</span>
        </div>
        <nav className="nav">
          {navItems.map((item) => (
            <NavLink
              key={item.to}
              to={item.to}
              className={({ isActive }) => `nav-link${isActive ? ' active' : ''}`}
            >
              <span className="material-icons-outlined">{item.icon}</span>
              <span>{item.label}</span>
            </NavLink>
          ))}
        </nav>
        <div className="sidebar-footer">
          <div className="nav-divider" />
          <button type="button" className="nav-link logout-btn" onClick={handleLogout}>
            <span className="material-icons-outlined">logout</span>
            <span>Logout</span>
          </button>
        </div>
      </aside>
      <main className="main-content">
        <Outlet />
      </main>
    </>
  );
}
