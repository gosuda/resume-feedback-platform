import { useState } from 'react'
import { useParams, Link } from 'react-router-dom'
import Header from '@/components/common/Header'
import { usePackageDetail } from '@/hooks/usePackages'
import ParagraphViewer from '@/components/feedback/ParagraphViewer'
import FeedbackForm from '@/components/feedback/FeedbackForm'
import FeedbackList from '@/components/feedback/FeedbackList'
import type { CreateFeedbackRequest } from '@/types/api'

export default function PackageDetailPage() {
  const { id } = useParams<{ id: string }>()
  const { data: pkg, isLoading, isError } = usePackageDetail(id)
  const [showFeedbackForm, setShowFeedbackForm] = useState(false)
  const [feedbackTarget, setFeedbackTarget] = useState<CreateFeedbackRequest['targetType']>('package')

  if (isLoading) {
    return (
      <div>
        <Header />
        <main style={{ padding: '1rem', maxWidth: '800px', margin: '0 auto' }}>
          <p>Loading...</p>
        </main>
      </div>
    )
  }

  if (isError || !pkg || !id) {
    return (
      <div>
        <Header />
        <main style={{ padding: '1rem', maxWidth: '800px', margin: '0 auto' }}>
          <p style={{ color: '#ff6666' }}>Failed to load application package.</p>
          <Link to="/feed" style={{ color: '#4285F4' }}>
            Return to Feed
          </Link>
        </main>
      </div>
    )
  }

  const handleFeedbackClick = (type: CreateFeedbackRequest['targetType']) => {
    setFeedbackTarget(type)
    setShowFeedbackForm(true)
  }

  return (
    <div>
      <Header />
      <main style={{ padding: '1rem', maxWidth: '800px', margin: '0 auto' }}>
        <div style={{ marginBottom: '1.5rem' }}>
          <Link to="/feed" style={{ color: '#4285F4', textDecoration: 'none' }}>
            ← Return to Feed
          </Link>
        </div>

        <h1 style={{ marginBottom: '0.5rem' }}>{pkg.title || 'Untitled'}</h1>
        <p style={{ color: '#666', marginBottom: '1.5rem', fontSize: '0.875rem' }}>
          Created: {new Date(pkg.createdAt).toLocaleDateString()} | Expires:{' '}
          {new Date(pkg.expiresAt).toLocaleDateString()}
          {pkg.isOwner && <span style={{ color: '#4285F4', marginLeft: '1rem' }}>(Your Package)</span>}
        </p>

        {pkg.resume && (
          <section style={{ marginBottom: '2rem' }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '1rem', borderBottom: '1px solid #444', paddingBottom: '0.5rem' }}>
              <h2 style={{ margin: 0 }}>Resume</h2>
              {!pkg.isOwner && (
                <button
                  onClick={() => handleFeedbackClick('resume')}
                  style={{
                    padding: '0.25rem 0.5rem',
                    border: '1px solid #4285F4',
                    borderRadius: '4px',
                    background: 'transparent',
                    color: '#4285F4',
                    cursor: 'pointer',
                    fontSize: '0.75rem',
                  }}
                >
                  Give Feedback
                </button>
              )}
            </div>
            {pkg.resume.paragraphs.map((para) => (
              <ParagraphViewer
                key={para.id}
                paragraph={para}
                packageId={id}
                borderColor="#4285F4"
                isOwner={pkg.isOwner}
              />
            ))}
          </section>
        )}

        {pkg.coverLetter && (
          <section style={{ marginBottom: '2rem' }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '1rem', borderBottom: '1px solid #444', paddingBottom: '0.5rem' }}>
              <h2 style={{ margin: 0 }}>Cover Letter</h2>
              {!pkg.isOwner && (
                <button
                  onClick={() => handleFeedbackClick('cover_letter')}
                  style={{
                    padding: '0.25rem 0.5rem',
                    border: '1px solid #03C75A',
                    borderRadius: '4px',
                    background: 'transparent',
                    color: '#03C75A',
                    cursor: 'pointer',
                    fontSize: '0.75rem',
                  }}
                >
                  Give Feedback
                </button>
              )}
            </div>
            {pkg.coverLetter.paragraphs.map((para) => (
              <ParagraphViewer
                key={para.id}
                paragraph={para}
                packageId={id}
                borderColor="#03C75A"
                isOwner={pkg.isOwner}
              />
            ))}
          </section>
        )}

        {pkg.portfolio && (
          <section style={{ marginBottom: '2rem' }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '1rem', borderBottom: '1px solid #444', paddingBottom: '0.5rem' }}>
              <h2 style={{ margin: 0 }}>Portfolio</h2>
              {!pkg.isOwner && (
                <button
                  onClick={() => handleFeedbackClick('portfolio')}
                  style={{
                    padding: '0.25rem 0.5rem',
                    border: '1px solid #FEE500',
                    borderRadius: '4px',
                    background: 'transparent',
                    color: '#FEE500',
                    cursor: 'pointer',
                    fontSize: '0.75rem',
                  }}
                >
                  Give Feedback
                </button>
              )}
            </div>
            <div
              style={{
                padding: '1rem',
                background: '#1a1a1a',
                borderRadius: '4px',
                borderLeft: '3px solid #FEE500',
              }}
            >
              <a
                href={pkg.portfolio.url}
                target="_blank"
                rel="noopener noreferrer"
                style={{ color: '#4285F4', wordBreak: 'break-all' }}
              >
                {pkg.portfolio.url}
              </a>
              {pkg.portfolio.description && (
                <p style={{ margin: '0.5rem 0 0', color: '#999' }}>{pkg.portfolio.description}</p>
              )}
            </div>
          </section>
        )}

        {/* Feedback Section */}
        <section style={{ marginBottom: '2rem' }}>
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '1rem', borderBottom: '1px solid #444', paddingBottom: '0.5rem' }}>
            <h2 style={{ margin: 0 }}>Feedback</h2>
            {!pkg.isOwner && (
              <button
                onClick={() => handleFeedbackClick('package')}
                style={{
                  padding: '0.25rem 0.5rem',
                  border: '1px solid #9B59B6',
                  borderRadius: '4px',
                  background: 'transparent',
                  color: '#9B59B6',
                  cursor: 'pointer',
                  fontSize: '0.75rem',
                }}
              >
                Overall Feedback
              </button>
            )}
          </div>

          <FeedbackList packageId={id} />
        </section>

        {/* Feedback Form Modal */}
        {showFeedbackForm && !pkg.isOwner && (
          <div
            style={{
              position: 'fixed',
              top: 0,
              left: 0,
              right: 0,
              bottom: 0,
              background: 'rgba(0, 0, 0, 0.8)',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              zIndex: 1000,
            }}
            onClick={() => setShowFeedbackForm(false)}
          >
            <div
              style={{
                background: '#242424',
                padding: '2rem',
                borderRadius: '8px',
                maxWidth: '500px',
                width: '90%',
              }}
              onClick={(e) => e.stopPropagation()}
            >
              <FeedbackForm
                packageId={id}
                targetType={feedbackTarget}
                onSuccess={() => setShowFeedbackForm(false)}
              />
              <button
                onClick={() => setShowFeedbackForm(false)}
                style={{
                  marginTop: '1rem',
                  padding: '0.5rem 1rem',
                  border: '1px solid #666',
                  borderRadius: '4px',
                  background: 'transparent',
                  color: '#999',
                  cursor: 'pointer',
                  width: '100%',
                }}
              >
                Cancel
              </button>
            </div>
          </div>
        )}
      </main>
    </div>
  )
}
