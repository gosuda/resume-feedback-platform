import { useState } from 'react'
import { Link } from 'react-router-dom'
import Header from '@/components/common/Header'
import ConfirmationAlert from '@/components/common/ConfirmationAlert'
import { useMyPackages, useDeletePackage } from '@/hooks/usePackages'

export default function MyPackagesPage() {
  const { data, isLoading, isError } = useMyPackages()
  const deletePackage = useDeletePackage()

  const [deleteTarget, setDeleteTarget] = useState<string | null>(null)

  const handleDelete = async () => {
    if (!deleteTarget) return
    try {
      await deletePackage.mutateAsync(deleteTarget)
    } finally {
      setDeleteTarget(null)
    }
  }

  const packages = data?.packages ?? []

  return (
    <div>
      <Header />
      <main style={{ padding: '1rem', maxWidth: '800px', margin: '0 auto' }}>
        <div
          style={{
            display: 'flex',
            justifyContent: 'space-between',
            alignItems: 'center',
            marginBottom: '1.5rem',
          }}
        >
          <h1>내 지원서 세트</h1>
          <Link
            to="/packages/new"
            style={{
              padding: '0.5rem 1rem',
              background: '#4285F4',
              color: '#fff',
              borderRadius: '4px',
              textDecoration: 'none',
            }}
          >
            새로 작성
          </Link>
        </div>

        <p style={{ color: '#999', marginBottom: '1rem' }}>
          내가 작성한 지원서 세트 목록입니다. (최대 5개)
        </p>

        {isLoading && <p>로딩 중...</p>}

        {isError && <p style={{ color: '#ff6666' }}>목록을 불러오는데 실패했습니다.</p>}

        {!isLoading && packages.length === 0 && (
          <div style={{ textAlign: 'center', padding: '2rem', color: '#999' }}>
            <p>작성한 지원서가 없습니다.</p>
            <p style={{ marginTop: '0.5rem' }}>
              <Link to="/packages/new" style={{ color: '#4285F4' }}>
                첫 지원서를 작성해보세요!
              </Link>
            </p>
          </div>
        )}

        <div style={{ display: 'flex', flexDirection: 'column', gap: '1rem' }}>
          {packages.map((pkg) => (
            <div
              key={pkg.id}
              style={{
                padding: '1rem',
                border: '1px solid #444',
                borderRadius: '4px',
              }}
            >
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'start' }}>
                <div>
                  <Link
                    to={`/packages/${pkg.id}`}
                    style={{ color: 'inherit', textDecoration: 'none' }}
                  >
                    <h3 style={{ margin: '0 0 0.5rem' }}>{pkg.title || '제목 없음'}</h3>
                  </Link>
                  <div
                    style={{
                      display: 'flex',
                      gap: '0.75rem',
                      fontSize: '0.875rem',
                      color: '#999',
                    }}
                  >
                    {pkg.hasResume && <span>📄 이력서</span>}
                    {pkg.hasCoverLetter && <span>📝 자기소개서</span>}
                    {pkg.hasPortfolio && <span>🔗 포트폴리오</span>}
                  </div>
                  <div
                    style={{
                      display: 'flex',
                      gap: '1rem',
                      fontSize: '0.75rem',
                      color: '#666',
                      marginTop: '0.5rem',
                    }}
                  >
                    <span>💬 댓글 {pkg.commentCount}개</span>
                    <span>📋 총평 {pkg.feedbackCount}개</span>
                  </div>
                </div>
                <button
                  onClick={() => setDeleteTarget(pkg.id)}
                  style={{
                    padding: '0.25rem 0.5rem',
                    border: '1px solid #8b0000',
                    borderRadius: '4px',
                    background: 'transparent',
                    color: '#ff6666',
                    cursor: 'pointer',
                    fontSize: '0.75rem',
                  }}
                >
                  삭제
                </button>
              </div>
              <p style={{ margin: '0.5rem 0 0', fontSize: '0.75rem', color: '#666' }}>
                작성일: {new Date(pkg.createdAt).toLocaleDateString('ko-KR')} | 만료일:{' '}
                {new Date(pkg.expiresAt).toLocaleDateString('ko-KR')}
              </p>
            </div>
          ))}
        </div>

        <ConfirmationAlert
          isOpen={!!deleteTarget}
          title="지원서 삭제"
          message="정말 삭제하시겠습니까?\n\n삭제하면 받은 피드백도 함께 삭제되며 복구할 수 없습니다."
          confirmText="삭제"
          cancelText="취소"
          onConfirm={handleDelete}
          onCancel={() => setDeleteTarget(null)}
        />
      </main>
    </div>
  )
}
