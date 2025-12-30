import { useState } from 'react'

interface MarkdownEditorProps {
  value: string
  onChange: (value: string) => void
  placeholder?: string
  minHeight?: string
}

export default function MarkdownEditor({
  value,
  onChange,
  placeholder = '마크다운으로 작성하세요...',
  minHeight = '300px',
}: MarkdownEditorProps) {
  const [isPreview, setIsPreview] = useState(false)

  return (
    <div
      style={{
        border: '1px solid #444',
        borderRadius: '4px',
        overflow: 'hidden',
      }}
    >
      <div
        style={{
          display: 'flex',
          borderBottom: '1px solid #444',
          background: '#2a2a2a',
        }}
      >
        <button
          type="button"
          onClick={() => setIsPreview(false)}
          style={{
            padding: '0.5rem 1rem',
            border: 'none',
            background: !isPreview ? '#444' : 'transparent',
            color: 'inherit',
            cursor: 'pointer',
          }}
        >
          편집
        </button>
        <button
          type="button"
          onClick={() => setIsPreview(true)}
          style={{
            padding: '0.5rem 1rem',
            border: 'none',
            background: isPreview ? '#444' : 'transparent',
            color: 'inherit',
            cursor: 'pointer',
          }}
        >
          미리보기
        </button>
      </div>

      {isPreview ? (
        <div
          style={{
            padding: '1rem',
            minHeight,
            whiteSpace: 'pre-wrap',
          }}
        >
          {value || '내용이 없습니다.'}
        </div>
      ) : (
        <textarea
          value={value}
          onChange={(e) => onChange(e.target.value)}
          placeholder={placeholder}
          style={{
            width: '100%',
            minHeight,
            padding: '1rem',
            border: 'none',
            background: '#1a1a1a',
            color: 'inherit',
            fontFamily: 'monospace',
            fontSize: '14px',
            resize: 'vertical',
          }}
        />
      )}
    </div>
  )
}
