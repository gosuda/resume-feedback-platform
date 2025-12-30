import { Link } from 'react-router-dom'
import Header from '@/components/common/Header'
import { useReceivedFeedback } from '@/hooks/useProfile'

export default function ReceivedFeedbackPage() {
  const { data: packages, isLoading, error } = useReceivedFeedback()

  return (
    <div>
      <Header />
      <main style={{ padding: '1rem', maxWidth: '800px', margin: '0 auto' }}>
        <h1 style={{ marginBottom: '1rem' }}>Received Feedback</h1>
        <p style={{ color: '#999', marginBottom: '2rem' }}>
          Feedback received on your application packages
        </p>

        {isLoading && <p>Loading...</p>}

        {error && (
          <p style={{ color: '#ff6666' }}>Failed to load feedback</p>
        )}

        {packages && packages.length === 0 && (
          <div style={{ textAlign: 'center', padding: '2rem', color: '#666' }}>
            <p>No feedback received yet.</p>
            <p style={{ marginTop: '0.5rem' }}>
              <Link to="/packages/create" style={{ color: '#4285F4' }}>
                Create a package
              </Link>{' '}
              to start receiving feedback!
            </p>
          </div>
        )}

        {packages && packages.map((pkg) => (
          <div
            key={pkg.packageId}
            style={{
              marginBottom: '2rem',
              padding: '1.5rem',
              background: '#1a1a1a',
              borderRadius: '8px',
            }}
          >
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '1rem' }}>
              <h2 style={{ margin: 0 }}>{pkg.packageTitle || 'Untitled Package'}</h2>
              <Link
                to={`/packages/${pkg.packageId}`}
                style={{ color: '#4285F4', fontSize: '0.875rem' }}
              >
                View Package
              </Link>
            </div>

            {pkg.feedback.length > 0 && (
              <div style={{ marginBottom: '1rem' }}>
                <h3 style={{ fontSize: '1rem', color: '#999', marginBottom: '0.5rem' }}>
                  Overall Feedback ({pkg.feedback.length})
                </h3>
                {pkg.feedback.map((fb) => (
                  <div
                    key={fb.id}
                    style={{
                      padding: '0.75rem',
                      marginBottom: '0.5rem',
                      background: '#242424',
                      borderRadius: '4px',
                      borderLeft: '3px solid #9B59B6',
                    }}
                  >
                    <div style={{ display: 'flex', justifyContent: 'space-between', fontSize: '0.75rem', color: '#666', marginBottom: '0.5rem' }}>
                      <span>{fb.targetType.replace('_', ' ')}</span>
                      <span>{new Date(fb.createdAt).toLocaleDateString()}</span>
                    </div>
                    <p style={{ margin: 0 }}>{fb.content}</p>
                  </div>
                ))}
              </div>
            )}

            {pkg.comments.length > 0 && (
              <div>
                <h3 style={{ fontSize: '1rem', color: '#999', marginBottom: '0.5rem' }}>
                  Comments ({pkg.comments.length})
                </h3>
                {pkg.comments.map((comment) => (
                  <div
                    key={comment.id}
                    style={{
                      padding: '0.75rem',
                      marginBottom: '0.5rem',
                      background: '#242424',
                      borderRadius: '4px',
                      borderLeft: '3px solid #4285F4',
                    }}
                  >
                    <div style={{ fontSize: '0.75rem', color: '#666', marginBottom: '0.5rem' }}>
                      {new Date(comment.createdAt).toLocaleDateString()}
                    </div>
                    <p style={{ margin: 0 }}>{comment.content}</p>
                  </div>
                ))}
              </div>
            )}
          </div>
        ))}
      </main>
    </div>
  )
}
