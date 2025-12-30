import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
// OAuth는 현재 비활성화됨 - 나중에 활성화하려면 아래 주석 해제
// import OAuthButtons from '@/components/auth/OAuthButtons'
import { loginAsGuest, getErrorMessage } from '@/services/api'
import { useAuthStore } from '@/store/authStore'

export default function LoginPage() {
  const [isLoading, setIsLoading] = useState(false)
  const [error, setError] = useState('')
  const navigate = useNavigate()
  const setAuth = useAuthStore((state) => state.setAuth)

  const handleGuestLogin = async () => {
    setIsLoading(true)
    setError('')
    try {
      const response = await loginAsGuest()
      setAuth(response.user, response.accessToken)
      navigate('/')
    } catch (err) {
      setError(getErrorMessage(err))
    } finally {
      setIsLoading(false)
    }
  }

  return (
    <div
      style={{
        display: 'flex',
        flexDirection: 'column',
        alignItems: 'center',
        justifyContent: 'center',
        minHeight: '100vh',
        padding: '1rem',
      }}
    >
      <h1 style={{ marginBottom: '2rem' }}>Resume Feedback Platform</h1>
      <p style={{ marginBottom: '2rem', textAlign: 'center', maxWidth: '400px' }}>
        개발자를 위한 익명 이력서 피드백 플랫폼입니다.
        <br />
        게스트로 바로 시작할 수 있습니다.
      </p>
      {/* OAuth 버튼 - 나중에 활성화하려면 아래 주석 해제
      <OAuthButtons />
      <div style={{ margin: '1rem 0', color: '#666' }}>또는</div>
      */}
      <button
        onClick={handleGuestLogin}
        disabled={isLoading}
        style={{
          padding: '0.75rem 2rem',
          border: 'none',
          borderRadius: '4px',
          background: '#4285F4',
          color: '#fff',
          fontSize: '1rem',
          cursor: isLoading ? 'not-allowed' : 'pointer',
          opacity: isLoading ? 0.7 : 1,
        }}
      >
        {isLoading ? '로그인 중...' : '시작하기'}
      </button>
      {error && (
        <p style={{ marginTop: '1rem', color: '#ef4444', fontSize: '0.875rem' }}>
          {error}
        </p>
      )}
    </div>
  )
}
