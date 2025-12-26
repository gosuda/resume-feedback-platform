# Research: RFP Core Features

**Date**: 2025-12-26
**Spec**: [spec.md](./spec.md)
**Plan**: [plan.md](./plan.md)

## Research Tasks Completed

1. Go Web Framework Selection (Gin vs Echo vs Chi)
2. React State Management (Zustand vs Redux Toolkit vs React Query)
3. Korean OAuth Providers (Kakao, Naver) Integration
4. Markdown Parsing in Go (goldmark vs blackfriday vs gomarkdown)

---

## 1. Go Web Framework: Echo

### Decision
**Echo** - HTTP router and web framework for Go

### Rationale
- Best OAuth integration support with native middleware
- Rich ecosystem of official middleware (CORS, JWT, logging, rate-limiting)
- Excellent testing support with echo.New() for isolated tests
- Good performance (~35,000 req/sec, sufficient for 100 concurrent users)
- Better documentation with auth examples
- Context-aware middleware lifecycle

### Alternatives Considered

| Framework | Pros | Cons |
|-----------|------|------|
| Gin | Highest performance (~40k req/sec), largest community | More DIY approach to OAuth, less flexible middleware |
| Chi | Most Go-idiomatic, best for clean architecture | Minimal OAuth scaffolding, smaller ecosystem |

### Implementation Notes
```go
// Echo setup with OAuth
e := echo.New()
e.Use(middleware.Logger())
e.Use(middleware.Recover())
e.Use(middleware.CORS())
```

---

## 2. React State Management: Zustand + React Query

### Decision
**Hybrid approach**: Zustand for client state + React Query for server state

### Rationale
- Clear separation of concerns (client vs server state)
- Minimal bundle size (~12 KB combined)
- Excellent TypeScript support with automatic inference
- React Query handles API caching automatically
- Zustand provides simple, direct state updates

### Architecture

| Layer | Library | Purpose |
|-------|---------|---------|
| Client State | Zustand | Auth tokens, UI state, form state |
| Form State | react-hook-form | Markdown editor, validation |
| Server State | React Query | API data, caching, mutations |

### Alternatives Considered

| Solution | Pros | Cons |
|----------|------|------|
| Redux Toolkit only | Single solution | 33 KB overhead, more boilerplate |
| React Query only | Great for API | Not ideal for client state |
| Zustand only | Smallest size | Manual API caching needed |

### Implementation Notes
```typescript
// Zustand for auth
const useAuthStore = create<AuthState>()(
  persist(
    (set) => ({
      user: null,
      setUser: (user) => set({ user }),
      logout: () => set({ user: null }),
    }),
    { name: 'auth-store' }
  )
);

// React Query for API
const { data } = useQuery({
  queryKey: ['feedback', packageId],
  queryFn: () => api.getFeedback(packageId),
  staleTime: 1000 * 60 * 5,
});
```

---

## 3. OAuth Integration: Kakao, Naver, Google

### Decision
Use `golang.org/x/oauth2` for all providers with custom endpoint configuration

### Provider Endpoints

| Provider | Auth URL | Token URL | User Info URL |
|----------|----------|-----------|---------------|
| Google | `accounts.google.com/o/oauth2/auth` | `oauth2.googleapis.com/token` | `www.googleapis.com/oauth2/v2/userinfo` |
| Kakao | `kauth.kakao.com/oauth/authorize` | `kauth.kakao.com/oauth/token` | `kapi.kakao.com/v2/user/me` |
| Naver | `nid.naver.com/oauth2.0/authorize` | `nid.naver.com/oauth2.0/token` | `openapi.naver.com/v1/nid/me` |

### Required Scopes for Email Access

| Provider | Scopes |
|----------|--------|
| Google | `openid`, `email`, `profile` |
| Kakao | `openid`, `profile`, `account_email` |
| Naver | `profile`, `email` |

### Security Best Practices
- Store only `provider`, `provider_user_id`, `email` in database
- Encrypt refresh tokens with AES-256-GCM
- Use CSRF protection with state parameter (mandatory for Naver)
- Store access tokens in Redis with short expiration
- Environment variables for client secrets

### Token Expiration

| Provider | Access Token | Refresh Token |
|----------|-------------|---------------|
| Google | 1 hour | Never (until revoked) |
| Kakao | 12 hours | 180 days |
| Naver | 1 hour | 2 weeks |

---

## 4. Markdown Parsing: goldmark

### Decision
**goldmark** - Modern markdown parser for Go

### Rationale
- Excellent AST-based paragraph extraction
- Built-in HTML escaping for XSS prevention
- Full UTF-8 support (Korean text works perfectly)
- Active maintenance and modern design
- Plugin architecture for extensibility
- CommonMark 0.30 compliant

### Alternatives Considered

| Library | Pros | Cons |
|---------|------|------|
| blackfriday | Very fast, mature | No built-in sanitization, minimal maintenance |
| gomarkdown | Strong AST | Slower performance, smaller community |

### Paragraph Extraction Strategy
```go
// Split by empty lines (paragraph boundary)
// goldmark AST provides Paragraph nodes directly
for child := doc.FirstChild(); child != nil; child = child.NextSibling() {
    if para, ok := child.(*ast.Paragraph); ok {
        // Extract paragraph text
    }
}
```

### Security
- goldmark escapes HTML by default
- For additional sanitization, pair with `bluemonday`

---

## 5. Additional Technology Decisions

### Database: PostgreSQL 14+
- Required by constitution
- GORM as ORM for Go
- UUID primary keys for security

### Session Management: Redis
- Store access tokens with short expiration
- Store OAuth state for CSRF protection
- Session data with 24-hour TTL

### API Specification: OpenAPI 3.0+
- Required by constitution (API First principle)
- JSON response format
- Standardized error responses

---

## Dependencies Summary

### Backend (Go)
```go
// Core
github.com/labstack/echo/v4           // HTTP framework
gorm.io/gorm                          // ORM
gorm.io/driver/postgres               // PostgreSQL driver

// Auth
golang.org/x/oauth2                   // OAuth2 client

// Markdown
github.com/yuin/goldmark              // Markdown parser
github.com/microcosm-cc/bluemonday    // HTML sanitizer

// Utils
github.com/joho/godotenv              // Environment config
github.com/go-redis/redis/v9          // Redis client
github.com/golang-jwt/jwt/v5          // JWT handling
github.com/stretchr/testify           // Testing
```

### Frontend (React)
```json
{
  "@tanstack/react-query": "^5.x",
  "zustand": "^4.x",
  "react-hook-form": "^7.x",
  "react-router-dom": "^6.x",
  "axios": "^1.x",
  "react-markdown": "^9.x",
  "@uiw/react-md-editor": "^4.x"
}
```

---

## Open Questions Resolved

| Question | Resolution |
|----------|------------|
| Which Go framework? | Echo - best OAuth support |
| Which state management? | Zustand + React Query hybrid |
| How to parse markdown paragraphs? | goldmark AST traversal |
| Korean OAuth provider details? | Kakao: account_email scope, Naver: email scope |
| How to store OAuth tokens? | Encrypted in Redis (access), encrypted in DB (refresh) |
