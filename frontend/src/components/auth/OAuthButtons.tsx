const API_BASE_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080/api/v1'

interface OAuthButtonProps {
  provider: 'google' | 'kakao' | 'naver'
  label: string
  bgColor: string
  textColor: string
}

function OAuthButton({ provider, label, bgColor, textColor }: OAuthButtonProps) {
  const handleClick = () => {
    window.location.href = `${API_BASE_URL}/auth/${provider}`
  }

  return (
    <button
      onClick={handleClick}
      style={{
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        width: '300px',
        padding: '12px 24px',
        marginBottom: '12px',
        border: 'none',
        borderRadius: '4px',
        backgroundColor: bgColor,
        color: textColor,
        fontSize: '16px',
        fontWeight: 500,
        cursor: 'pointer',
        transition: 'opacity 0.2s',
      }}
      onMouseOver={(e) => (e.currentTarget.style.opacity = '0.9')}
      onMouseOut={(e) => (e.currentTarget.style.opacity = '1')}
    >
      {label}
    </button>
  )
}

export default function OAuthButtons() {
  return (
    <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'center' }}>
      <OAuthButton
        provider="google"
        label="Google로 로그인"
        bgColor="#4285F4"
        textColor="#FFFFFF"
      />
      <OAuthButton
        provider="kakao"
        label="카카오로 로그인"
        bgColor="#FEE500"
        textColor="#000000"
      />
      <OAuthButton
        provider="naver"
        label="네이버로 로그인"
        bgColor="#03C75A"
        textColor="#FFFFFF"
      />
    </div>
  )
}
