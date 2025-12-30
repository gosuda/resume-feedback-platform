import { useState } from 'react'
import Header from '@/components/common/Header'
import { useDeleteAccount } from '@/hooks/useAccount'
import { getErrorMessage } from '@/services/api'

// OAuth 관련 코드는 현재 비활성화됨 - 나중에 활성화하려면 주석 해제
// import { useLinkedAccounts, useUnlinkAccount } from '@/hooks/useAccount'
// const PROVIDER_NAMES: Record<string, string> = {
//   google: 'Google',
//   kakao: 'Kakao',
//   naver: 'Naver',
// }
// const PROVIDER_COLORS: Record<string, string> = {
//   google: '#4285F4',
//   kakao: '#FEE500',
//   naver: '#03C75A',
// }

export default function SettingsPage() {
  const deleteAccount = useDeleteAccount()
  const [showDeleteConfirm, setShowDeleteConfirm] = useState(false)
  const [deleteError, setDeleteError] = useState('')
  const [confirmText, setConfirmText] = useState('')

  const handleDeleteAccount = async () => {
    if (confirmText !== '삭제') {
      setDeleteError('"삭제"를 정확히 입력해주세요')
      return
    }
    setDeleteError('')
    try {
      await deleteAccount.mutateAsync()
    } catch (err) {
      setDeleteError(getErrorMessage(err))
    }
  }

  return (
    <div>
      <Header />
      <main style={{ padding: '1rem', maxWidth: '800px', margin: '0 auto' }}>
        <h1 style={{ marginBottom: '0.5rem' }}>설정</h1>
        <p style={{ color: '#999', marginBottom: '2rem' }}>
          계정을 관리합니다
        </p>

        {/* 게스트 계정 안내 */}
        <section style={{ marginBottom: '3rem' }}>
          <h2 style={{ marginBottom: '1rem', fontSize: '1.25rem' }}>계정 정보</h2>
          <div
            style={{
              padding: '1rem',
              background: '#1a1a1a',
              borderRadius: '8px',
              borderLeft: '3px solid #4285F4',
            }}
          >
            <p style={{ margin: 0, color: '#999', fontSize: '0.875rem' }}>
              현재 게스트 계정으로 로그인되어 있습니다.
              <br />
              브라우저 데이터를 삭제하면 계정에 다시 접근할 수 없습니다.
            </p>
          </div>
        </section>

        {/* 위험 구역 */}
        <section>
          <h2 style={{ marginBottom: '1rem', fontSize: '1.25rem', color: '#ff4444' }}>위험 구역</h2>

          <div
            style={{
              padding: '1.5rem',
              background: '#1a1a1a',
              borderRadius: '8px',
              border: '1px solid #ff4444',
            }}
          >
            <h3 style={{ margin: '0 0 0.5rem', fontSize: '1rem' }}>계정 삭제</h3>
            <p style={{ color: '#999', marginBottom: '1rem', fontSize: '0.875rem' }}>
              계정을 삭제하면 모든 데이터가 영구적으로 삭제되며 복구할 수 없습니다.
            </p>

            {!showDeleteConfirm ? (
              <button
                onClick={() => setShowDeleteConfirm(true)}
                style={{
                  padding: '0.5rem 1rem',
                  border: '1px solid #ff4444',
                  borderRadius: '4px',
                  background: 'transparent',
                  color: '#ff4444',
                  cursor: 'pointer',
                }}
              >
                계정 삭제
              </button>
            ) : (
              <div style={{ padding: '1rem', background: '#2a1a1a', borderRadius: '4px' }}>
                <p style={{ marginBottom: '1rem', color: '#ff6666' }}>
                  정말로 삭제하시겠습니까? 이 작업은 되돌릴 수 없습니다.
                </p>
                <p style={{ marginBottom: '0.5rem', fontSize: '0.875rem', color: '#999' }}>
                  확인을 위해 <strong style={{ color: '#ff6666' }}>"삭제"</strong>를 입력해주세요:
                </p>
                <input
                  type="text"
                  value={confirmText}
                  onChange={(e) => setConfirmText(e.target.value)}
                  placeholder="삭제"
                  style={{
                    width: '100%',
                    padding: '0.5rem',
                    marginBottom: '1rem',
                    border: '1px solid #444',
                    borderRadius: '4px',
                    background: '#1a1a1a',
                    color: '#fff',
                    fontSize: '0.875rem',
                    boxSizing: 'border-box',
                  }}
                />
                {deleteError && (
                  <p style={{ color: '#ff6666', marginBottom: '1rem', fontSize: '0.875rem' }}>
                    {deleteError}
                  </p>
                )}
                <div style={{ display: 'flex', gap: '0.5rem' }}>
                  <button
                    onClick={handleDeleteAccount}
                    disabled={deleteAccount.isPending || confirmText !== '삭제'}
                    style={{
                      padding: '0.5rem 1rem',
                      border: 'none',
                      borderRadius: '4px',
                      background: confirmText === '삭제' ? '#ff4444' : '#662222',
                      color: confirmText === '삭제' ? '#fff' : '#999',
                      cursor: confirmText === '삭제' ? 'pointer' : 'not-allowed',
                    }}
                  >
                    {deleteAccount.isPending ? '삭제 중...' : '계정 삭제'}
                  </button>
                  <button
                    onClick={() => {
                      setShowDeleteConfirm(false)
                      setConfirmText('')
                      setDeleteError('')
                    }}
                    style={{
                      padding: '0.5rem 1rem',
                      border: '1px solid #666',
                      borderRadius: '4px',
                      background: 'transparent',
                      color: '#999',
                      cursor: 'pointer',
                    }}
                  >
                    취소
                  </button>
                </div>
              </div>
            )}
          </div>
        </section>
      </main>
    </div>
  )
}
