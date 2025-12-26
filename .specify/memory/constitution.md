<!--
SYNC IMPACT REPORT
==================
Version change: 0.0.0 → 1.0.0
Bump rationale: Initial constitution creation (MAJOR - new governance established)

Modified principles: N/A (initial creation)
Added sections:
  - I. Anonymity First
  - II. Test-First (TDD)
  - III. API First
  - IV. Documentation
  - V. Security
  - Technology Stack
  - Development Workflow

Removed sections: N/A (initial creation)

Templates status:
  - .specify/templates/plan-template.md: ✅ Compatible (Constitution Check section exists)
  - .specify/templates/spec-template.md: ✅ Compatible (no updates needed)
  - .specify/templates/tasks-template.md: ✅ Compatible (test-first workflow supported)

Follow-up TODOs: None
-->

# RFP Constitution

## Core Principles

### I. Anonymity First

사용자 프라이버시와 익명성을 최우선으로 보장한다.

- 피드백 작성자와 수신자의 신원은 시스템 내에서 절대 노출되지 않아야 한다
- 사용자 식별 가능한 정보(IP, 브라우저 핑거프린트 등)는 최소한으로 수집하고 암호화하여 저장한다
- 업로드된 서류에서 개인정보가 포함된 경우 마스킹 처리를 권장한다
- 모든 사용자 데이터 처리는 개인정보보호법을 준수해야 한다

### II. Test-First (TDD)

테스트 주도 개발을 필수로 적용한다.

- 모든 기능 구현은 테스트 작성 → 테스트 실패 확인 → 구현 → 테스트 통과 순서를 따른다
- Red-Green-Refactor 사이클을 엄격히 준수한다
- 새로운 API 엔드포인트는 반드시 Contract Test를 먼저 작성한다
- 테스트 커버리지는 핵심 비즈니스 로직에서 80% 이상을 유지한다
- CI 파이프라인에서 테스트 실패 시 머지가 차단된다

### III. API First

API 계약을 먼저 정의하고 구현한다.

- Backend/Frontend 개발 전 API 스펙(OpenAPI/Swagger)을 먼저 정의한다
- API 변경 시 버전 관리를 통해 하위 호환성을 유지한다
- Breaking Change는 MAJOR 버전 업그레이드와 마이그레이션 가이드를 동반해야 한다
- API 응답은 일관된 포맷(JSON)을 사용하고, 에러 응답도 표준화된 구조를 따른다

### IV. Documentation

공개 API와 핵심 함수는 반드시 문서화한다.

- 모든 공개 API 엔드포인트는 OpenAPI 스펙에 문서화한다
- 공개 함수와 패키지는 GoDoc/JSDoc 형식의 주석을 포함한다
- 복잡한 비즈니스 로직은 인라인 주석 또는 별도 문서로 설명한다
- README와 quickstart 가이드를 최신 상태로 유지한다

### V. Security

강화된 보안 정책을 적용한다.

- 민감 데이터(비밀번호, 개인정보)는 반드시 암호화하여 저장한다
- 모든 사용자 입력은 엄격하게 검증하고 sanitize한다
- OWASP Top 10 취약점을 방어한다 (SQL Injection, XSS, CSRF 등)
- 보안 관련 이벤트(로그인, 권한 변경, 데이터 접근)는 감사 로그에 기록한다
- 인증 토큰은 적절한 만료 시간을 설정하고 안전하게 관리한다

## Technology Stack

### Required Technologies

| Layer | Technology | Version |
|-------|------------|---------|
| Backend | Go | 1.21+ |
| Frontend | React.js | 18+ |
| Database | PostgreSQL (권장) | 14+ |
| API Spec | OpenAPI | 3.0+ |
| Testing (Go) | go test | - |
| Testing (React) | Jest + React Testing Library | - |

### Coding Standards

- Go: `gofmt`, `golint`, `go vet` 통과 필수
- React: ESLint + Prettier 설정 준수
- Commit: Conventional Commits 형식 사용

## Development Workflow

### Pull Request Requirements

1. PR은 최소 1명의 리뷰어 승인 필요
2. 모든 CI 테스트 통과 필수
3. 새로운 공개 API는 문서화 포함 필수
4. Breaking Change는 PR 설명에 명시

### Branch Strategy

- `main`: 프로덕션 배포 가능한 안정 브랜치
- `feature/*`: 기능 개발 브랜치
- `fix/*`: 버그 수정 브랜치
- `docs/*`: 문서 업데이트 브랜치

## Governance

이 헌법은 모든 개발 관행보다 우선한다.

- 모든 PR/리뷰는 헌법 준수 여부를 확인해야 한다
- 헌법 수정은 문서화, 승인, 마이그레이션 계획을 필요로 한다
- 복잡성 추가는 반드시 정당화되어야 한다
- 런타임 개발 가이드는 README.md를 참조한다

**Version**: 1.0.0 | **Ratified**: 2025-12-26 | **Last Amended**: 2025-12-26
