import { useState } from 'react'
import { useCreateComment } from '@/hooks/useComments'
import { getErrorMessage } from '@/services/api'

interface CommentFormProps {
  packageId: string
  paragraphId: string
  onSuccess?: () => void
}

export default function CommentForm({ packageId, paragraphId, onSuccess }: CommentFormProps) {
  const [content, setContent] = useState('')
  const [error, setError] = useState('')
  const createComment = useCreateComment(packageId, paragraphId)

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setError('')

    if (content.length < 5) {
      setError('Comment must be at least 5 characters')
      return
    }

    try {
      await createComment.mutateAsync({ content })
      setContent('')
      onSuccess?.()
    } catch (err) {
      setError(getErrorMessage(err))
    }
  }

  return (
    <form onSubmit={handleSubmit} style={{ display: 'flex', flexDirection: 'column', gap: '0.5rem' }}>
      <textarea
        value={content}
        onChange={(e) => setContent(e.target.value)}
        placeholder="피드백을 작성해주세요 (최소 5자)..."
        rows={3}
        disabled={createComment.isPending}
        style={{
          width: '100%',
          padding: '0.75rem',
          border: '1px solid #444',
          borderRadius: '4px',
          background: '#2a2a2a',
          color: '#fff',
          fontSize: '0.875rem',
          resize: 'vertical',
          minHeight: '80px',
          boxSizing: 'border-box',
        }}
      />
      {error && (
        <p style={{ margin: 0, color: '#ef4444', fontSize: '0.75rem' }}>{error}</p>
      )}
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
        <span style={{ fontSize: '0.75rem', color: content.length >= 5 ? '#22c55e' : '#666' }}>
          {content.length}/5 min
        </span>
        <button
          type="submit"
          disabled={createComment.isPending || content.length < 5}
          style={{
            padding: '0.5rem 1rem',
            border: 'none',
            borderRadius: '4px',
            background: content.length >= 5 ? '#4285F4' : '#444',
            color: content.length >= 5 ? '#fff' : '#888',
            fontSize: '0.875rem',
            cursor: content.length >= 5 ? 'pointer' : 'not-allowed',
            opacity: createComment.isPending ? 0.7 : 1,
          }}
        >
          {createComment.isPending ? '등록 중...' : '댓글 등록'}
        </button>
      </div>
    </form>
  )
}
