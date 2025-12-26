# Implementation Plan: RFP Core Features

**Branch**: `001-core-features` | **Date**: 2025-12-26 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/001-core-features/spec.md`

## Summary

RFP(Resume Feedback Platform)의 핵심 기능 구현. 개발자가 지원서 세트(이력서, 자기소개서, 포트폴리오)를 익명으로 공유하고 커뮤니티 피드백을 받을 수 있는 플랫폼. Go 백엔드 + React 프론트엔드 아키텍처로 OAuth 전용 인증, 단락별 댓글 시스템, 콘텐츠 모더레이션을 구현한다.

## Technical Context

**Language/Version**: Go 1.21+ (Backend), React 18+ with TypeScript (Frontend)
**Primary Dependencies**:
- Backend: Echo (HTTP router), GORM (ORM), golang.org/x/oauth2, goldmark (markdown)
- Frontend: React Router, Axios, react-markdown, Zustand + React Query

**Storage**: PostgreSQL 14+
**Testing**:
- Backend: go test + testify
- Frontend: Jest + React Testing Library

**Target Platform**: Linux server (Docker), Web browser (Chrome, Safari, Firefox)
**Project Type**: Web application (backend + frontend)
**Performance Goals**: 100 concurrent users, <500ms API response (p95)
**Constraints**: 익명성 보장 필수, 개인정보보호법 준수, 30일 데이터 보존
**Scale/Scope**: 초기 1,000 사용자, 5,000 지원서 세트

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

### Pre-Design Check (Phase 0)

| Principle | Requirement | Status | Notes |
|-----------|-------------|--------|-------|
| I. Anonymity First | 피드백 작성자/수신자 신원 비노출 | ✅ PASS | FR-023, FR-024 준수 |
| I. Anonymity First | 개인정보 최소 수집/암호화 | ✅ PASS | OAuth 데이터만 저장, FR-031 |
| II. Test-First (TDD) | 테스트 선작성, 80%+ 커버리지 | ✅ PASS | Contract test first approach |
| III. API First | OpenAPI 스펙 선정의 | ✅ PASS | contracts/ 디렉토리에 정의 예정 |
| IV. Documentation | GoDoc/JSDoc, README 최신화 | ✅ PASS | quickstart.md 생성 예정 |
| V. Security | 입력 검증, OWASP Top 10 방어 | ✅ PASS | FR-035 sanitization |
| V. Security | 감사 로그 기록 | ✅ PASS | FR-034 security events logging |

### Post-Design Check (Phase 1)

| Principle | Requirement | Status | Verification |
|-----------|-------------|--------|--------------|
| I. Anonymity First | API 응답에 작성자 ID 미포함 | ✅ PASS | OpenAPI: Comment, OverallFeedback에 author 필드 없음 |
| I. Anonymity First | 암호화 토큰 저장 | ✅ PASS | research.md: AES-256-GCM 암호화 |
| II. Test-First (TDD) | Contract test 가능 구조 | ✅ PASS | openapi.yaml 정의 완료 |
| III. API First | OpenAPI 3.0+ 스펙 | ✅ PASS | contracts/openapi.yaml 생성 완료 |
| IV. Documentation | quickstart.md 작성 | ✅ PASS | quickstart.md 생성 완료 |
| V. Security | goldmark HTML escaping | ✅ PASS | research.md: XSS 방어 |
| V. Security | AuditLog 엔티티 | ✅ PASS | data-model.md: AuditLog 정의 |

**Gate Status**: ✅ PASS - All constitution principles satisfied in design phase

## Project Structure

### Documentation (this feature)

```text
specs/001-core-features/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/           # Phase 1 output (OpenAPI spec)
└── tasks.md             # Phase 2 output (/speckit.tasks)
```

### Source Code (repository root)

```text
backend/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── models/          # Domain entities
│   ├── repository/      # Database access
│   ├── service/         # Business logic
│   ├── handler/         # HTTP handlers
│   ├── router/          # Route registration
│   ├── middleware/      # Auth, logging, etc.
│   └── oauth/           # OAuth providers (Google, Kakao, Naver)
├── pkg/
│   └── markdown/        # Markdown parsing utilities
└── tests/
    ├── contract/        # API contract tests
    ├── integration/     # Integration tests
    └── unit/            # Unit tests

frontend/
├── src/
│   ├── components/      # Reusable UI components
│   │   ├── common/      # Buttons, inputs, modals
│   │   ├── editor/      # Markdown editor
│   │   └── feedback/    # Comment, feedback components
│   ├── pages/           # Route pages
│   │   ├── auth/        # Login page
│   │   ├── feed/        # Application feed
│   │   ├── package/     # Create/view application package
│   │   └── profile/     # User settings
│   ├── services/        # API client
│   ├── store/           # State management
│   ├── hooks/           # Custom React hooks
│   └── types/           # TypeScript types
└── tests/
    ├── components/
    └── pages/
```

**Structure Decision**: Web application 구조 선택. Go 백엔드는 clean architecture 패턴 적용 (handler → service → repository). React 프론트엔드는 feature-based 구조로 페이지별 구성.

## Complexity Tracking

> **No violations detected. Constitution gates passed.**

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| N/A | - | - |
