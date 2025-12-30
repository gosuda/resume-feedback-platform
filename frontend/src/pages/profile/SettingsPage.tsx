import { useState } from 'react'
import Header from '@/components/common/Header'
import { useLinkedAccounts, useUnlinkAccount, useDeleteAccount } from '@/hooks/useAccount'
import { getErrorMessage } from '@/services/api'

const PROVIDER_NAMES: Record<string, string> = {
  google: 'Google',
  kakao: 'Kakao',
  naver: 'Naver',
}

const PROVIDER_COLORS: Record<string, string> = {
  google: '#4285F4',
  kakao: '#FEE500',
  naver: '#03C75A',
}

export default function SettingsPage() {
  const { data: accounts, isLoading, error: fetchError } = useLinkedAccounts()
  const unlinkAccount = useUnlinkAccount()
  const deleteAccount = useDeleteAccount()
  const [showDeleteConfirm, setShowDeleteConfirm] = useState(false)
  const [deleteError, setDeleteError] = useState('')

  const handleUnlink = async (provider: string) => {
    if (!accounts || accounts.length <= 1) {
      alert('Cannot unlink your only login method')
      return
    }

    if (!confirm(`Are you sure you want to unlink your ${PROVIDER_NAMES[provider] || provider} account?`)) {
      return
    }

    try {
      await unlinkAccount.mutateAsync(provider)
    } catch (err) {
      alert(getErrorMessage(err))
    }
  }

  const handleDeleteAccount = async () => {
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
        <h1 style={{ marginBottom: '0.5rem' }}>Settings</h1>
        <p style={{ color: '#999', marginBottom: '2rem' }}>
          Manage your account and connected services
        </p>

        {/* Linked Accounts Section */}
        <section style={{ marginBottom: '3rem' }}>
          <h2 style={{ marginBottom: '1rem', fontSize: '1.25rem' }}>Linked Accounts</h2>

          {isLoading && <p>Loading...</p>}

          {fetchError && (
            <p style={{ color: '#ff6666' }}>Failed to load accounts</p>
          )}

          {accounts && (
            <div style={{ display: 'flex', flexDirection: 'column', gap: '0.75rem' }}>
              {accounts.map((account) => (
                <div
                  key={account.provider}
                  style={{
                    display: 'flex',
                    justifyContent: 'space-between',
                    alignItems: 'center',
                    padding: '1rem',
                    background: '#1a1a1a',
                    borderRadius: '8px',
                    borderLeft: `3px solid ${PROVIDER_COLORS[account.provider] || '#666'}`,
                  }}
                >
                  <div>
                    <div style={{ fontWeight: 'bold', marginBottom: '0.25rem' }}>
                      {PROVIDER_NAMES[account.provider] || account.provider}
                    </div>
                    <div style={{ fontSize: '0.875rem', color: '#999' }}>
                      {account.email}
                    </div>
                    <div style={{ fontSize: '0.75rem', color: '#666', marginTop: '0.25rem' }}>
                      Linked: {new Date(account.linkedAt).toLocaleDateString()}
                    </div>
                  </div>
                  <button
                    onClick={() => handleUnlink(account.provider)}
                    disabled={unlinkAccount.isPending || (accounts.length <= 1)}
                    style={{
                      padding: '0.5rem 1rem',
                      border: '1px solid #666',
                      borderRadius: '4px',
                      background: 'transparent',
                      color: accounts.length <= 1 ? '#444' : '#999',
                      cursor: accounts.length <= 1 ? 'not-allowed' : 'pointer',
                      fontSize: '0.875rem',
                    }}
                    title={accounts.length <= 1 ? 'Cannot unlink your only login method' : ''}
                  >
                    {unlinkAccount.isPending ? 'Unlinking...' : 'Unlink'}
                  </button>
                </div>
              ))}
            </div>
          )}

          {accounts && accounts.length < 3 && (
            <div style={{ marginTop: '1rem', padding: '1rem', background: '#1a1a1a', borderRadius: '8px' }}>
              <p style={{ color: '#999', marginBottom: '0.5rem', fontSize: '0.875rem' }}>
                Link additional accounts for easier login:
              </p>
              <div style={{ display: 'flex', gap: '0.5rem' }}>
                {['google', 'kakao', 'naver'].filter(p => !accounts.find(a => a.provider === p)).map(provider => (
                  <a
                    key={provider}
                    href={`${import.meta.env.VITE_API_URL}/auth/${provider}`}
                    style={{
                      padding: '0.5rem 1rem',
                      border: `1px solid ${PROVIDER_COLORS[provider]}`,
                      borderRadius: '4px',
                      color: PROVIDER_COLORS[provider],
                      textDecoration: 'none',
                      fontSize: '0.875rem',
                    }}
                  >
                    Link {PROVIDER_NAMES[provider]}
                  </a>
                ))}
              </div>
            </div>
          )}
        </section>

        {/* Danger Zone */}
        <section>
          <h2 style={{ marginBottom: '1rem', fontSize: '1.25rem', color: '#ff4444' }}>Danger Zone</h2>

          <div
            style={{
              padding: '1.5rem',
              background: '#1a1a1a',
              borderRadius: '8px',
              border: '1px solid #ff4444',
            }}
          >
            <h3 style={{ margin: '0 0 0.5rem', fontSize: '1rem' }}>Delete Account</h3>
            <p style={{ color: '#999', marginBottom: '1rem', fontSize: '0.875rem' }}>
              Once you delete your account, there is no going back. All your data will be permanently deleted.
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
                Delete my account
              </button>
            ) : (
              <div style={{ padding: '1rem', background: '#2a1a1a', borderRadius: '4px' }}>
                <p style={{ marginBottom: '1rem', color: '#ff6666' }}>
                  Are you absolutely sure? This action cannot be undone.
                </p>
                {deleteError && (
                  <p style={{ color: '#ff6666', marginBottom: '1rem', fontSize: '0.875rem' }}>
                    {deleteError}
                  </p>
                )}
                <div style={{ display: 'flex', gap: '0.5rem' }}>
                  <button
                    onClick={handleDeleteAccount}
                    disabled={deleteAccount.isPending}
                    style={{
                      padding: '0.5rem 1rem',
                      border: 'none',
                      borderRadius: '4px',
                      background: '#ff4444',
                      color: '#fff',
                      cursor: 'pointer',
                    }}
                  >
                    {deleteAccount.isPending ? 'Deleting...' : 'Yes, delete my account'}
                  </button>
                  <button
                    onClick={() => setShowDeleteConfirm(false)}
                    style={{
                      padding: '0.5rem 1rem',
                      border: '1px solid #666',
                      borderRadius: '4px',
                      background: 'transparent',
                      color: '#999',
                      cursor: 'pointer',
                    }}
                  >
                    Cancel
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
