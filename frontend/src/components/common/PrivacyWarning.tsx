interface PrivacyWarningProps {
  onDismiss?: () => void
}

export default function PrivacyWarning({ onDismiss }: PrivacyWarningProps) {
  return (
    <div
      style={{
        padding: '1rem',
        marginBottom: '1rem',
        background: '#3a2a00',
        border: '1px solid #664400',
        borderRadius: '4px',
      }}
    >
      <h3 style={{ margin: '0 0 0.5rem', color: '#ffcc00' }}>
        ⚠️ 개인정보 확인 안내
      </h3>
      <p style={{ margin: '0 0 0.5rem', fontSize: '0.9rem' }}>
        작성하시는 내용에 다음과 같은 개인정보가 포함되어 있는지 확인해주세요:
      </p>
      <ul style={{ margin: '0.5rem 0', paddingLeft: '1.5rem', fontSize: '0.9rem' }}>
        <li>실명, 주민등록번호, 전화번호</li>
        <li>주소, 이메일 등 연락처 정보</li>
        <li>회사명, 학교명 등 식별 가능한 정보</li>
        <li>사진, 프로필 이미지 등</li>
      </ul>
      <p style={{ margin: '0.5rem 0 0', fontSize: '0.85rem', color: '#999' }}>
        개인정보가 포함된 경우 삭제하거나 익명화하여 작성해주세요.
        <br />
        작성된 내용은 다른 사용자들에게 익명으로 공개됩니다.
      </p>
      {onDismiss && (
        <button
          onClick={onDismiss}
          style={{
            marginTop: '0.5rem',
            padding: '0.25rem 0.5rem',
            border: '1px solid #664400',
            borderRadius: '4px',
            background: 'transparent',
            color: '#ffcc00',
            cursor: 'pointer',
            fontSize: '0.85rem',
          }}
        >
          확인했습니다
        </button>
      )}
    </div>
  )
}
