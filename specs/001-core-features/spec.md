# Feature Specification: RFP Core Features

**Feature Branch**: `001-core-features`
**Created**: 2025-12-26
**Status**: Draft
**Input**: User description: "RFP 의 기본 기능에 대한 스펙 문서 작성"

## User Scenarios & Testing *(mandatory)*

### User Story 1 - 지원서 세트 작성 및 피드백 요청 (Priority: P1)

취업 준비 중인 개발자가 지원서 세트(이력서, 자기소개서, 포트폴리오)를 작성하고 익명으로 커뮤니티 피드백을 요청한다. 세 가지 서류는 하나의 세트로 함께 표시되며, 일부 항목은 선택적으로 비워둘 수 있다. 제출 전 제3자 제공 동의를 받아 개인정보보호법을 준수한다.

**Why this priority**: 핵심 가치 제안의 기본 기능. 지원서를 작성하고 피드백을 요청할 수 없다면 플랫폼의 존재 이유가 없다.

**Independent Test**: 사용자가 지원서 세트(일부 또는 전체)를 작성하고 동의 후 피드백 요청을 생성할 수 있으며, 세 서류가 함께 표시되고 커뮤니티에 익명으로 게시되는 것을 확인

**Acceptance Scenarios**:

1. **Given** 로그인된 사용자가 있을 때, **When** 지원서 작성 페이지에 접근하면, **Then** 이력서, 자기소개서(마크다운 에디터), 포트폴리오(URL 입력) 세 가지 입력 영역과 함께 "개인정보(이름, 연락처, 주소 등)를 포함하지 마세요" 경고 문구가 표시된다
2. **Given** 사용자가 지원서를 작성할 때, **When** 이력서만 작성하고 나머지는 비워두면, **Then** 이력서만 포함된 지원서 세트가 생성된다
3. **Given** 사용자가 지원서를 작성할 때, **When** 세 가지 모두 비워두고 제출하면, **Then** 최소 하나의 항목이 필요하다는 오류 메시지가 표시된다
4. **Given** 사용자가 지원서 제출을 시도할 때, **When** 제출 버튼을 클릭하면, **Then** "개인정보(이름, 연락처, 주소 등)를 모두 삭제하셨나요?" 확인 알럿이 표시된다
5. **Given** 개인정보 확인 알럿이 표시될 때, **When** 사용자가 확인을 누르면, **Then** 이용약관, 개인정보처리방침, 제3자 제공 동의 체크박스가 표시된다
6. **Given** 동의 화면이 표시될 때, **When** 모든 필수 동의 항목에 체크하지 않으면, **Then** 제출이 불가하다
7. **Given** 동의 화면이 표시될 때, **When** 모든 필수 동의 항목에 체크하고 제출하면, **Then** 동의 내역이 기록되고 지원서가 게시된다
8. **Given** 지원서 세트가 작성되었을 때, **When** 시스템이 마크다운을 처리하면, **Then** 이력서와 자기소개서는 단락별로 분할되어 댓글을 달 수 있는 형태로 표시된다
9. **Given** 피드백 요청이 생성되었을 때, **When** 다른 사용자가 피드 목록을 조회하면, **Then** 요청자의 신원 정보 없이 지원서 세트가 함께 표시된다
10. **Given** 사용자가 마크다운을 작성할 때, **When** 미리보기를 클릭하면, **Then** 렌더링된 결과물을 확인할 수 있다

---

### User Story 2 - 단락별 댓글 및 총평 작성 (Priority: P2)

커뮤니티 멤버가 다른 사용자의 지원서 세트에 대해 익명 피드백을 제공한다:
- 이력서/자기소개서: 단락별 댓글 + 서류별 총평
- 포트폴리오: 총평만
- 지원서 세트 전체에 대한 종합 총평

**Why this priority**: 플랫폼의 양방향 가치를 완성하는 기능. 단락별 댓글은 구체적인 개선점을, 총평은 전반적인 인상과 조언을 제공한다.

**Independent Test**: 사용자가 지원서 세트의 각 서류에 적절한 피드백을 작성하고, 요청자가 확인할 수 있음

**Acceptance Scenarios**:

1. **Given** 로그인된 사용자가 지원서 세트를 보고 있을 때, **When** 이력서/자기소개서의 특정 단락 옆 댓글 버튼을 클릭하고 내용을 작성하면, **Then** 해당 단락에 익명 댓글이 추가된다
2. **Given** 로그인된 사용자가 지원서 세트를 보고 있을 때, **When** 각 서류(이력서/자기소개서/포트폴리오) 하단의 총평 영역에 피드백을 작성하면, **Then** 해당 서류에 대한 총평이 익명으로 저장된다
3. **Given** 로그인된 사용자가 지원서 세트를 보고 있을 때, **When** 지원서 전체에 대한 종합 총평을 작성하면, **Then** 지원서 세트 전체에 대한 피드백이 저장된다
4. **Given** 포트폴리오만 있는 항목을 볼 때, **When** 피드백을 작성하면, **Then** 총평만 작성할 수 있고 단락별 댓글 옵션은 없다
5. **Given** 피드백이 작성되었을 때, **When** 요청자가 피드백을 조회하면, **Then** 피드백 작성자의 신원 없이 피드백 내용만 확인할 수 있다

---

### User Story 3 - 피드백 목록 조회 및 관리 (Priority: P3)

사용자가 자신이 받은 피드백과 작성한 피드백을 조회하고 관리한다.

**Why this priority**: 피드백의 가치를 지속적으로 활용하기 위한 기능.

**Independent Test**: 사용자가 받은 피드백 목록과 작성한 피드백 목록을 각각 조회할 수 있음

**Acceptance Scenarios**:

1. **Given** 로그인된 사용자가 있을 때, **When** "받은 피드백" 메뉴에 접근하면, **Then** 자신의 지원서 세트에 달린 모든 댓글과 총평을 서류별로 확인할 수 있다
2. **Given** 로그인된 사용자가 지원서 상세 페이지를 볼 때, **When** 각 서류 탭을 선택하면, **Then** 해당 서류의 단락별 댓글과 총평을 확인할 수 있다
3. **Given** 로그인된 사용자가 있을 때, **When** "작성한 피드백" 메뉴에 접근하면, **Then** 자신이 작성한 댓글과 총평 목록을 확인할 수 있다
4. **Given** 사용자가 지원서 세트를 삭제할 때, **When** 삭제를 확인하면, **Then** 관련 모든 댓글 및 총평과 함께 삭제된다

---

### User Story 4 - 사용자 계정 관리 (Priority: P4)

사용자가 소셜 로그인(Google, Kakao, Naver)으로 계정을 생성하고 로그인/로그아웃한다. 별도의 아이디/비밀번호 없이 OAuth만 사용한다.

**Why this priority**: 익명성을 유지하면서도 사용자 식별이 필요한 기반 기능.

**Independent Test**: 사용자가 소셜 로그인으로 회원가입, 로그인, 로그아웃을 수행할 수 있음

**Acceptance Scenarios**:

1. **Given** 비로그인 사용자가 있을 때, **When** Google 로그인 버튼을 클릭하면, **Then** Google OAuth 인증 후 계정이 생성되고 로그인된다
2. **Given** 비로그인 사용자가 있을 때, **When** Kakao 로그인 버튼을 클릭하면, **Then** Kakao OAuth 인증 후 계정이 생성되고 로그인된다
3. **Given** 비로그인 사용자가 있을 때, **When** Naver 로그인 버튼을 클릭하면, **Then** Naver OAuth 인증 후 계정이 생성되고 로그인된다
4. **Given** 로그인된 사용자가 있을 때, **When** 로그아웃 버튼을 클릭하면, **Then** 세션이 종료되고 비로그인 상태로 전환된다
5. **Given** 기존 계정이 있을 때, **When** 동일 이메일의 다른 OAuth로 로그인하면, **Then** 기존 계정에 새 OAuth가 연결된다
6. **Given** 로그인된 사용자가 있을 때, **When** 설정에서 다른 OAuth를 연결하면, **Then** 해당 OAuth로도 로그인 가능해진다

---

### Edge Cases

- 지원서 세트의 모든 항목이 비어있는 경우 제출 방지
- 마크다운 문법이 잘못된 경우 에러 처리 또는 그대로 표시
- 단락이 너무 길 경우 (예: 1000자 이상) 분할 기준
- 포트폴리오 링크가 유효하지 않거나 접근 불가한 경우
- 동일 사용자가 같은 단락에 여러 댓글 작성: 허용 (제한 없음)
- 악의적인 피드백(비방, 욕설): 신고 → 3회 이상 신고 시 자동 숨김 → 관리자 검토
- 지원서 세트가 삭제된 후 해당 피드백에 접근하려고 할 때
- 마크다운에 이미지 링크가 포함된 경우 처리 방법
- 기존 지원서 세트 수정 시 이미 달린 댓글 처리 방법
- 사용자가 개인정보 확인 알럿에서 "취소"를 누른 경우 작성 화면으로 복귀
- 경고에도 불구하고 개인정보가 포함된 서류가 게시된 경우 신고/삭제 처리

## Requirements *(mandatory)*

### Functional Requirements

**지원서 세트 관리**
- **FR-001**: System MUST allow users to create an application package containing resume, cover letter, and portfolio
- **FR-002**: System MUST allow any combination of the three document types (at least one required)
- **FR-003**: System MUST display all documents in a package together as a unified view
- **FR-004**: System MUST allow users to delete their own application packages
- **FR-005**: System MUST limit each user to a maximum of 5 active application packages

**이력서/자기소개서 작성**
- **FR-006**: System MUST provide a markdown editor for creating resume and cover letter
- **FR-007**: System MUST display real-time markdown preview
- **FR-008**: System MUST automatically parse markdown content into paragraphs (based on empty lines)
- **FR-009**: System MUST display each paragraph as a separate commentable section

**포트폴리오 링크**
- **FR-010**: System MUST allow users to submit portfolio as URL link with optional description
- **FR-011**: System MUST validate URL format before submission

**피드백 요청**
- **FR-012**: System MUST allow users to create feedback requests for application packages
- **FR-013**: System MUST display all feedback requests in a chronological feed
- **FR-014**: System MUST display application packages without revealing the requester's identity

**단락별 댓글 (이력서/자기소개서)**
- **FR-015**: System MUST allow users to write comments on specific paragraphs
- **FR-016**: System MUST display comments adjacent to their corresponding paragraphs
- **FR-017**: System MUST show comment count for each paragraph
- **FR-018**: System MUST enforce minimum comment length of 20 characters

**총평**
- **FR-019**: System MUST allow users to write overall feedback for each document type
- **FR-020**: System MUST allow users to write comprehensive feedback for the entire application package
- **FR-021**: System MUST display overall feedback separately from paragraph comments
- **FR-022**: System MUST enforce minimum feedback length of 50 characters

**익명성**
- **FR-023**: System MUST ensure comment and feedback author identity is never revealed
- **FR-024**: System MUST prevent users from writing feedback on their own documents

**OAuth 인증 (소셜 로그인 전용)**
- **FR-025**: System MUST provide Google OAuth login option
- **FR-026**: System MUST provide Kakao OAuth login option
- **FR-027**: System MUST provide Naver OAuth login option
- **FR-028**: System MUST create new account on first OAuth login
- **FR-029**: System MUST link OAuth to existing account if same email already exists
- **FR-030**: System MUST allow users to link multiple OAuth providers to single account
- **FR-031**: System MUST store only necessary OAuth data (provider, provider user ID, email)
- **FR-032**: System MUST provide logout functionality
- **FR-033**: System MUST require login for all features including viewing feed list

**보안 및 프라이버시**
- **FR-034**: System MUST log all security-related events (login, logout, account changes)
- **FR-035**: System MUST sanitize all user inputs to prevent injection attacks

**개인정보 보호 안내**
- **FR-036**: System MUST display warning message about not including personal information on the writing page
- **FR-037**: System MUST show confirmation alert asking "Have you removed all personal information?" before submission
- **FR-038**: System MUST require user to confirm the personal information removal alert before proceeding

**제3자 제공 동의**
- **FR-039**: System MUST display consent form after personal information confirmation
- **FR-040**: System MUST require agreement to Terms of Service, Privacy Policy, and Third-party Disclosure
- **FR-041**: System MUST record consent history with timestamp for each submission
- **FR-042**: System MUST block submission if required consents are not given
- **FR-043**: System MUST provide links to full text of Terms of Service and Privacy Policy

**콘텐츠 모더레이션**
- **FR-044**: System MUST provide a report button for each comment and feedback
- **FR-045**: System MUST auto-hide content that receives 3 or more reports
- **FR-046**: System MUST notify administrators when content is auto-hidden for review
- **FR-047**: System MUST allow administrators to restore or permanently delete reported content

**데이터 보존**
- **FR-048**: System MUST automatically delete application packages 30 days after creation
- **FR-049**: System MUST delete all associated feedback and comments when an application package is deleted

### Key Entities

- **User**: 플랫폼 사용자. 이메일, 생성일, 마지막 로그인 시간 (비밀번호 없음 - OAuth 전용)
- **OAuthAccount**: OAuth 연동 정보. 사용자 참조, 제공자(Google/Kakao/Naver), 제공자 사용자 ID, 연동일
- **ApplicationPackage**: 지원서 세트. 이력서/자기소개서/포트폴리오를 하나로 묶은 단위. 생성일, 소유자 참조, 상태
- **Resume**: 이력서. 지원서 세트 참조, 마크다운 내용 (선택적)
- **CoverLetter**: 자기소개서. 지원서 세트 참조, 마크다운 내용 (선택적)
- **Portfolio**: 포트폴리오. 지원서 세트 참조, URL, 설명 (선택적)
- **Paragraph**: 서류의 단락. 이력서/자기소개서 참조, 순서 번호, 텍스트 내용
- **Comment**: 단락별 댓글. 단락 참조, 작성자 참조, 내용, 생성일
- **OverallFeedback**: 총평. 대상 참조(서류 또는 지원서 세트), 유형(서류별/종합), 작성자 참조, 내용, 생성일
- **ConsentRecord**: 동의 기록. 사용자 참조, 지원서 세트 참조, 동의 항목(이용약관/개인정보처리방침/제3자제공), 동의 일시, 동의 버전

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Users can complete application package creation in under 10 minutes
- **SC-002**: System correctly parses 95% of markdown documents into meaningful paragraphs
- **SC-003**: Users can write and submit a paragraph comment in under 1 minute
- **SC-004**: Users can write and submit overall feedback in under 5 minutes
- **SC-005**: 90% of users can successfully complete their first feedback request on first attempt
- **SC-006**: System supports at least 100 concurrent users without performance degradation
- **SC-007**: All user identities remain anonymous - 0% identity leakage in feedback interactions
- **SC-008**: 80% of feedback requests receive at least one feedback within 48 hours

## Clarifications

### Session 2025-12-26

- Q: 한 사용자가 동시에 보유할 수 있는 지원서 세트 개수는? → A: 최대 5개까지 동시 보유 가능
- Q: 악의적인 피드백(욕설, 비방) 처리 방식은? → A: 신고 + 일정 횟수 이상 신고 시 자동 숨김 + 관리자 최종 검토
- Q: 지원서 세트 보존 기간은? → A: 30일 후 자동 삭제
- Q: 동일 지원서에 피드백 여러 번 작성 가능 여부는? → A: 제한 없음 (동일 지원서에 여러 번 피드백 가능)
- Q: 비로그인 사용자 접근 범위는? → A: 모든 기능 로그인 필수 (피드 목록 포함)

## Assumptions

- 사용자는 한국어 또는 영어로 서류를 작성한다
- 피드백에 대한 "좋아요" 또는 평점 기능은 초기 범위에 포함되지 않는다
- 인증은 OAuth 전용이며 별도의 아이디/비밀번호를 제공하지 않는다
- OAuth 인증은 Google, Kakao, Naver 세 가지만 지원하며, 추후 확장 가능하다
- OAuth 제공자의 API 정책 변경 시 영향을 받을 수 있다
- 사용자가 모든 OAuth 연결을 해제하면 계정 접근이 불가능해진다
- 마크다운 에디터는 기본적인 문법(제목, 목록, 굵게, 기울임, 링크)을 지원한다
- 포트폴리오 링크의 유효성은 URL 형식만 검증하고, 실제 접근 가능 여부는 확인하지 않는다
- 마크다운 내 이미지 링크는 렌더링하지 않고 텍스트로 표시한다
- 지원서 세트는 생성 후 수정 불가 (수정 필요 시 삭제 후 재생성)
- 이용약관 및 개인정보처리방침 문서는 별도로 준비되어야 하며, 법률 검토가 필요하다
- 동의 기록은 개인정보보호법 요구사항에 따라 최소 3년간 보관한다
