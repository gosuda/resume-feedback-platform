import { Link } from 'react-router-dom'
import Header from '@/components/common/Header'
import { useFeed } from '@/hooks/useFeed'

export default function FeedPage() {
  const { data, isLoading, isError, fetchNextPage, hasNextPage, isFetchingNextPage } = useFeed()

  const allItems = data?.pages.flatMap((page) => page.items) ?? []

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
          <h1>피드</h1>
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
            새 지원서 작성
          </Link>
        </div>

        <p style={{ color: '#999', marginBottom: '1rem' }}>
          다른 개발자들의 지원서를 보고 피드백을 남겨주세요.
        </p>

        {isLoading && <p>로딩 중...</p>}

        {isError && (
          <p style={{ color: '#ff6666' }}>피드를 불러오는데 실패했습니다. 다시 시도해주세요.</p>
        )}

        {!isLoading && allItems.length === 0 && (
          <div style={{ textAlign: 'center', padding: '2rem', color: '#999' }}>
            <p>피드백을 기다리는 지원서가 없습니다.</p>
            <p style={{ marginTop: '0.5rem' }}>
              <Link to="/packages/new" style={{ color: '#4285F4' }}>
                첫 지원서를 작성해보세요!
              </Link>
            </p>
          </div>
        )}

        <div style={{ display: 'flex', flexDirection: 'column', gap: '1rem' }}>
          {allItems.map((item) => (
            <Link
              key={item.id}
              to={`/packages/${item.id}`}
              style={{
                display: 'block',
                padding: '1rem',
                border: '1px solid #444',
                borderRadius: '4px',
                textDecoration: 'none',
                color: 'inherit',
                transition: 'border-color 0.2s',
              }}
              onMouseOver={(e) => (e.currentTarget.style.borderColor = '#666')}
              onMouseOut={(e) => (e.currentTarget.style.borderColor = '#444')}
            >
              <h3 style={{ margin: '0 0 0.5rem' }}>{item.title || '제목 없음'}</h3>
              <div
                style={{
                  display: 'flex',
                  gap: '0.75rem',
                  fontSize: '0.875rem',
                  color: '#999',
                }}
              >
                {item.hasResume && <span>📄 이력서</span>}
                {item.hasCoverLetter && <span>📝 자기소개서</span>}
                {item.hasPortfolio && <span>🔗 포트폴리오</span>}
              </div>
              <p style={{ margin: '0.5rem 0 0', fontSize: '0.75rem', color: '#666' }}>
                {new Date(item.createdAt).toLocaleDateString('ko-KR')}
              </p>
            </Link>
          ))}
        </div>

        {hasNextPage && (
          <div style={{ textAlign: 'center', marginTop: '1.5rem' }}>
            <button
              onClick={() => fetchNextPage()}
              disabled={isFetchingNextPage}
              style={{
                padding: '0.5rem 1.5rem',
                border: '1px solid #666',
                borderRadius: '4px',
                background: 'transparent',
                color: 'inherit',
                cursor: isFetchingNextPage ? 'not-allowed' : 'pointer',
              }}
            >
              {isFetchingNextPage ? '로딩 중...' : '더 보기'}
            </button>
          </div>
        )}
      </main>
    </div>
  )
}
