import { useState } from 'react'
import ReactMarkdown from 'react-markdown'
import type { Paragraph } from '@/types/api'
import CommentForm from './CommentForm'
import CommentList from './CommentList'

interface ParagraphViewerProps {
  paragraph: Paragraph
  packageId: string
  borderColor: string
  isOwner: boolean
}

export default function ParagraphViewer({
  paragraph,
  packageId,
  borderColor,
  isOwner,
}: ParagraphViewerProps) {
  const [showComments, setShowComments] = useState(false)
  const [showCommentForm, setShowCommentForm] = useState(false)

  return (
    <div
      style={{
        padding: '1rem',
        marginBottom: '0.5rem',
        background: '#1a1a1a',
        borderRadius: '4px',
        borderLeft: `3px solid ${borderColor}`,
      }}
    >
      <div className="markdown-content" style={{ margin: 0 }}>
        <ReactMarkdown>{paragraph.content}</ReactMarkdown>
      </div>
      <div
        style={{
          marginTop: '0.5rem',
          fontSize: '0.75rem',
          color: '#666',
          display: 'flex',
          justifyContent: 'space-between',
          alignItems: 'center',
        }}
      >
        <button
          onClick={() => setShowComments(!showComments)}
          style={{
            padding: '0.25rem 0.5rem',
            border: 'none',
            borderRadius: '4px',
            background: 'transparent',
            color: paragraph.commentCount > 0 ? '#4285F4' : '#666',
            cursor: 'pointer',
            fontSize: '0.75rem',
          }}
        >
          {showComments ? '댓글 숨기기' : `💬 댓글 ${paragraph.commentCount}개`}
        </button>
        {!isOwner && (
          <button
            onClick={() => setShowCommentForm(!showCommentForm)}
            style={{
              padding: '0.25rem 0.5rem',
              border: '1px solid #444',
              borderRadius: '4px',
              background: 'transparent',
              color: '#999',
              cursor: 'pointer',
              fontSize: '0.75rem',
            }}
          >
            {showCommentForm ? '취소' : '댓글 달기'}
          </button>
        )}
      </div>

      {showCommentForm && !isOwner && (
        <div style={{ marginTop: '1rem', paddingTop: '1rem', borderTop: '1px solid #333' }}>
          <CommentForm
            packageId={packageId}
            paragraphId={paragraph.id}
            onSuccess={() => setShowCommentForm(false)}
          />
        </div>
      )}

      {showComments && (
        <div style={{ marginTop: '1rem', paddingTop: '1rem', borderTop: '1px solid #333' }}>
          <CommentList packageId={packageId} paragraphId={paragraph.id} />
        </div>
      )}
    </div>
  )
}
