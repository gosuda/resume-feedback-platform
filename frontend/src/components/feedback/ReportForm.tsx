import { useState } from 'react'
import { useCreateReport } from '@/hooks/useReport'
import { getErrorMessage } from '@/services/api'
import type { CreateReportRequest } from '@/types/api'

interface ReportFormProps {
  targetType: CreateReportRequest['targetType']
  targetId: string
  onSuccess?: () => void
  onCancel?: () => void
}

const REASONS: Array<{ value: CreateReportRequest['reason']; label: string }> = [
  { value: 'spam', label: 'Spam' },
  { value: 'harassment', label: 'Harassment' },
  { value: 'inappropriate', label: 'Inappropriate content' },
  { value: 'personal_info', label: 'Contains personal information' },
  { value: 'other', label: 'Other' },
]

export default function ReportForm({
  targetType,
  targetId,
  onSuccess,
  onCancel,
}: ReportFormProps) {
  const [reason, setReason] = useState<CreateReportRequest['reason'] | ''>('')
  const [description, setDescription] = useState('')
  const [error, setError] = useState('')
  const createReport = useCreateReport()

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setError('')

    if (!reason) {
      setError('Please select a reason')
      return
    }

    if (reason === 'other' && description.length < 10) {
      setError('Please provide a description (min 10 characters)')
      return
    }

    try {
      await createReport.mutateAsync({
        targetType,
        targetId,
        reason,
        description: description || undefined,
      })
      onSuccess?.()
    } catch (err) {
      setError(getErrorMessage(err))
    }
  }

  return (
    <form onSubmit={handleSubmit} className="report-form">
      <h4 style={{ marginBottom: '1rem' }}>Report Content</h4>

      <div style={{ marginBottom: '1rem' }}>
        <label style={{ display: 'block', marginBottom: '0.5rem', color: '#999' }}>
          Reason for reporting
        </label>
        {REASONS.map((r) => (
          <label
            key={r.value}
            style={{
              display: 'flex',
              alignItems: 'center',
              marginBottom: '0.5rem',
              cursor: 'pointer',
            }}
          >
            <input
              type="radio"
              name="reason"
              value={r.value}
              checked={reason === r.value}
              onChange={(e) => setReason(e.target.value as CreateReportRequest['reason'])}
              style={{ marginRight: '0.5rem' }}
            />
            {r.label}
          </label>
        ))}
      </div>

      {reason === 'other' && (
        <div style={{ marginBottom: '1rem' }}>
          <textarea
            value={description}
            onChange={(e) => setDescription(e.target.value)}
            placeholder="Please describe the issue..."
            rows={3}
            style={{
              width: '100%',
              padding: '0.5rem',
              border: '1px solid #444',
              borderRadius: '4px',
              background: '#1a1a1a',
              color: 'inherit',
              fontSize: '0.875rem',
              resize: 'vertical',
            }}
          />
        </div>
      )}

      {error && <p style={{ color: '#ff6666', marginBottom: '1rem', fontSize: '0.875rem' }}>{error}</p>}

      <div style={{ display: 'flex', gap: '0.5rem' }}>
        <button
          type="submit"
          disabled={createReport.isPending || !reason}
          style={{
            flex: 1,
            padding: '0.5rem 1rem',
            border: 'none',
            borderRadius: '4px',
            background: '#ff4444',
            color: '#fff',
            cursor: 'pointer',
            opacity: createReport.isPending || !reason ? 0.5 : 1,
          }}
        >
          {createReport.isPending ? 'Submitting...' : 'Submit Report'}
        </button>
        <button
          type="button"
          onClick={onCancel}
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
    </form>
  )
}
