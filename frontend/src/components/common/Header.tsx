import { Link, useNavigate } from 'react-router-dom'
import { useAuthStore } from '@/store/authStore'
import api from '@/services/api'

export default function Header() {
  const navigate = useNavigate()
  const { user, logout } = useAuthStore()

  const handleLogout = async () => {
    try {
      await api.post('/auth/logout')
    } catch {
      // Ignore logout errors
    } finally {
      logout()
      navigate('/login')
    }
  }

  return (
    <header
      style={{
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'space-between',
        padding: '1rem 2rem',
        borderBottom: '1px solid #333',
      }}
    >
      <Link to="/feed" style={{ textDecoration: 'none', color: 'inherit' }}>
        <h2 style={{ margin: 0 }}>RFP</h2>
      </Link>

      <nav style={{ display: 'flex', gap: '1.5rem', alignItems: 'center' }}>
        <Link to="/feed" style={{ color: 'inherit', textDecoration: 'none' }}>
          피드
        </Link>
        <Link to="/packages/new" style={{ color: 'inherit', textDecoration: 'none' }}>
          작성하기
        </Link>
        <Link to="/my-packages" style={{ color: 'inherit', textDecoration: 'none' }}>
          내 지원서
        </Link>
        <Link to="/feedback/received" style={{ color: 'inherit', textDecoration: 'none' }}>
          받은 피드백
        </Link>
        <Link to="/settings" style={{ color: 'inherit', textDecoration: 'none' }}>
          설정
        </Link>
      </nav>

      <div style={{ display: 'flex', alignItems: 'center', gap: '1rem' }}>
        <span style={{ fontSize: '0.875rem' }}>{user?.email}</span>
        <button
          onClick={handleLogout}
          style={{
            padding: '0.5rem 1rem',
            border: '1px solid #666',
            borderRadius: '4px',
            background: 'transparent',
            color: 'inherit',
            cursor: 'pointer',
          }}
        >
          로그아웃
        </button>
      </div>
    </header>
  )
}
