package testutil

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/resume-feedback-platform/backend/internal/models"
)

// MockAuthService mocks the auth service for testing
type MockAuthService struct {
	HandleOAuthLoginFn    func(ctx context.Context, provider models.OAuthProvider, userInfo *MockUserInfo, ipAddress, userAgent string) (*MockAuthResult, error)
	GetCurrentUserFn      func(ctx context.Context, userID uuid.UUID) (*models.User, error)
	LogoutFn              func(ctx context.Context, userID uuid.UUID, ipAddress, userAgent string) error
	GetLinkedProvidersFn  func(ctx context.Context, userID uuid.UUID) ([]string, error)
	GetLinkedAccountsFn   func(ctx context.Context, userID uuid.UUID) ([]models.OAuthAccount, error)
	UnlinkOAuthAccountFn  func(ctx context.Context, userID uuid.UUID, provider models.OAuthProvider, ipAddress, userAgent string) error
	DeleteAccountFn       func(ctx context.Context, userID uuid.UUID, ipAddress, userAgent string) error
}

type MockUserInfo struct {
	ID    string
	Email string
	Name  string
}

type MockAuthResult struct {
	User        *models.User
	AccessToken string
	ExpiresAt   time.Time
}

func (m *MockAuthService) GetCurrentUser(ctx context.Context, userID uuid.UUID) (*models.User, error) {
	if m.GetCurrentUserFn != nil {
		return m.GetCurrentUserFn(ctx, userID)
	}
	return TestUser(), nil
}

func (m *MockAuthService) Logout(ctx context.Context, userID uuid.UUID, ipAddress, userAgent string) error {
	if m.LogoutFn != nil {
		return m.LogoutFn(ctx, userID, ipAddress, userAgent)
	}
	return nil
}

func (m *MockAuthService) GetLinkedProviders(ctx context.Context, userID uuid.UUID) ([]string, error) {
	if m.GetLinkedProvidersFn != nil {
		return m.GetLinkedProvidersFn(ctx, userID)
	}
	return []string{"google"}, nil
}

func (m *MockAuthService) GetLinkedAccounts(ctx context.Context, userID uuid.UUID) ([]models.OAuthAccount, error) {
	if m.GetLinkedAccountsFn != nil {
		return m.GetLinkedAccountsFn(ctx, userID)
	}
	return []models.OAuthAccount{
		{
			BaseModel: models.BaseModel{
				ID:        uuid.New(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			UserID:   userID,
			Provider: models.ProviderGoogle,
			Email:    "test@example.com",
		},
	}, nil
}

func (m *MockAuthService) UnlinkOAuthAccount(ctx context.Context, userID uuid.UUID, provider models.OAuthProvider, ipAddress, userAgent string) error {
	if m.UnlinkOAuthAccountFn != nil {
		return m.UnlinkOAuthAccountFn(ctx, userID, provider, ipAddress, userAgent)
	}
	return nil
}

func (m *MockAuthService) DeleteAccount(ctx context.Context, userID uuid.UUID, ipAddress, userAgent string) error {
	if m.DeleteAccountFn != nil {
		return m.DeleteAccountFn(ctx, userID, ipAddress, userAgent)
	}
	return nil
}

// MockPackageService mocks the package service for testing
type MockPackageService struct {
	CreateFn func(ctx context.Context, userID uuid.UUID, req *MockCreatePackageRequest) (*models.ApplicationPackage, error)
	GetFn    func(ctx context.Context, packageID uuid.UUID) (*models.ApplicationPackage, error)
	ListFn   func(ctx context.Context, userID uuid.UUID) ([]models.ApplicationPackage, error)
	DeleteFn func(ctx context.Context, userID uuid.UUID, packageID uuid.UUID) error
}

type MockCreatePackageRequest struct {
	Title       string
	Resume      *MockDocumentRequest
	CoverLetter *MockDocumentRequest
	Portfolio   *MockDocumentRequest
}

type MockDocumentRequest struct {
	Content string
}

func (m *MockPackageService) Create(ctx context.Context, userID uuid.UUID, req *MockCreatePackageRequest) (*models.ApplicationPackage, error) {
	if m.CreateFn != nil {
		return m.CreateFn(ctx, userID, req)
	}
	return &models.ApplicationPackage{
		BaseModel: models.BaseModel{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		UserID:    userID,
		Title:     req.Title,
		Status:    models.PackageStatusActive,
		ExpiresAt: time.Now().AddDate(0, 0, 30),
	}, nil
}

func (m *MockPackageService) Get(ctx context.Context, packageID uuid.UUID) (*models.ApplicationPackage, error) {
	if m.GetFn != nil {
		return m.GetFn(ctx, packageID)
	}
	return &models.ApplicationPackage{
		BaseModel: models.BaseModel{
			ID:        packageID,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		UserID:    TestUserID(),
		Title:     "Test Package",
		Status:    models.PackageStatusActive,
		ExpiresAt: time.Now().AddDate(0, 0, 30),
	}, nil
}

func (m *MockPackageService) List(ctx context.Context, userID uuid.UUID) ([]models.ApplicationPackage, error) {
	if m.ListFn != nil {
		return m.ListFn(ctx, userID)
	}
	return []models.ApplicationPackage{
		{
			BaseModel: models.BaseModel{
				ID:        uuid.New(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			UserID:    userID,
			Title:     "Test Package",
			Status:    models.PackageStatusActive,
			ExpiresAt: time.Now().AddDate(0, 0, 30),
		},
	}, nil
}

func (m *MockPackageService) Delete(ctx context.Context, userID uuid.UUID, packageID uuid.UUID) error {
	if m.DeleteFn != nil {
		return m.DeleteFn(ctx, userID, packageID)
	}
	return nil
}

// MockFeedService mocks the feed service for testing
type MockFeedService struct {
	GetFeedFn func(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.ApplicationPackage, int64, error)
}

func (m *MockFeedService) GetFeed(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.ApplicationPackage, int64, error) {
	if m.GetFeedFn != nil {
		return m.GetFeedFn(ctx, userID, limit, offset)
	}
	return []models.ApplicationPackage{
		{
			BaseModel: models.BaseModel{
				ID:        uuid.New(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			UserID:    uuid.New(),
			Title:     "Feed Package",
			Status:    models.PackageStatusActive,
			ExpiresAt: time.Now().AddDate(0, 0, 30),
		},
	}, 1, nil
}

// MockCommentService mocks the comment service for testing
type MockCommentService struct {
	CreateFn func(ctx context.Context, authorID, paragraphID uuid.UUID, content, ipAddress, userAgent string) (*models.Comment, error)
	ListFn   func(ctx context.Context, paragraphID uuid.UUID) ([]models.Comment, error)
}

func (m *MockCommentService) Create(ctx context.Context, authorID, paragraphID uuid.UUID, content, ipAddress, userAgent string) (*models.Comment, error) {
	if m.CreateFn != nil {
		return m.CreateFn(ctx, authorID, paragraphID, content, ipAddress, userAgent)
	}
	return &models.Comment{
		BaseModel: models.BaseModel{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		AuthorID:    authorID,
		ParagraphID: paragraphID,
		Content:     content,
	}, nil
}

func (m *MockCommentService) List(ctx context.Context, paragraphID uuid.UUID) ([]models.Comment, error) {
	if m.ListFn != nil {
		return m.ListFn(ctx, paragraphID)
	}
	return []models.Comment{
		{
			BaseModel: models.BaseModel{
				ID:        uuid.New(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			AuthorID:    uuid.New(),
			ParagraphID: paragraphID,
			Content:     "Test comment content here",
		},
	}, nil
}

// MockFeedbackService mocks the feedback service for testing
type MockFeedbackService struct {
	CreateFn func(ctx context.Context, authorID, packageID uuid.UUID, targetType models.FeedbackTargetType, targetID *uuid.UUID, content string, ipAddress, userAgent string) (*models.OverallFeedback, error)
	ListFn   func(ctx context.Context, packageID uuid.UUID) ([]models.OverallFeedback, error)
}

func (m *MockFeedbackService) Create(ctx context.Context, authorID, packageID uuid.UUID, targetType models.FeedbackTargetType, targetID *uuid.UUID, content string, ipAddress, userAgent string) (*models.OverallFeedback, error) {
	if m.CreateFn != nil {
		return m.CreateFn(ctx, authorID, packageID, targetType, targetID, content, ipAddress, userAgent)
	}
	return &models.OverallFeedback{
		BaseModel: models.BaseModel{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		AuthorID:   authorID,
		PackageID:  packageID,
		TargetType: targetType,
		Content:    content,
	}, nil
}

func (m *MockFeedbackService) List(ctx context.Context, packageID uuid.UUID) ([]models.OverallFeedback, error) {
	if m.ListFn != nil {
		return m.ListFn(ctx, packageID)
	}
	return []models.OverallFeedback{
		{
			BaseModel: models.BaseModel{
				ID:        uuid.New(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			AuthorID:   uuid.New(),
			PackageID:  packageID,
			TargetType: models.FeedbackTargetPackage,
			Content:    "Great package overall!",
		},
	}, nil
}

// MockReportService mocks the report service for testing
type MockReportService struct {
	CreateFn func(ctx context.Context, reporterID uuid.UUID, targetType models.ReportTargetType, targetID uuid.UUID, reason models.ReportReason, description, ipAddress, userAgent string) (*models.Report, error)
}

func (m *MockReportService) Create(ctx context.Context, reporterID uuid.UUID, targetType models.ReportTargetType, targetID uuid.UUID, reason models.ReportReason, description, ipAddress, userAgent string) (*models.Report, error) {
	if m.CreateFn != nil {
		return m.CreateFn(ctx, reporterID, targetType, targetID, reason, description, ipAddress, userAgent)
	}
	return &models.Report{
		BaseModel: models.NewBaseModel(),
		ReporterID:  reporterID,
		TargetType:  targetType,
		TargetID:    targetID,
		Reason:      reason,
		Description: description,
		Status:      models.ReportStatusPending,
	}, nil
}

// MockProfileService mocks the profile service for testing
type MockProfileService struct {
	GetReceivedFeedbackFn func(ctx context.Context, userID uuid.UUID) ([]models.OverallFeedback, []models.Comment, error)
	GetGivenFeedbackFn    func(ctx context.Context, userID uuid.UUID) ([]models.OverallFeedback, []models.Comment, error)
}

func (m *MockProfileService) GetReceivedFeedback(ctx context.Context, userID uuid.UUID) ([]models.OverallFeedback, []models.Comment, error) {
	if m.GetReceivedFeedbackFn != nil {
		return m.GetReceivedFeedbackFn(ctx, userID)
	}
	return []models.OverallFeedback{}, []models.Comment{}, nil
}

func (m *MockProfileService) GetGivenFeedback(ctx context.Context, userID uuid.UUID) ([]models.OverallFeedback, []models.Comment, error) {
	if m.GetGivenFeedbackFn != nil {
		return m.GetGivenFeedbackFn(ctx, userID)
	}
	return []models.OverallFeedback{}, []models.Comment{}, nil
}
