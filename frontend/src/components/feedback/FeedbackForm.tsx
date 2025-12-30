import { useState } from 'react'
import { useCreateFeedback } from '@/hooks/useFeedback'
import { getErrorMessage } from '@/services/api'
import type { CreateFeedbackRequest } from '@/types/api'

interface FeedbackFormProps {
  packageId: string
  targetType: CreateFeedbackRequest['targetType']
  targetId?: string
  onSuccess?: () => void
}

const TARGET_LABELS: Record<CreateFeedbackRequest['targetType'], string> = {
  resume: 'Resume',
  cover_letter: 'Cover Letter',
  portfolio: 'Portfolio',
  package: 'Overall Package',
}

export default function FeedbackForm({
  packageId,
  targetType,
  targetId,
  onSuccess,
}: FeedbackFormProps) {
  const [content, setContent] = useState('')
  const [error, setError] = useState('')
  const createFeedback = useCreateFeedback(packageId)

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setError('')

    if (content.length < 50) {
      setError('Feedback must be at least 50 characters')
      return
    }

    try {
      await createFeedback.mutateAsync({
        targetType,
        targetId,
        content,
      })
      setContent('')
      onSuccess?.()
    } catch (err) {
      setError(getErrorMessage(err))
    }
  }

  return (
    <form onSubmit={handleSubmit} style={{ display: 'flex', flexDirection: 'column', gap: '0.75rem' }}>
      <h4 style={{ margin: 0, fontSize: '1rem', fontWeight: 600 }}>
        {TARGET_LABELS[targetType]} 총평 작성
      </h4>
      <textarea
        value={content}
        onChange={(e) => setContent(e.target.value)}
        placeholder="상세한 피드백을 작성해주세요 (최소 50자)..."
        rows={5}
        disabled={createFeedback.isPending}
        style={{
          width: '100%',
          padding: '0.75rem',
          border: '1px solid #444',
          borderRadius: '4px',
          background: '#2a2a2a',
          color: '#fff',
          fontSize: '0.875rem',
          resize: 'vertical',
          minHeight: '120px',
          boxSizing: 'border-box',
        }}
      />
      {error && (
        <p style={{ margin: 0, color: '#ef4444', fontSize: '0.75rem' }}>{error}</p>
      )}
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
        <span style={{ fontSize: '0.75rem', color: content.length >= 50 ? '#22c55e' : '#666' }}>
          {content.length}/50 min
        </span>
        <button
          type="submit"
          disabled={createFeedback.isPending || content.length < 50}
          style={{
            padding: '0.5rem 1rem',
            border: 'none',
            borderRadius: '4px',
            background: content.length >= 50 ? '#4285F4' : '#444',
            color: content.length >= 50 ? '#fff' : '#888',
            fontSize: '0.875rem',
            cursor: content.length >= 50 ? 'pointer' : 'not-allowed',
            opacity: createFeedback.isPending ? 0.7 : 1,
          }}
        >
          {createFeedback.isPending ? '제출 중...' : '총평 제출'}
        </button>
      </div>
    </form>
  )
}
