interface ConsentFormProps {
  consents: {
    termsOfService: boolean
    privacyPolicy: boolean
    thirdPartyDisclosure: boolean
  }
  onChange: (consents: {
    termsOfService: boolean
    privacyPolicy: boolean
    thirdPartyDisclosure: boolean
  }) => void
}

export default function ConsentForm({ consents, onChange }: ConsentFormProps) {
  const handleChange = (key: keyof typeof consents) => {
    onChange({
      ...consents,
      [key]: !consents[key],
    })
  }

  const allChecked =
    consents.termsOfService && consents.privacyPolicy && consents.thirdPartyDisclosure

  const handleCheckAll = () => {
    const newValue = !allChecked
    onChange({
      termsOfService: newValue,
      privacyPolicy: newValue,
      thirdPartyDisclosure: newValue,
    })
  }

  return (
    <div
      style={{
        padding: '1rem',
        border: '1px solid #444',
        borderRadius: '4px',
        marginTop: '1rem',
      }}
    >
      <h3 style={{ margin: '0 0 1rem' }}>동의 사항</h3>

      <div style={{ marginBottom: '0.75rem' }}>
        <label style={{ display: 'flex', alignItems: 'center', gap: '0.5rem', cursor: 'pointer' }}>
          <input type="checkbox" checked={allChecked} onChange={handleCheckAll} />
          <strong>전체 동의</strong>
        </label>
      </div>

      <hr style={{ border: 'none', borderTop: '1px solid #444', margin: '0.75rem 0' }} />

      <div style={{ marginBottom: '0.5rem' }}>
        <label
          style={{
            display: 'flex',
            alignItems: 'flex-start',
            gap: '0.5rem',
            cursor: 'pointer',
          }}
        >
          <input
            type="checkbox"
            checked={consents.termsOfService}
            onChange={() => handleChange('termsOfService')}
            style={{ marginTop: '2px' }}
          />
          <span>
            <strong>[필수]</strong> 서비스 이용약관에 동의합니다.
          </span>
        </label>
      </div>

      <div style={{ marginBottom: '0.5rem' }}>
        <label
          style={{
            display: 'flex',
            alignItems: 'flex-start',
            gap: '0.5rem',
            cursor: 'pointer',
          }}
        >
          <input
            type="checkbox"
            checked={consents.privacyPolicy}
            onChange={() => handleChange('privacyPolicy')}
            style={{ marginTop: '2px' }}
          />
          <span>
            <strong>[필수]</strong> 개인정보 처리방침에 동의합니다.
          </span>
        </label>
      </div>

      <div>
        <label
          style={{
            display: 'flex',
            alignItems: 'flex-start',
            gap: '0.5rem',
            cursor: 'pointer',
          }}
        >
          <input
            type="checkbox"
            checked={consents.thirdPartyDisclosure}
            onChange={() => handleChange('thirdPartyDisclosure')}
            style={{ marginTop: '2px' }}
          />
          <span>
            <strong>[필수]</strong> 제3자 정보 제공에 동의합니다.
            <br />
            <small style={{ color: '#999' }}>
              작성하신 내용이 다른 사용자에게 익명으로 공개됩니다.
            </small>
          </span>
        </label>
      </div>
    </div>
  )
}
