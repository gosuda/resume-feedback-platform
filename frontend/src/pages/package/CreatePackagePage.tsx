import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import Header from '@/components/common/Header'
import MarkdownEditor from '@/components/editor/MarkdownEditor'
import PrivacyWarning from '@/components/common/PrivacyWarning'
import ConsentForm from '@/components/common/ConsentForm'
import ConfirmationAlert from '@/components/common/ConfirmationAlert'
import { useCreatePackage } from '@/hooks/usePackages'
import { getErrorMessage } from '@/services/api'

export default function CreatePackagePage() {
  const navigate = useNavigate()
  const createPackage = useCreatePackage()

  const [title, setTitle] = useState('')
  const [resumeContent, setResumeContent] = useState('')
  const [coverLetterContent, setCoverLetterContent] = useState('')
  const [portfolioUrl, setPortfolioUrl] = useState('')
  const [portfolioDescription, setPortfolioDescription] = useState('')

  const [consents, setConsents] = useState({
    termsOfService: false,
    privacyPolicy: false,
    thirdPartyDisclosure: false,
  })

  const [showPrivacyWarning, setShowPrivacyWarning] = useState(true)
  const [showConfirmation, setShowConfirmation] = useState(false)
  const [error, setError] = useState('')

  const hasAnyDocument = resumeContent.trim() || coverLetterContent.trim() || portfolioUrl.trim()
  const allConsentsAccepted =
    consents.termsOfService && consents.privacyPolicy && consents.thirdPartyDisclosure
  const canSubmit = hasAnyDocument && allConsentsAccepted && !createPackage.isPending

  const handleSubmitClick = () => {
    if (!hasAnyDocument) {
      setError('이력서, 자기소개서, 포트폴리오 중 하나 이상을 작성해주세요.')
      return
    }
    if (!allConsentsAccepted) {
      setError('모든 동의 사항에 체크해주세요.')
      return
    }
    setError('')
    setShowConfirmation(true)
  }

  const handleConfirmSubmit = async () => {
    setShowConfirmation(false)
    try {
      await createPackage.mutateAsync({
        title: title.trim() || undefined,
        resume: resumeContent.trim() ? { content: resumeContent.trim() } : undefined,
        coverLetter: coverLetterContent.trim() ? { content: coverLetterContent.trim() } : undefined,
        portfolio: portfolioUrl.trim()
          ? { url: portfolioUrl.trim(), description: portfolioDescription.trim() || undefined }
          : undefined,
        consents,
      })
      navigate('/my-packages')
    } catch (err) {
      setError(getErrorMessage(err))
    }
  }

  return (
    <div>
      <Header />
      <main style={{ padding: '1rem', maxWidth: '800px', margin: '0 auto' }}>
        <h1>지원서 세트 작성</h1>
        <p style={{ color: '#999', marginBottom: '1.5rem' }}>
          이력서, 자기소개서, 포트폴리오를 작성하고 피드백을 요청하세요.
          <br />
          최소 하나의 서류를 작성해야 합니다.
        </p>

        {showPrivacyWarning && <PrivacyWarning onDismiss={() => setShowPrivacyWarning(false)} />}

        <div style={{ marginBottom: '1.5rem' }}>
          <label style={{ display: 'block', marginBottom: '0.5rem', fontWeight: 'bold' }}>
            제목 (선택)
          </label>
          <input
            type="text"
            value={title}
            onChange={(e) => setTitle(e.target.value)}
            placeholder="예: 프론트엔드 개발자 지원서"
            maxLength={200}
            style={{
              width: '100%',
              padding: '0.75rem',
              border: '1px solid #444',
              borderRadius: '4px',
              background: '#1a1a1a',
              color: 'inherit',
              fontSize: '1rem',
            }}
          />
        </div>

        <div style={{ marginBottom: '1.5rem' }}>
          <label style={{ display: 'block', marginBottom: '0.5rem', fontWeight: 'bold' }}>
            이력서 (선택)
          </label>
          <MarkdownEditor
            value={resumeContent}
            onChange={setResumeContent}
            placeholder="이력서 내용을 마크다운으로 작성하세요..."
            minHeight="200px"
          />
        </div>

        <div style={{ marginBottom: '1.5rem' }}>
          <label style={{ display: 'block', marginBottom: '0.5rem', fontWeight: 'bold' }}>
            자기소개서 (선택)
          </label>
          <MarkdownEditor
            value={coverLetterContent}
            onChange={setCoverLetterContent}
            placeholder="자기소개서 내용을 마크다운으로 작성하세요..."
            minHeight="200px"
          />
        </div>

        <div style={{ marginBottom: '1.5rem' }}>
          <label style={{ display: 'block', marginBottom: '0.5rem', fontWeight: 'bold' }}>
            포트폴리오 URL (선택)
          </label>
          <input
            type="url"
            value={portfolioUrl}
            onChange={(e) => setPortfolioUrl(e.target.value)}
            placeholder="https://github.com/username 또는 포트폴리오 사이트 URL"
            style={{
              width: '100%',
              padding: '0.75rem',
              border: '1px solid #444',
              borderRadius: '4px',
              background: '#1a1a1a',
              color: 'inherit',
              fontSize: '1rem',
              marginBottom: '0.5rem',
            }}
          />
          <textarea
            value={portfolioDescription}
            onChange={(e) => setPortfolioDescription(e.target.value)}
            placeholder="포트폴리오에 대한 간단한 설명 (선택)"
            style={{
              width: '100%',
              padding: '0.75rem',
              border: '1px solid #444',
              borderRadius: '4px',
              background: '#1a1a1a',
              color: 'inherit',
              fontSize: '1rem',
              minHeight: '80px',
              resize: 'vertical',
            }}
          />
        </div>

        <ConsentForm consents={consents} onChange={setConsents} />

        {error && (
          <div
            style={{
              marginTop: '1rem',
              padding: '0.75rem',
              background: '#4a1a1a',
              border: '1px solid #8b0000',
              borderRadius: '4px',
              color: '#ff6666',
            }}
          >
            {error}
          </div>
        )}

        <div style={{ marginTop: '1.5rem', display: 'flex', gap: '1rem' }}>
          <button
            onClick={() => navigate(-1)}
            style={{
              padding: '0.75rem 1.5rem',
              border: '1px solid #666',
              borderRadius: '4px',
              background: 'transparent',
              color: 'inherit',
              cursor: 'pointer',
              fontSize: '1rem',
            }}
          >
            취소
          </button>
          <button
            onClick={handleSubmitClick}
            disabled={!canSubmit}
            style={{
              padding: '0.75rem 1.5rem',
              border: 'none',
              borderRadius: '4px',
              background: canSubmit ? '#4285F4' : '#444',
              color: '#fff',
              cursor: canSubmit ? 'pointer' : 'not-allowed',
              fontSize: '1rem',
            }}
          >
            {createPackage.isPending ? '제출 중...' : '피드백 요청하기'}
          </button>
        </div>

        <ConfirmationAlert
          isOpen={showConfirmation}
          title="개인정보 확인"
          message={`작성하신 내용에 개인정보가 포함되어 있지 않은지 다시 한번 확인해주세요.\n\n제출하시면 다른 사용자들에게 익명으로 공개됩니다.`}
          confirmText="확인 후 제출"
          cancelText="다시 확인"
          onConfirm={handleConfirmSubmit}
          onCancel={() => setShowConfirmation(false)}
        />
      </main>
    </div>
  )
}
