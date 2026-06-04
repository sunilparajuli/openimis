import { Link, Outlet, useNavigate } from "react-router-dom";
import { useAuth } from "../hooks/useAuth";

export function Layout() {
  const { user, logout } = useAuth();
  const nav = useNavigate();
  return (
    <div className="layout">
      <header className="topbar">
        <div className="brand">openIMIS Custom</div>
        <nav className="nav">
          <Link to="/insurees">Insurees</Link>
          <Link to="/claims">Claims</Link>
        </nav>
        <div className="user">
          <span>
            {user?.otherNames} {user?.lastName} ({user?.loginName})
          </span>
          <button
            onClick={() => {
              logout();
              nav("/login");
            }}
          >
            Logout
          </button>
        </div>
      </header>
      <main className="content">
        <Outlet />
      </main>
    </div>
  );
}
