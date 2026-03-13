import { Outlet, useNavigate } from 'react-router-dom';
import { useAuthStore } from '../store/auth';

export function Shell() {
  const navigate = useNavigate();
  const { user, logout } = useAuthStore();

  return (
    <div className="shell">
      <header className="topbar">
        <button className="brand" onClick={() => navigate('/products')}>
          Flash Sale Control Room
        </button>
        <div className="topbar-actions">
          {user ? <span className="pill">{user.phone}</span> : null}
          <button className="ghost" onClick={() => navigate('/orders')}>
            订单中心
          </button>
          {user ? (
            <button
              className="ghost"
              onClick={() => {
                logout();
                navigate('/login');
              }}
            >
              退出登录
            </button>
          ) : (
            <button className="ghost" onClick={() => navigate('/login')}>
              登录
            </button>
          )}
        </div>
      </header>
      <main className="page">
        <Outlet />
      </main>
    </div>
  );
}

