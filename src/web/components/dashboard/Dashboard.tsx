import { useNavigate } from "react-router-dom";
import "./Dashboard.css";

interface DashboardProps {
  username?: string;
  onLogout?: () => void;
}

export default function Dashboard({ username = "User", onLogout }: DashboardProps) {
  const navigate = useNavigate();

  function handleLogout() {
    if (onLogout) onLogout();
    navigate("/login", { replace: true });
  }

  return (
    <div className="dashboard-layout">
      <aside className="sidebar">
        <div className="sidebar-brand">InfraFlow</div>
        <nav className="sidebar-nav">
          <a href="#overview" className="nav-item active">Overview</a>
          <a href="#analytics" className="nav-item">Analytics</a>
          <a href="#projects" className="nav-item">Projects</a>
          <a href="#settings" className="nav-item">Settings</a>
        </nav>
        <button className="logout-btn" onClick={handleLogout}>
          Log out
        </button>
      </aside>

      <div className="main-content">
        <header className="topbar">
          <h1>Dashboard</h1>
          <span className="user-badge">Welcome, {username}</span>
        </header>

        <main className="content-body">
          <section className="stats-grid">
            <div className="stat-card">
              <h3>Total Users</h3>
              <p className="stat-value">1,284</p>
              <span className="stat-trend positive">+12% this month</span>
            </div>
            <div className="stat-card">
              <h3>Active Sessions</h3>
              <p className="stat-value">342</p>
              <span className="stat-trend positive">+4.5% today</span>
            </div>
            <div className="stat-card">
              <h3>Pending Tasks</h3>
              <p className="stat-value">18</p>
              <span className="stat-trend neutral">3 due soon</span>
            </div>
          </section>

          <section className="panel">
            <h2>Recent Activity</h2>
            <p className="placeholder-text">
              Your recent logs, tables, or charts will appear here.
            </p>
          </section>
        </main>
      </div>
    </div>
  );
}
