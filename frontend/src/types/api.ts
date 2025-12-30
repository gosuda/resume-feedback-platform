export interface User {
  id: string
  email: string
  createdAt: string
  linkedProviders: OAuthProvider[]
}

export type OAuthProvider = 'google' | 'kakao' | 'naver'

export interface AuthResponse {
  accessToken: string
  expiresIn: number
  user: User
}

export interface OAuthAccountSummary {
  provider: OAuthProvider
  email: string
  linkedAt: string
}

export interface CreatePackageRequest {
  title?: string
  resume?: {
    content: string
  }
  coverLetter?: {
    content: string
  }
  portfolio?: {
    url: string
    description?: string
  }
  consents: {
    termsOfService: boolean
    privacyPolicy: boolean
    thirdPartyDisclosure: boolean
  }
}

export interface Package {
  id: string
  title?: string
  status: 'active' | 'hidden' | 'deleted'
  createdAt: string
  expiresAt: string
}

export interface PackageSummary {
  id: string
  title?: string
  hasResume: boolean
  hasCoverLetter: boolean
  hasPortfolio: boolean
  commentCount: number
  feedbackCount: number
  createdAt: string
  expiresAt: string
}

export interface PackageDetail {
  id: string
  title?: string
  resume?: Document
  coverLetter?: Document
  portfolio?: Portfolio
  createdAt: string
  expiresAt: string
  isOwner: boolean
}

export interface Document {
  id: string
  paragraphs: Paragraph[]
}

export interface Paragraph {
  id: string
  orderIndex: number
  content: string
  commentCount: number
}

export interface Portfolio {
  id: string
  url: string
  description?: string
}

export interface FeedItem {
  id: string
  title?: string
  hasResume: boolean
  hasCoverLetter: boolean
  hasPortfolio: boolean
  createdAt: string
}

export interface CreateCommentRequest {
  content: string
}

export interface Comment {
  id: string
  content: string
  createdAt: string
}

export interface CreateFeedbackRequest {
  targetType: 'resume' | 'cover_letter' | 'portfolio' | 'package'
  targetId?: string
  content: string
}

export interface OverallFeedback {
  id: string
  targetType: 'resume' | 'cover_letter' | 'portfolio' | 'package'
  content: string
  createdAt: string
}

export interface ReceivedFeedback {
  packageId: string
  packageTitle?: string
  comments: Comment[]
  feedback: OverallFeedback[]
}

export interface CreateReportRequest {
  targetType: 'comment' | 'overall_feedback'
  targetId: string
  reason: 'spam' | 'harassment' | 'inappropriate' | 'personal_info' | 'other'
  description?: string
}

export interface ApiError {
  code: string
  message: string
  details?: Record<string, unknown>
}

export interface PaginatedResponse<T> {
  items: T[]
  nextCursor?: string
}

export interface ListResponse<T> {
  [key: string]: T[] | number
}
