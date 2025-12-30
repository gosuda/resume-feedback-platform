package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/resume-feedback-platform/backend/internal/models"
	"github.com/resume-feedback-platform/backend/internal/oauth"
	"github.com/resume-feedback-platform/backend/internal/repository"
)

var (
	ErrUserNotFound           = errors.New("user not found")
	ErrInvalidCredentials     = errors.New("invalid credentials")
	ErrAccountAlreadyLinked   = errors.New("account already linked")
	ErrCannotUnlinkLastAccount = errors.New("cannot unlink last OAuth account")
	ErrAccountNotLinked       = errors.New("account not linked")
)

type AuthResult struct {
	User        *models.User
	AccessToken string
	ExpiresAt   time.Time
	IsNewUser   bool
}

type AuthService struct {
	userRepo         *repository.UserRepository
	oauthAccountRepo *repository.OAuthAccountRepository
	tokenService     *TokenService
	auditService     *AuditService
}

func NewAuthService(
	userRepo *repository.UserRepository,
	oauthAccountRepo *repository.OAuthAccountRepository,
	tokenService *TokenService,
	auditService *AuditService,
) *AuthService {
	return &AuthService{
		userRepo:         userRepo,
		oauthAccountRepo: oauthAccountRepo,
		tokenService:     tokenService,
		auditService:     auditService,
	}
}

func (s *AuthService) HandleOAuthLogin(ctx context.Context, provider models.OAuthProvider, userInfo *oauth.UserInfo, ipAddress, userAgent string) (*AuthResult, error) {
	existingAccount, err := s.oauthAccountRepo.FindByProviderAndProviderUserID(ctx, provider, userInfo.ID)
	if err != nil && !errors.Is(err, repository.ErrOAuthAccountNotFound) {
		return nil, err
	}

	var user *models.User
	isNewUser := false

	if existingAccount != nil {
		user, err = s.userRepo.FindByID(ctx, existingAccount.UserID)
		if err != nil {
			return nil, err
		}

		existingAccount.Email = userInfo.Email
		existingAccount.Name = userInfo.Name
		existingAccount.ProfilePictureURL = userInfo.PictureURL
		if err := s.oauthAccountRepo.Update(ctx, existingAccount); err != nil {
			return nil, err
		}
	} else {
		user, err = s.userRepo.FindByEmail(ctx, userInfo.Email)
		if errors.Is(err, repository.ErrUserNotFound) {
			user = models.NewUser(userInfo.Email)
			if err := s.userRepo.Create(ctx, user); err != nil {
				return nil, err
			}
			isNewUser = true
			_ = s.auditService.LogAccountCreated(ctx, user.ID, string(provider), ipAddress, userAgent)
		} else if err != nil {
			return nil, err
		}

		oauthAccount := models.NewOAuthAccount(user.ID, provider, userInfo.ID, userInfo.Email, userInfo.Name)
		oauthAccount.ProfilePictureURL = userInfo.PictureURL
		if err := s.oauthAccountRepo.Create(ctx, oauthAccount); err != nil {
			return nil, err
		}

		if !isNewUser {
			_ = s.auditService.LogAccountLinked(ctx, user.ID, string(provider), ipAddress, userAgent)
		}
	}

	if err := s.userRepo.UpdateLastLogin(ctx, user.ID); err != nil {
		return nil, err
	}

	accessToken, expiresAt, err := s.tokenService.GenerateToken(user.ID)
	if err != nil {
		return nil, err
	}

	_ = s.auditService.LogLogin(ctx, user.ID, string(provider), ipAddress, userAgent)

	return &AuthResult{
		User:        user,
		AccessToken: accessToken,
		ExpiresAt:   expiresAt,
		IsNewUser:   isNewUser,
	}, nil
}

func (s *AuthService) Logout(ctx context.Context, userID uuid.UUID, ipAddress, userAgent string) error {
	_ = s.auditService.LogLogout(ctx, userID, ipAddress, userAgent)
	return nil
}

func (s *AuthService) GetCurrentUser(ctx context.Context, userID uuid.UUID) (*models.User, error) {
	return s.userRepo.FindByIDWithOAuthAccounts(ctx, userID)
}

func (s *AuthService) GetLinkedProviders(ctx context.Context, userID uuid.UUID) ([]string, error) {
	accounts, err := s.oauthAccountRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	providers := make([]string, len(accounts))
	for i, account := range accounts {
		providers[i] = string(account.Provider)
	}
	return providers, nil
}

func (s *AuthService) LinkOAuthAccount(ctx context.Context, userID uuid.UUID, provider models.OAuthProvider, userInfo *oauth.UserInfo, ipAddress, userAgent string) error {
	// Check if this OAuth account is already linked to another user
	existingAccount, err := s.oauthAccountRepo.FindByProviderAndProviderUserID(ctx, provider, userInfo.ID)
	if err != nil && !errors.Is(err, repository.ErrOAuthAccountNotFound) {
		return err
	}
	if existingAccount != nil {
		if existingAccount.UserID == userID {
			return ErrAccountAlreadyLinked
		}
		return errors.New("this account is already linked to another user")
	}

	// Check if user already has this provider linked
	accounts, err := s.oauthAccountRepo.FindByUserID(ctx, userID)
	if err != nil {
		return err
	}
	for _, account := range accounts {
		if account.Provider == provider {
			return ErrAccountAlreadyLinked
		}
	}

	oauthAccount := models.NewOAuthAccount(userID, provider, userInfo.ID, userInfo.Email, userInfo.Name)
	oauthAccount.ProfilePictureURL = userInfo.PictureURL
	if err := s.oauthAccountRepo.Create(ctx, oauthAccount); err != nil {
		return err
	}

	_ = s.auditService.LogAccountLinked(ctx, userID, string(provider), ipAddress, userAgent)
	return nil
}

func (s *AuthService) UnlinkOAuthAccount(ctx context.Context, userID uuid.UUID, provider models.OAuthProvider, ipAddress, userAgent string) error {
	accounts, err := s.oauthAccountRepo.FindByUserID(ctx, userID)
	if err != nil {
		return err
	}

	if len(accounts) <= 1 {
		return ErrCannotUnlinkLastAccount
	}

	var accountToDelete *models.OAuthAccount
	for _, account := range accounts {
		if account.Provider == provider {
			accountToDelete = &account
			break
		}
	}

	if accountToDelete == nil {
		return ErrAccountNotLinked
	}

	if err := s.oauthAccountRepo.Delete(ctx, accountToDelete.ID); err != nil {
		return err
	}

	_ = s.auditService.LogAccountUnlinked(ctx, userID, string(provider), ipAddress, userAgent)
	return nil
}

func (s *AuthService) GetLinkedAccounts(ctx context.Context, userID uuid.UUID) ([]models.OAuthAccount, error) {
	return s.oauthAccountRepo.FindByUserID(ctx, userID)
}

func (s *AuthService) DeleteAccount(ctx context.Context, userID uuid.UUID, ipAddress, userAgent string) error {
	// Delete OAuth accounts first
	if err := s.oauthAccountRepo.DeleteByUserID(ctx, userID); err != nil {
		return err
	}

	// Delete user
	if err := s.userRepo.Delete(ctx, userID); err != nil {
		return err
	}

	_ = s.auditService.LogAccountDeleted(ctx, userID, ipAddress, userAgent)
	return nil
}

func (s *AuthService) CreateAnonymousUser(ctx context.Context, ipAddress, userAgent string) (*AuthResult, error) {
	user := models.NewAnonymousUser()
	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	if err := s.userRepo.UpdateLastLogin(ctx, user.ID); err != nil {
		return nil, err
	}

	accessToken, expiresAt, err := s.tokenService.GenerateToken(user.ID)
	if err != nil {
		return nil, err
	}

	_ = s.auditService.LogAccountCreated(ctx, user.ID, "anonymous", ipAddress, userAgent)
	_ = s.auditService.LogLogin(ctx, user.ID, "anonymous", ipAddress, userAgent)

	return &AuthResult{
		User:        user,
		AccessToken: accessToken,
		ExpiresAt:   expiresAt,
		IsNewUser:   true,
	}, nil
}
