import { Link } from 'react-router-dom'
import Header from '@/components/common/Header'
import { useGivenFeedback } from '@/hooks/useProfile'

export default function GivenFeedbackPage() {
  const { data, isLoading, error } = useGivenFeedback()

  const hasNoFeedback = data && data.comments.length === 0 && data.feedback.length === 0

  return (
    <div>
      <Header />
      <main style={{ padding: '1rem', maxWidth: '800px', margin: '0 auto' }}>
        <h1 style={{ marginBottom: '1rem' }}>Given Feedback</h1>
        <p style={{ color: '#999', marginBottom: '2rem' }}>
          Feedback and comments you have given to others
        </p>

        {isLoading && <p>Loading...</p>}

        {error && (
          <p style={{ color: '#ff6666' }}>Failed to load feedback</p>
        )}

        {hasNoFeedback && (
          <div style={{ textAlign: 'center', padding: '2rem', color: '#666' }}>
            <p>You haven't given any feedback yet.</p>
            <p style={{ marginTop: '0.5rem' }}>
              <Link to="/feed" style={{ color: '#4285F4' }}>
                Browse the feed
              </Link>{' '}
              to start helping others!
            </p>
          </div>
        )}

        {data && data.feedback.length > 0 && (
          <section style={{ marginBottom: '2rem' }}>
            <h2 style={{ marginBottom: '1rem', fontSize: '1.25rem' }}>
              Overall Feedback ({data.feedback.length})
            </h2>
            {data.feedback.map((fb) => (
              <div
                key={fb.id}
                style={{
                  padding: '1rem',
                  marginBottom: '0.75rem',
                  background: '#1a1a1a',
                  borderRadius: '8px',
                  borderLeft: '3px solid #9B59B6',
                }}
              >
                <div style={{ display: 'flex', justifyContent: 'space-between', fontSize: '0.75rem', color: '#666', marginBottom: '0.5rem' }}>
                  <span style={{ textTransform: 'capitalize' }}>{fb.targetType.replace('_', ' ')}</span>
                  <span>{new Date(fb.createdAt).toLocaleDateString()}</span>
                </div>
                <p style={{ margin: 0 }}>{fb.content}</p>
              </div>
            ))}
          </section>
        )}

        {data && data.comments.length > 0 && (
          <section>
            <h2 style={{ marginBottom: '1rem', fontSize: '1.25rem' }}>
              Comments ({data.comments.length})
            </h2>
            {data.comments.map((comment) => (
              <div
                key={comment.id}
                style={{
                  padding: '1rem',
                  marginBottom: '0.75rem',
                  background: '#1a1a1a',
                  borderRadius: '8px',
                  borderLeft: '3px solid #4285F4',
                }}
              >
                <div style={{ fontSize: '0.75rem', color: '#666', marginBottom: '0.5rem' }}>
                  {new Date(comment.createdAt).toLocaleDateString()}
                </div>
                <p style={{ margin: 0 }}>{comment.content}</p>
              </div>
            ))}
          </section>
        )}
      </main>
    </div>
  )
}
