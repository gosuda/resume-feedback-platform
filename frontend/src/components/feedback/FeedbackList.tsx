import { useFeedback } from '@/hooks/useFeedback'
import type { OverallFeedback, CreateFeedbackRequest } from '@/types/api'

interface FeedbackListProps {
  packageId: string
  targetType?: CreateFeedbackRequest['targetType']
}

const TARGET_LABELS: Record<CreateFeedbackRequest['targetType'], string> = {
  resume: 'Resume',
  cover_letter: 'Cover Letter',
  portfolio: 'Portfolio',
  package: 'Overall Package',
}

function FeedbackItem({ feedback }: { feedback: OverallFeedback }) {
  const formattedDate = new Date(feedback.createdAt).toLocaleDateString('ko-KR', {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })

  return (
    <div
      style={{
        padding: '1rem',
        background: '#2a2a2a',
        borderRadius: '4px',
        marginBottom: '0.5rem',
      }}
    >
      <div
        style={{
          display: 'flex',
          justifyContent: 'space-between',
          alignItems: 'center',
          marginBottom: '0.5rem',
        }}
      >
        <span
          style={{
            fontSize: '0.75rem',
            padding: '0.25rem 0.5rem',
            background: '#444',
            borderRadius: '4px',
            color: '#ccc',
          }}
        >
          {TARGET_LABELS[feedback.targetType]}
        </span>
        <span style={{ fontSize: '0.75rem', color: '#666' }}>{formattedDate}</span>
      </div>
      <p style={{ margin: 0, fontSize: '0.875rem', lineHeight: 1.6, whiteSpace: 'pre-wrap' }}>
        {feedback.content}
      </p>
    </div>
  )
}

export default function FeedbackList({ packageId, targetType }: FeedbackListProps) {
  const { data: feedback, isLoading, error } = useFeedback(packageId, targetType)

  if (isLoading) {
    return <div style={{ color: '#666', fontSize: '0.875rem' }}>총평 불러오는 중...</div>
  }

  if (error) {
    return <div style={{ color: '#ef4444', fontSize: '0.875rem' }}>총평을 불러오지 못했습니다</div>
  }

  if (!feedback || feedback.length === 0) {
    return (
      <div style={{ color: '#666', fontSize: '0.875rem', textAlign: 'center', padding: '1rem' }}>
        아직 총평이 없습니다. 첫 번째 총평을 작성해주세요!
      </div>
    )
  }

  return (
    <div>
      {feedback.map((item) => (
        <FeedbackItem key={item.id} feedback={item} />
      ))}
    </div>
  )
}
