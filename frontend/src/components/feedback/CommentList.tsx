import { useComments } from '@/hooks/useComments'
import type { Comment } from '@/types/api'

interface CommentListProps {
  packageId: string
  paragraphId: string
}

function CommentItem({ comment }: { comment: Comment }) {
  const formattedDate = new Date(comment.createdAt).toLocaleDateString('ko-KR', {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })

  return (
    <div
      style={{
        padding: '0.75rem',
        background: '#252525',
        borderRadius: '4px',
        marginBottom: '0.5rem',
      }}
    >
      <p style={{ margin: 0, fontSize: '0.875rem', lineHeight: 1.5, whiteSpace: 'pre-wrap' }}>
        {comment.content}
      </p>
      <span style={{ display: 'block', marginTop: '0.5rem', fontSize: '0.7rem', color: '#666' }}>
        {formattedDate}
      </span>
    </div>
  )
}

export default function CommentList({ packageId, paragraphId }: CommentListProps) {
  const { data: comments, isLoading, error } = useComments(packageId, paragraphId)

  if (isLoading) {
    return <div style={{ color: '#666', fontSize: '0.875rem' }}>댓글 불러오는 중...</div>
  }

  if (error) {
    return <div style={{ color: '#ef4444', fontSize: '0.875rem' }}>댓글을 불러오지 못했습니다</div>
  }

  if (!comments || comments.length === 0) {
    return (
      <div style={{ color: '#666', fontSize: '0.875rem', textAlign: 'center', padding: '0.5rem' }}>
        아직 댓글이 없습니다
      </div>
    )
  }

  return (
    <div>
      {comments.map((comment) => (
        <CommentItem key={comment.id} comment={comment} />
      ))}
    </div>
  )
}
