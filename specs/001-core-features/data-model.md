# Data Model: RFP Core Features

**Date**: 2025-12-26
**Spec**: [spec.md](./spec.md)
**Plan**: [plan.md](./plan.md)

## Entity Relationship Diagram (ERD)

```
┌─────────────────┐       ┌──────────────────┐
│      User       │───1:N─│   OAuthAccount   │
└────────┬────────┘       └──────────────────┘
         │
         │1:N
         ▼
┌──────────────────────┐
│  ApplicationPackage  │
└──────────┬───────────┘
           │
     ┌─────┼─────┬─────────────────┐
     │1:1  │1:1  │1:1              │1:N
     ▼     ▼     ▼                 ▼
┌────────┐ ┌───────────┐ ┌──────────┐ ┌───────────────┐
│ Resume │ │CoverLetter│ │Portfolio │ │ConsentRecord  │
└───┬────┘ └────┬──────┘ └────┬─────┘ └───────────────┘
    │1:N        │1:N          │
    ▼           ▼             │
┌───────────┐                 │
│ Paragraph │                 │
└─────┬─────┘                 │
      │1:N                    │
      ▼                       │
┌──────────┐                  │
│ Comment  │                  │
└──────────┘                  │
                              │
         ┌────────────────────┤
         │                    │
         ▼                    ▼
┌─────────────────┐   ┌─────────────────┐
│ OverallFeedback │   │     Report      │
│   (Document)    │   │  (Comment/FB)   │
└─────────────────┘   └─────────────────┘
```

---

## Entities

### User

사용자 계정 (OAuth 전용 인증)

| Field | Type | Constraints | Description |
|-------|------|-------------|-------------|
| id | UUID | PK | 고유 식별자 |
| email | VARCHAR(255) | UNIQUE, NOT NULL | 이메일 주소 |
| created_at | TIMESTAMP | NOT NULL | 계정 생성일 |
| updated_at | TIMESTAMP | NOT NULL | 최종 수정일 |
| last_login_at | TIMESTAMP | | 최근 로그인 시간 |
| is_admin | BOOLEAN | DEFAULT false | 관리자 여부 |

**Indexes**: `email`
**Validation**: Email format validation

---

### OAuthAccount

OAuth 제공자 연동 정보

| Field | Type | Constraints | Description |
|-------|------|-------------|-------------|
| id | UUID | PK | 고유 식별자 |
| user_id | UUID | FK(User), NOT NULL | 사용자 참조 |
| provider | VARCHAR(50) | NOT NULL | 제공자 (google, kakao, naver) |
| provider_user_id | VARCHAR(255) | NOT NULL | 제공자별 사용자 ID |
| email | VARCHAR(255) | | OAuth 이메일 |
| name | VARCHAR(255) | | 사용자 이름 |
| profile_picture_url | TEXT | | 프로필 이미지 URL |
| created_at | TIMESTAMP | NOT NULL | 연동일 |
| updated_at | TIMESTAMP | NOT NULL | 최종 수정일 |

**Indexes**: `(provider, provider_user_id)` UNIQUE, `user_id`
**Validation**: Provider must be one of: google, kakao, naver

---

### ApplicationPackage

지원서 세트 (이력서 + 자기소개서 + 포트폴리오)

| Field | Type | Constraints | Description |
|-------|------|-------------|-------------|
| id | UUID | PK | 고유 식별자 |
| user_id | UUID | FK(User), NOT NULL | 작성자 참조 |
| title | VARCHAR(200) | | 지원서 제목 (선택) |
| status | VARCHAR(20) | NOT NULL, DEFAULT 'active' | 상태 |
| created_at | TIMESTAMP | NOT NULL | 생성일 |
| updated_at | TIMESTAMP | NOT NULL | 수정일 |
| expires_at | TIMESTAMP | NOT NULL | 만료일 (30일 후) |

**Indexes**: `user_id`, `status`, `expires_at`
**Status Values**: active, hidden, deleted
**Validation**:
- User can have max 5 active packages (FR-005)
- At least one of Resume, CoverLetter, or Portfolio required (FR-002)

---

### Resume

이력서 (마크다운)

| Field | Type | Constraints | Description |
|-------|------|-------------|-------------|
| id | UUID | PK | 고유 식별자 |
| package_id | UUID | FK(ApplicationPackage), UNIQUE | 지원서 세트 참조 |
| content | TEXT | NOT NULL | 마크다운 내용 |
| created_at | TIMESTAMP | NOT NULL | 생성일 |
| updated_at | TIMESTAMP | NOT NULL | 수정일 |

**Indexes**: `package_id`

---

### CoverLetter

자기소개서 (마크다운)

| Field | Type | Constraints | Description |
|-------|------|-------------|-------------|
| id | UUID | PK | 고유 식별자 |
| package_id | UUID | FK(ApplicationPackage), UNIQUE | 지원서 세트 참조 |
| content | TEXT | NOT NULL | 마크다운 내용 |
| created_at | TIMESTAMP | NOT NULL | 생성일 |
| updated_at | TIMESTAMP | NOT NULL | 수정일 |

**Indexes**: `package_id`

---

### Portfolio

포트폴리오 (URL 링크)

| Field | Type | Constraints | Description |
|-------|------|-------------|-------------|
| id | UUID | PK | 고유 식별자 |
| package_id | UUID | FK(ApplicationPackage), UNIQUE | 지원서 세트 참조 |
| url | TEXT | NOT NULL | 포트폴리오 URL |
| description | TEXT | | 설명 (선택) |
| created_at | TIMESTAMP | NOT NULL | 생성일 |
| updated_at | TIMESTAMP | NOT NULL | 수정일 |

**Indexes**: `package_id`
**Validation**: URL format validation (FR-011)

---

### Paragraph

서류의 단락 (댓글 가능 단위)

| Field | Type | Constraints | Description |
|-------|------|-------------|-------------|
| id | UUID | PK | 고유 식별자 |
| document_type | VARCHAR(20) | NOT NULL | 서류 유형 (resume, cover_letter) |
| document_id | UUID | NOT NULL | 서류 ID (Resume 또는 CoverLetter) |
| order_index | INTEGER | NOT NULL | 단락 순서 (0부터 시작) |
| content | TEXT | NOT NULL | 단락 텍스트 내용 |
| created_at | TIMESTAMP | NOT NULL | 생성일 |

**Indexes**: `(document_type, document_id)`, `(document_type, document_id, order_index)` UNIQUE
**Document Type Values**: resume, cover_letter

---

### Comment

단락별 댓글

| Field | Type | Constraints | Description |
|-------|------|-------------|-------------|
| id | UUID | PK | 고유 식별자 |
| paragraph_id | UUID | FK(Paragraph), NOT NULL | 단락 참조 |
| author_id | UUID | FK(User), NOT NULL | 작성자 참조 |
| content | TEXT | NOT NULL | 댓글 내용 |
| status | VARCHAR(20) | NOT NULL, DEFAULT 'visible' | 상태 |
| report_count | INTEGER | DEFAULT 0 | 신고 횟수 |
| created_at | TIMESTAMP | NOT NULL | 생성일 |
| updated_at | TIMESTAMP | NOT NULL | 수정일 |

**Indexes**: `paragraph_id`, `author_id`, `status`
**Status Values**: visible, hidden, deleted
**Validation**:
- Minimum 20 characters (FR-018)
- Author cannot comment on own documents (FR-024)

---

### OverallFeedback

총평 (서류별 또는 전체)

| Field | Type | Constraints | Description |
|-------|------|-------------|-------------|
| id | UUID | PK | 고유 식별자 |
| package_id | UUID | FK(ApplicationPackage), NOT NULL | 지원서 세트 참조 |
| target_type | VARCHAR(20) | NOT NULL | 대상 유형 |
| target_id | UUID | | 대상 ID (서류별인 경우) |
| author_id | UUID | FK(User), NOT NULL | 작성자 참조 |
| content | TEXT | NOT NULL | 총평 내용 |
| status | VARCHAR(20) | NOT NULL, DEFAULT 'visible' | 상태 |
| report_count | INTEGER | DEFAULT 0 | 신고 횟수 |
| created_at | TIMESTAMP | NOT NULL | 생성일 |
| updated_at | TIMESTAMP | NOT NULL | 수정일 |

**Indexes**: `package_id`, `(target_type, target_id)`, `author_id`, `status`
**Target Type Values**: resume, cover_letter, portfolio, package (전체)
**Status Values**: visible, hidden, deleted
**Validation**:
- Minimum 50 characters (FR-022)
- Author cannot give feedback on own documents (FR-024)

---

### ConsentRecord

동의 기록 (개인정보보호법 준수)

| Field | Type | Constraints | Description |
|-------|------|-------------|-------------|
| id | UUID | PK | 고유 식별자 |
| user_id | UUID | FK(User), NOT NULL | 사용자 참조 |
| package_id | UUID | FK(ApplicationPackage), NOT NULL | 지원서 세트 참조 |
| consent_type | VARCHAR(50) | NOT NULL | 동의 유형 |
| consent_version | VARCHAR(20) | NOT NULL | 동의 문서 버전 |
| consented_at | TIMESTAMP | NOT NULL | 동의 일시 |
| ip_address | VARCHAR(45) | | IP 주소 (암호화) |

**Indexes**: `user_id`, `package_id`, `consent_type`
**Consent Type Values**: terms_of_service, privacy_policy, third_party_disclosure
**Retention**: 최소 3년 보관 (개인정보보호법)

---

### Report

신고 기록

| Field | Type | Constraints | Description |
|-------|------|-------------|-------------|
| id | UUID | PK | 고유 식별자 |
| reporter_id | UUID | FK(User), NOT NULL | 신고자 참조 |
| target_type | VARCHAR(20) | NOT NULL | 대상 유형 |
| target_id | UUID | NOT NULL | 대상 ID |
| reason | VARCHAR(50) | NOT NULL | 신고 사유 |
| description | TEXT | | 상세 설명 (선택) |
| status | VARCHAR(20) | NOT NULL, DEFAULT 'pending' | 처리 상태 |
| reviewed_by | UUID | FK(User) | 검토 관리자 |
| reviewed_at | TIMESTAMP | | 검토 일시 |
| created_at | TIMESTAMP | NOT NULL | 신고 일시 |

**Indexes**: `(target_type, target_id)`, `reporter_id`, `status`
**Target Type Values**: comment, overall_feedback
**Status Values**: pending, reviewed, dismissed, action_taken
**Reason Values**: spam, harassment, inappropriate, personal_info, other

---

### AuditLog

보안 감사 로그 (FR-034)

| Field | Type | Constraints | Description |
|-------|------|-------------|-------------|
| id | UUID | PK | 고유 식별자 |
| user_id | UUID | FK(User) | 사용자 참조 (nullable for failed logins) |
| action | VARCHAR(50) | NOT NULL | 액션 유형 |
| resource_type | VARCHAR(50) | | 리소스 유형 |
| resource_id | UUID | | 리소스 ID |
| ip_address | VARCHAR(45) | | IP 주소 |
| user_agent | TEXT | | User Agent |
| metadata | JSONB | | 추가 메타데이터 |
| created_at | TIMESTAMP | NOT NULL | 발생 시간 |

**Indexes**: `user_id`, `action`, `created_at`
**Action Values**: login, logout, login_failed, account_created, account_linked, package_created, package_deleted, etc.

---

## State Transitions

### ApplicationPackage Status

```
                 ┌─────────┐
        create   │ active  │
        ────────►│         │
                 └────┬────┘
                      │
          ┌───────────┼───────────┐
          │ 3+ reports│           │ user delete
          ▼           │           ▼
    ┌──────────┐      │     ┌──────────┐
    │  hidden  │      │     │ deleted  │
    └────┬─────┘      │     └──────────┘
         │            │
  admin  │            │ 30 days expire
  review │            │
    ┌────┴─────┐      │
    ▼          ▼      ▼
┌────────┐ ┌──────────┐
│ active │ │ deleted  │
└────────┘ └──────────┘
```

### Comment/OverallFeedback Status

```
         create
         ──────►  ┌─────────┐
                  │ visible │
                  └────┬────┘
                       │ report_count >= 3
                       ▼
                  ┌─────────┐
                  │ hidden  │
                  └────┬────┘
                       │
            ┌──────────┴──────────┐
            │ admin restore       │ admin delete
            ▼                     ▼
       ┌─────────┐          ┌─────────┐
       │ visible │          │ deleted │
       └─────────┘          └─────────┘
```

---

## Database Migrations

### Migration Order

1. Create `users` table
2. Create `oauth_accounts` table
3. Create `application_packages` table
4. Create `resumes` table
5. Create `cover_letters` table
6. Create `portfolios` table
7. Create `paragraphs` table
8. Create `comments` table
9. Create `overall_feedbacks` table
10. Create `consent_records` table
11. Create `reports` table
12. Create `audit_logs` table

---

## Indexes Summary

### Performance Critical
- `application_packages(user_id, status)` - 사용자별 활성 패키지 조회
- `paragraphs(document_type, document_id)` - 서류별 단락 조회
- `comments(paragraph_id, status)` - 단락별 댓글 조회
- `overall_feedbacks(package_id, status)` - 패키지별 총평 조회

### Soft Delete Support
- `application_packages(expires_at)` - 만료된 패키지 정리
- `comments(status)` - 숨겨진 댓글 필터링
- `overall_feedbacks(status)` - 숨겨진 총평 필터링

### Uniqueness
- `oauth_accounts(provider, provider_user_id)` - OAuth 중복 방지
- `paragraphs(document_type, document_id, order_index)` - 단락 순서 보장
