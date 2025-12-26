# Quickstart: RFP Core Features

이 문서는 RFP(Resume Feedback Platform) 개발 환경 설정 및 실행 가이드입니다.

## Prerequisites

### Required Software

| Software | Version | Check Command |
|----------|---------|---------------|
| Go | 1.21+ | `go version` |
| Node.js | 18+ | `node --version` |
| npm | 9+ | `npm --version` |
| PostgreSQL | 14+ | `psql --version` |
| Docker | 24+ (optional) | `docker --version` |

### OAuth Credentials

개발 전 다음 OAuth 앱을 등록해야 합니다:

1. **Google Cloud Console**: https://console.cloud.google.com
   - OAuth 2.0 클라이언트 ID 생성
   - Redirect URI: `http://localhost:8080/api/v1/auth/google/callback`

2. **Kakao Developers**: https://developers.kakao.com
   - 애플리케이션 등록 → Kakao Login 활성화
   - Redirect URI: `http://localhost:8080/api/v1/auth/kakao/callback`
   - 필수 동의 항목: 이메일

3. **Naver Developers**: https://developers.naver.com
   - 애플리케이션 등록 → 네이버 로그인 API 추가
   - Callback URL: `http://localhost:8080/api/v1/auth/naver/callback`
   - 필수 권한: 이메일

---

## Installation

### 1. Clone Repository

```bash
git clone https://github.com/your-username/resume-feedback-platform.git
cd resume-feedback-platform
```

### 2. Database Setup

**Option A: Docker (권장)**

```bash
docker run -d \
  --name rfp-postgres \
  -e POSTGRES_USER=rfp \
  -e POSTGRES_PASSWORD=rfpdevpass \
  -e POSTGRES_DB=rfp_dev \
  -p 5432:5432 \
  postgres:14-alpine
```

**Option B: Local PostgreSQL**

```bash
createdb rfp_dev
psql -d rfp_dev -c "CREATE USER rfp WITH PASSWORD 'rfpdevpass';"
psql -d rfp_dev -c "GRANT ALL PRIVILEGES ON DATABASE rfp_dev TO rfp;"
```

### 3. Backend Setup

```bash
cd backend

# 의존성 설치
go mod download

# 환경 변수 설정
cp .env.example .env
# .env 파일 편집하여 OAuth 자격 증명 입력
```

**.env 파일 설정:**

```bash
# Database
DATABASE_URL=postgres://rfp:rfpdevpass@localhost:5432/rfp_dev?sslmode=disable

# OAuth - Google
GOOGLE_CLIENT_ID=your_google_client_id
GOOGLE_CLIENT_SECRET=your_google_client_secret

# OAuth - Kakao
KAKAO_CLIENT_ID=your_kakao_client_id
KAKAO_CLIENT_SECRET=your_kakao_client_secret

# OAuth - Naver
NAVER_CLIENT_ID=your_naver_client_id
NAVER_CLIENT_SECRET=your_naver_client_secret

# Session
SESSION_SECRET=your_random_secret_key_at_least_32_chars
TOKEN_ENCRYPTION_KEY=your_32_byte_hex_key

# Server
PORT=8080
FRONTEND_URL=http://localhost:3000
```

### 4. Frontend Setup

```bash
cd frontend

# 의존성 설치
npm install

# 환경 변수 설정
cp .env.example .env.local
```

**.env.local 파일 설정:**

```bash
VITE_API_URL=http://localhost:8080/api/v1
```

---

## Running the Application

### Development Mode

**Terminal 1 - Backend:**

```bash
cd backend
go run cmd/server/main.go
```

**Terminal 2 - Frontend:**

```bash
cd frontend
npm run dev
```

**Access:**
- Frontend: http://localhost:3000
- Backend API: http://localhost:8080/api/v1
- API Docs: http://localhost:8080/swagger/index.html

### Using Docker Compose (All-in-One)

```bash
docker-compose up -d
```

---

## Running Tests

### Backend Tests

```bash
cd backend

# 전체 테스트
go test ./...

# Contract 테스트
go test ./tests/contract/...

# Integration 테스트 (DB 필요)
go test ./tests/integration/...

# 커버리지 리포트
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### Frontend Tests

```bash
cd frontend

# 전체 테스트
npm test

# 커버리지 리포트
npm test -- --coverage

# E2E 테스트 (Playwright)
npm run test:e2e
```

---

## Database Migrations

```bash
cd backend

# 마이그레이션 실행
go run cmd/migrate/main.go up

# 마이그레이션 롤백
go run cmd/migrate/main.go down

# 마이그레이션 상태 확인
go run cmd/migrate/main.go status
```

---

## API Documentation

OpenAPI 스펙 위치: `specs/001-core-features/contracts/openapi.yaml`

**Swagger UI 로컬 실행:**

```bash
docker run -p 8081:8080 \
  -e SWAGGER_JSON=/spec/openapi.yaml \
  -v $(pwd)/specs/001-core-features/contracts:/spec \
  swaggerapi/swagger-ui
```

접속: http://localhost:8081

---

## Project Structure

```
resume-feedback-platform/
├── backend/
│   ├── cmd/
│   │   ├── server/main.go      # API 서버 진입점
│   │   └── migrate/main.go     # 마이그레이션 도구
│   ├── internal/
│   │   ├── models/             # 도메인 엔티티
│   │   ├── repository/         # 데이터 접근
│   │   ├── service/            # 비즈니스 로직
│   │   ├── handler/            # HTTP 핸들러
│   │   ├── middleware/         # 미들웨어
│   │   └── oauth/              # OAuth 제공자
│   ├── pkg/
│   │   └── markdown/           # 마크다운 파싱
│   └── tests/
├── frontend/
│   ├── src/
│   │   ├── components/         # UI 컴포넌트
│   │   ├── pages/              # 라우트 페이지
│   │   ├── services/           # API 클라이언트
│   │   ├── store/              # 상태 관리
│   │   └── hooks/              # 커스텀 훅
│   └── tests/
├── specs/
│   └── 001-core-features/
│       ├── spec.md             # 기능 명세
│       ├── plan.md             # 구현 계획
│       ├── research.md         # 기술 조사
│       ├── data-model.md       # 데이터 모델
│       ├── quickstart.md       # 이 문서
│       └── contracts/
│           └── openapi.yaml    # API 스펙
└── docker-compose.yml
```

---

## Common Commands

| Command | Description |
|---------|-------------|
| `go run cmd/server/main.go` | 백엔드 서버 실행 |
| `npm run dev` | 프론트엔드 개발 서버 |
| `go test ./...` | 백엔드 테스트 |
| `npm test` | 프론트엔드 테스트 |
| `go run cmd/migrate/main.go up` | DB 마이그레이션 |
| `docker-compose up -d` | 전체 스택 실행 |

---

## Troubleshooting

### OAuth 로그인 실패

1. Redirect URI가 OAuth 앱에 정확히 등록되었는지 확인
2. 환경 변수 CLIENT_ID, CLIENT_SECRET 확인
3. 네이버의 경우 state 파라미터 필수

### DB 연결 실패

1. PostgreSQL 서비스 실행 확인: `pg_isready`
2. DATABASE_URL 형식 확인
3. 방화벽/네트워크 설정 확인

### 테스트 실패

1. 테스트 DB 설정 확인
2. `go mod tidy` 실행
3. `npm ci` 로 의존성 재설치

---

## Next Steps

1. `/speckit.tasks` 실행하여 구현 태스크 생성
2. Phase별로 순차 구현
3. 각 User Story 독립적으로 테스트 가능

---

## References

- [spec.md](./spec.md) - 기능 명세
- [plan.md](./plan.md) - 구현 계획
- [research.md](./research.md) - 기술 결정
- [data-model.md](./data-model.md) - 데이터 모델
- [openapi.yaml](./contracts/openapi.yaml) - API 스펙
