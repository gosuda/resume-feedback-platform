# Tasks: RFP Core Features

**Input**: Design documents from `/specs/001-core-features/`
**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/openapi.yaml

**Tests**: Constitution requires TDD (Test-First). Contract tests included per API First principle.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3, US4)
- Include exact file paths in descriptions

## Path Conventions

- **Backend**: `backend/` (Go)
- **Frontend**: `frontend/` (React TypeScript)

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization and basic structure

- [ ] T001 Create backend project structure in backend/ per plan.md
- [ ] T002 Initialize Go module with dependencies (Echo, GORM, oauth2, goldmark) in backend/go.mod
- [ ] T003 [P] Create frontend project with Vite + React + TypeScript in frontend/
- [ ] T004 [P] Install frontend dependencies (React Query, Zustand, react-markdown, Axios) in frontend/package.json
- [ ] T005 [P] Configure Go linting (gofmt, golint, go vet) in backend/Makefile
- [ ] T006 [P] Configure ESLint + Prettier for frontend in frontend/.eslintrc.js
- [ ] T007 [P] Create docker-compose.yml for PostgreSQL development database
- [ ] T008 [P] Create .env.example files for backend and frontend

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure that MUST be complete before ANY user story can be implemented

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

### Database & Models

- [ ] T009 Setup GORM database connection and config in backend/internal/config/database.go
- [ ] T010 Create base model with UUID and timestamps in backend/internal/models/base.go
- [ ] T011 [P] Create User model in backend/internal/models/user.go
- [ ] T012 [P] Create OAuthAccount model in backend/internal/models/oauth_account.go
- [ ] T013 [P] Create AuditLog model in backend/internal/models/audit_log.go
- [ ] T014 Setup database migration runner in backend/cmd/migrate/main.go
- [ ] T015 Create initial migrations for User, OAuthAccount, AuditLog in backend/migrations/

### API Framework

- [ ] T016 Setup Echo server with middleware in backend/cmd/server/main.go
- [ ] T017 [P] Create error response types per OpenAPI in backend/internal/handler/response.go
- [ ] T018 [P] Create request validation utilities in backend/internal/handler/validation.go
- [ ] T019 Implement logging middleware in backend/internal/middleware/logger.go
- [ ] T020 Implement audit logging service in backend/internal/service/audit.go

### OAuth Infrastructure

- [ ] T021 Create OAuth provider interface in backend/internal/oauth/provider.go
- [ ] T022 [P] Implement Google OAuth provider in backend/internal/oauth/google.go
- [ ] T023 [P] Implement Kakao OAuth provider in backend/internal/oauth/kakao.go
- [ ] T024 [P] Implement Naver OAuth provider in backend/internal/oauth/naver.go
- [ ] T025 Create OAuth manager with provider registry in backend/internal/oauth/manager.go
- [ ] T026 Implement JWT token service in backend/internal/service/token.go
- [ ] T027 Implement auth middleware in backend/internal/middleware/auth.go

### Frontend Infrastructure

- [ ] T028 Setup React Router with protected routes in frontend/src/App.tsx
- [ ] T029 [P] Create API client with Axios interceptors in frontend/src/services/api.ts
- [ ] T030 [P] Create auth store with Zustand in frontend/src/store/authStore.ts
- [ ] T031 [P] Setup React Query provider in frontend/src/providers/QueryProvider.tsx
- [ ] T032 Create TypeScript types from OpenAPI schemas in frontend/src/types/api.ts

**Checkpoint**: Foundation ready - user story implementation can now begin

---

## Phase 3: User Story 4 - 사용자 계정 관리 (Priority: P4 → Implemented First as Dependency)

**Goal**: OAuth 소셜 로그인으로 계정 생성/로그인/로그아웃

**Independent Test**: 사용자가 Google/Kakao/Naver로 로그인하고 로그아웃할 수 있음

> **Note**: US4는 P4이지만 다른 모든 스토리의 전제조건이므로 먼저 구현

### Contract Tests for User Story 4

- [ ] T033 [P] [US4] Contract test for GET /auth/{provider} in backend/tests/contract/auth_initiate_test.go
- [ ] T034 [P] [US4] Contract test for GET /auth/{provider}/callback in backend/tests/contract/auth_callback_test.go
- [ ] T035 [P] [US4] Contract test for POST /auth/logout in backend/tests/contract/auth_logout_test.go
- [ ] T036 [P] [US4] Contract test for GET /auth/me in backend/tests/contract/auth_me_test.go

### Backend Implementation for User Story 4

- [ ] T037 [US4] Create UserRepository in backend/internal/repository/user.go
- [ ] T038 [US4] Create OAuthAccountRepository in backend/internal/repository/oauth_account.go
- [ ] T039 [US4] Implement AuthService with login/logout logic in backend/internal/service/auth.go
- [ ] T040 [US4] Implement AuthHandler for OAuth endpoints in backend/internal/handler/auth.go
- [ ] T041 [US4] Register auth routes in backend/internal/router/auth.go
- [ ] T042 [US4] Add audit logging for login/logout events in backend/internal/service/auth.go

### Frontend Implementation for User Story 4

- [ ] T043 [P] [US4] Create OAuth login buttons component in frontend/src/components/auth/OAuthButtons.tsx
- [ ] T044 [P] [US4] Create login page in frontend/src/pages/auth/LoginPage.tsx
- [ ] T045 [US4] Create OAuth callback handler page in frontend/src/pages/auth/CallbackPage.tsx
- [ ] T046 [US4] Implement useAuth hook in frontend/src/hooks/useAuth.ts
- [ ] T047 [US4] Add logout button to header in frontend/src/components/common/Header.tsx

**Checkpoint**: OAuth login/logout fully functional - can proceed with other stories

---

## Phase 4: User Story 1 - 지원서 세트 작성 및 피드백 요청 (Priority: P1) 🎯 MVP

**Goal**: 지원서 세트(이력서, 자기소개서, 포트폴리오) 작성 및 익명 피드백 요청

**Independent Test**: 로그인 후 지원서 세트를 작성하고 동의 후 피드에 익명으로 게시됨

### Contract Tests for User Story 1

- [ ] T048 [P] [US1] Contract test for POST /packages in backend/tests/contract/package_create_test.go
- [ ] T049 [P] [US1] Contract test for GET /packages in backend/tests/contract/package_list_test.go
- [ ] T050 [P] [US1] Contract test for GET /packages/{id} in backend/tests/contract/package_detail_test.go
- [ ] T051 [P] [US1] Contract test for DELETE /packages/{id} in backend/tests/contract/package_delete_test.go
- [ ] T052 [P] [US1] Contract test for GET /feed in backend/tests/contract/feed_test.go

### Backend Models for User Story 1

- [ ] T053 [P] [US1] Create ApplicationPackage model in backend/internal/models/application_package.go
- [ ] T054 [P] [US1] Create Resume model in backend/internal/models/resume.go
- [ ] T055 [P] [US1] Create CoverLetter model in backend/internal/models/cover_letter.go
- [ ] T056 [P] [US1] Create Portfolio model in backend/internal/models/portfolio.go
- [ ] T057 [P] [US1] Create Paragraph model in backend/internal/models/paragraph.go
- [ ] T058 [P] [US1] Create ConsentRecord model in backend/internal/models/consent_record.go
- [ ] T059 [US1] Create migrations for US1 models in backend/migrations/

### Backend Services for User Story 1

- [ ] T060 [US1] Implement markdown paragraph parser in backend/pkg/markdown/parser.go
- [ ] T061 [US1] Create PackageRepository in backend/internal/repository/package.go
- [ ] T062 [US1] Create ConsentRepository in backend/internal/repository/consent.go
- [ ] T063 [US1] Implement PackageService with create/delete/list in backend/internal/service/package.go
- [ ] T064 [US1] Implement FeedService for anonymous feed in backend/internal/service/feed.go
- [ ] T065 [US1] Add package limit validation (max 5) in backend/internal/service/package.go
- [ ] T066 [US1] Add consent recording logic in backend/internal/service/package.go

### Backend Handlers for User Story 1

- [ ] T067 [US1] Implement PackageHandler in backend/internal/handler/package.go
- [ ] T068 [US1] Implement FeedHandler in backend/internal/handler/feed.go
- [ ] T069 [US1] Register package and feed routes in backend/internal/router/package.go

### Frontend Implementation for User Story 1

- [ ] T070 [P] [US1] Create MarkdownEditor component in frontend/src/components/editor/MarkdownEditor.tsx
- [ ] T071 [P] [US1] Create MarkdownPreview component in frontend/src/components/editor/MarkdownPreview.tsx
- [ ] T072 [P] [US1] Create PrivacyWarning component in frontend/src/components/common/PrivacyWarning.tsx
- [ ] T073 [P] [US1] Create ConsentForm component in frontend/src/components/common/ConsentForm.tsx
- [ ] T074 [P] [US1] Create ConfirmationAlert component in frontend/src/components/common/ConfirmationAlert.tsx
- [ ] T075 [US1] Create package form with validation in frontend/src/components/package/PackageForm.tsx
- [ ] T076 [US1] Create package creation page in frontend/src/pages/package/CreatePackagePage.tsx
- [ ] T077 [US1] Create feed page with package list in frontend/src/pages/feed/FeedPage.tsx
- [ ] T078 [US1] Create package detail view page in frontend/src/pages/package/PackageDetailPage.tsx
- [ ] T079 [US1] Create my packages list page in frontend/src/pages/package/MyPackagesPage.tsx
- [ ] T080 [US1] Implement usePackages hook with React Query in frontend/src/hooks/usePackages.ts
- [ ] T081 [US1] Implement useFeed hook with React Query in frontend/src/hooks/useFeed.ts

**Checkpoint**: User Story 1 complete - MVP ready for demo

---

## Phase 5: User Story 2 - 단락별 댓글 및 총평 작성 (Priority: P2)

**Goal**: 다른 사용자 지원서에 단락별 댓글과 총평 작성 (익명)

**Independent Test**: 다른 사용자의 지원서에 단락별 댓글과 서류별/전체 총평 작성 가능

### Contract Tests for User Story 2

- [ ] T082 [P] [US2] Contract test for GET /packages/{id}/paragraphs/{id}/comments in backend/tests/contract/comment_list_test.go
- [ ] T083 [P] [US2] Contract test for POST /packages/{id}/paragraphs/{id}/comments in backend/tests/contract/comment_create_test.go
- [ ] T084 [P] [US2] Contract test for GET /packages/{id}/feedback in backend/tests/contract/feedback_list_test.go
- [ ] T085 [P] [US2] Contract test for POST /packages/{id}/feedback in backend/tests/contract/feedback_create_test.go

### Backend Models for User Story 2

- [ ] T086 [P] [US2] Create Comment model in backend/internal/models/comment.go
- [ ] T087 [P] [US2] Create OverallFeedback model in backend/internal/models/overall_feedback.go
- [ ] T088 [US2] Create migrations for Comment, OverallFeedback in backend/migrations/

### Backend Services for User Story 2

- [ ] T089 [US2] Create CommentRepository in backend/internal/repository/comment.go
- [ ] T090 [US2] Create FeedbackRepository in backend/internal/repository/feedback.go
- [ ] T091 [US2] Implement CommentService with create/list in backend/internal/service/comment.go
- [ ] T092 [US2] Implement FeedbackService with create/list in backend/internal/service/feedback.go
- [ ] T093 [US2] Add self-feedback prevention validation in backend/internal/service/comment.go
- [ ] T094 [US2] Add minimum length validation (20 for comment, 50 for feedback) in backend/internal/service/

### Backend Handlers for User Story 2

- [ ] T095 [US2] Implement CommentHandler in backend/internal/handler/comment.go
- [ ] T096 [US2] Implement FeedbackHandler in backend/internal/handler/feedback.go
- [ ] T097 [US2] Register comment and feedback routes in backend/internal/router/feedback.go

### Frontend Implementation for User Story 2

- [ ] T098 [P] [US2] Create ParagraphComment component in frontend/src/components/feedback/ParagraphComment.tsx
- [ ] T099 [P] [US2] Create CommentForm component in frontend/src/components/feedback/CommentForm.tsx
- [ ] T100 [P] [US2] Create OverallFeedbackForm component in frontend/src/components/feedback/OverallFeedbackForm.tsx
- [ ] T101 [P] [US2] Create FeedbackList component in frontend/src/components/feedback/FeedbackList.tsx
- [ ] T102 [US2] Integrate comments into PackageDetailPage in frontend/src/pages/package/PackageDetailPage.tsx
- [ ] T103 [US2] Implement useComments hook in frontend/src/hooks/useComments.ts
- [ ] T104 [US2] Implement useFeedback hook in frontend/src/hooks/useFeedback.ts

**Checkpoint**: User Story 2 complete - feedback functionality working

---

## Phase 6: User Story 3 - 피드백 목록 조회 및 관리 (Priority: P3)

**Goal**: 받은 피드백과 작성한 피드백 조회/관리

**Independent Test**: 내가 받은 피드백과 작성한 피드백 목록을 각각 조회 가능

### Contract Tests for User Story 3

- [ ] T105 [P] [US3] Contract test for GET /me/feedback/received in backend/tests/contract/feedback_received_test.go
- [ ] T106 [P] [US3] Contract test for GET /me/feedback/given in backend/tests/contract/feedback_given_test.go
- [ ] T107 [P] [US3] Contract test for POST /reports in backend/tests/contract/report_test.go

### Backend Models for User Story 3

- [ ] T108 [P] [US3] Create Report model in backend/internal/models/report.go
- [ ] T109 [US3] Create migrations for Report in backend/migrations/

### Backend Services for User Story 3

- [ ] T110 [US3] Create ReportRepository in backend/internal/repository/report.go
- [ ] T111 [US3] Implement MyFeedbackService in backend/internal/service/my_feedback.go
- [ ] T112 [US3] Implement ReportService with auto-hide logic in backend/internal/service/report.go
- [ ] T113 [US3] Implement admin notification service for auto-hidden content (FR-046) in backend/internal/service/notification.go
- [ ] T114 [US3] Add cascade delete for package deletion in backend/internal/service/package.go

### Backend Handlers for User Story 3

- [ ] T115 [US3] Implement MyFeedbackHandler in backend/internal/handler/my_feedback.go
- [ ] T116 [US3] Implement ReportHandler in backend/internal/handler/report.go
- [ ] T117 [US3] Register my-feedback and report routes in backend/internal/router/user.go

### Frontend Implementation for User Story 3

- [ ] T118 [P] [US3] Create ReceivedFeedbackList component in frontend/src/components/profile/ReceivedFeedbackList.tsx
- [ ] T119 [P] [US3] Create GivenFeedbackList component in frontend/src/components/profile/GivenFeedbackList.tsx
- [ ] T120 [P] [US3] Create ReportButton component in frontend/src/components/common/ReportButton.tsx
- [ ] T121 [P] [US3] Create ReportModal component in frontend/src/components/common/ReportModal.tsx
- [ ] T122 [US3] Create received feedback page in frontend/src/pages/profile/ReceivedFeedbackPage.tsx
- [ ] T123 [US3] Create given feedback page in frontend/src/pages/profile/GivenFeedbackPage.tsx
- [ ] T124 [US3] Add report functionality to comments/feedback in frontend/src/components/feedback/
- [ ] T125 [US3] Implement useMyFeedback hook in frontend/src/hooks/useMyFeedback.ts
- [ ] T126 [US3] Implement useReport hook in frontend/src/hooks/useReport.ts

**Checkpoint**: User Story 3 complete - full feedback management working

---

## Phase 7: User Story 4 추가 기능 - OAuth 계정 관리

**Goal**: 복수 OAuth 연결 및 관리

**Independent Test**: 설정에서 다른 OAuth 연결/해제 가능

### Contract Tests

- [ ] T127 [P] [US4] Contract test for GET /me/oauth-accounts in backend/tests/contract/oauth_accounts_test.go
- [ ] T128 [P] [US4] Contract test for DELETE /me/oauth-accounts/{provider} in backend/tests/contract/oauth_unlink_test.go

### Backend Implementation

- [ ] T129 [US4] Implement OAuthAccountService for link/unlink in backend/internal/service/oauth_account.go
- [ ] T130 [US4] Implement OAuthAccountHandler in backend/internal/handler/oauth_account.go
- [ ] T131 [US4] Register OAuth account routes in backend/internal/router/user.go

### Frontend Implementation

- [ ] T132 [P] [US4] Create OAuthAccountList component in frontend/src/components/profile/OAuthAccountList.tsx
- [ ] T133 [US4] Create settings page in frontend/src/pages/profile/SettingsPage.tsx
- [ ] T134 [US4] Implement useOAuthAccounts hook in frontend/src/hooks/useOAuthAccounts.ts

**Checkpoint**: All user stories complete

---

## Phase 8: Polish & Cross-Cutting Concerns

**Purpose**: Improvements that affect multiple user stories

### Data Retention & Cleanup

- [ ] T135 Implement 30-day package expiration job in backend/cmd/jobs/cleanup.go
- [ ] T136 Add expires_at display to package list in frontend/src/pages/package/MyPackagesPage.tsx

### Security Hardening

- [ ] T137 [P] Implement input sanitization middleware in backend/internal/middleware/sanitize.go
- [ ] T138 [P] Add rate limiting middleware in backend/internal/middleware/ratelimit.go
- [ ] T139 [P] Add CORS configuration in backend/internal/middleware/cors.go
- [ ] T140 Review and harden all SQL queries for injection in backend/internal/repository/

### Documentation & Testing

- [ ] T141 [P] Add GoDoc comments to all public functions in backend/
- [ ] T142 [P] Add JSDoc comments to exported functions in frontend/src/
- [ ] T143 Run go test with coverage and ensure 80%+ on business logic in backend/
- [ ] T144 Run quickstart.md validation end-to-end

### Performance Testing

- [ ] T145 [P] Create load test for 100 concurrent users using k6 or vegeta (SC-006)

### Admin Features (Optional)

- [ ] T146 [P] Create admin middleware for admin-only routes in backend/internal/middleware/admin.go
- [ ] T147 Implement admin content review handler in backend/internal/handler/admin.go

---

## Dependencies & Execution Order

### Phase Dependencies

```
Phase 1: Setup
    ↓
Phase 2: Foundational (BLOCKS all user stories)
    ↓
Phase 3: US4 (OAuth - required for all other stories)
    ↓
Phase 4: US1 (MVP - Package creation)  ←─┐
    ↓                                    │ Can run in parallel
Phase 5: US2 (Feedback writing)        ←─┤ after US4 complete
    ↓                                    │
Phase 6: US3 (Feedback management)     ←─┘
    ↓
Phase 7: US4 추가 (OAuth management)
    ↓
Phase 8: Polish
```

### User Story Dependencies

| Story | Depends On | Can Start After |
|-------|------------|-----------------|
| US4 (OAuth) | Phase 2 | Foundational complete |
| US1 (Packages) | US4 | OAuth working |
| US2 (Feedback) | US1, US4 | Packages exist to give feedback |
| US3 (Management) | US2, US4 | Feedback exists to manage |

### Within Each User Story

1. Contract tests FIRST (must FAIL before implementation)
2. Models → Migrations
3. Repositories → Services
4. Handlers → Routes
5. Frontend components → Pages → Hooks

### Parallel Opportunities

**Phase 1 (All [P] in parallel):**
```
T003, T004, T005, T006, T007, T008
```

**Phase 2 (After T009, T010):**
```
T011, T012, T013 (models in parallel)
T017, T018 (response types in parallel)
T022, T023, T024 (OAuth providers in parallel)
T029, T030, T031 (frontend infra in parallel)
```

**Phase 4 (US1 models in parallel):**
```
T053, T054, T055, T056, T057, T058
```

**Phase 5 (US2 models in parallel):**
```
T086, T087
```

---

## Implementation Strategy

### MVP First (Phase 1-4)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational
3. Complete Phase 3: US4 (OAuth)
4. Complete Phase 4: US1 (Packages)
5. **STOP and VALIDATE**: Can users login and create packages?
6. Deploy MVP

### Incremental Delivery

1. MVP (US4 + US1) → Users can login and create packages
2. Add US2 → Users can give feedback on packages
3. Add US3 → Users can manage their feedback
4. Add US4 extras → Users can manage OAuth accounts
5. Polish → Production ready

---

## Task Summary

| Phase | Task Count | Parallel Tasks |
|-------|------------|----------------|
| Phase 1: Setup | 8 | 6 |
| Phase 2: Foundational | 24 | 12 |
| Phase 3: US4 (OAuth) | 15 | 6 |
| Phase 4: US1 (Packages) | 34 | 14 |
| Phase 5: US2 (Feedback) | 23 | 8 |
| Phase 6: US3 (Management) | 22 | 8 |
| Phase 7: US4 추가 | 8 | 3 |
| Phase 8: Polish | 13 | 7 |
| **Total** | **147** | **64** |

---

## Notes

- [P] tasks = different files, no dependencies within phase
- [Story] label maps task to specific user story for traceability
- Constitution requires TDD: Write contract tests FIRST, ensure they FAIL
- All API responses must not include author identity (Anonymity First)
- Commit after each logical task group
- Run tests after each phase checkpoint
