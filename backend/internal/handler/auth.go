package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/resume-feedback-platform/backend/internal/config"
	"github.com/resume-feedback-platform/backend/internal/middleware"
	"github.com/resume-feedback-platform/backend/internal/models"
	"github.com/resume-feedback-platform/backend/internal/oauth"
	"github.com/resume-feedback-platform/backend/internal/service"
)

type AuthHandler struct {
	authService  *service.AuthService
	oauthManager *oauth.Manager
	config       *config.Config
}

func NewAuthHandler(authService *service.AuthService, oauthManager *oauth.Manager, cfg *config.Config) *AuthHandler {
	return &AuthHandler{
		authService:  authService,
		oauthManager: oauthManager,
		config:       cfg,
	}
}

type AuthResponse struct {
	AccessToken string       `json:"accessToken"`
	ExpiresIn   int          `json:"expiresIn"`
	User        UserResponse `json:"user"`
}

type UserResponse struct {
	ID              string   `json:"id"`
	Email           string   `json:"email"`
	CreatedAt       string   `json:"createdAt"`
	LinkedProviders []string `json:"linkedProviders"`
}

func (h *AuthHandler) InitiateOAuth(c echo.Context) error {
	providerName := c.Param("provider")

	if !h.oauthManager.HasProvider(providerName) {
		return BadRequest(c, "Unsupported OAuth provider")
	}

	provider, err := h.oauthManager.GetProvider(providerName)
	if err != nil {
		return BadRequest(c, "OAuth provider not configured")
	}

	state, err := h.oauthManager.GenerateState()
	if err != nil {
		return InternalError(c)
	}

	authURL := provider.GetAuthURL(state)
	return c.Redirect(http.StatusFound, authURL)
}

func (h *AuthHandler) HandleCallback(c echo.Context) error {
	providerName := c.Param("provider")
	code := c.QueryParam("code")
	state := c.QueryParam("state")

	if code == "" {
		return BadRequest(c, "Missing authorization code")
	}

	if !h.oauthManager.ValidateState(state) {
		return BadRequest(c, "Invalid state parameter")
	}

	provider, err := h.oauthManager.GetProvider(providerName)
	if err != nil {
		return BadRequest(c, "Unsupported OAuth provider")
	}

	token, err := provider.Exchange(c.Request().Context(), code)
	if err != nil {
		return Unauthorized(c, "Failed to exchange authorization code")
	}

	userInfo, err := provider.GetUserInfo(c.Request().Context(), token)
	if err != nil {
		return Unauthorized(c, "Failed to get user information")
	}

	if userInfo.Email == "" {
		return BadRequest(c, "Email permission is required")
	}

	oauthProvider := models.OAuthProvider(providerName)
	result, err := h.authService.HandleOAuthLogin(
		c.Request().Context(),
		oauthProvider,
		userInfo,
		c.RealIP(),
		c.Request().UserAgent(),
	)
	if err != nil {
		return InternalError(c)
	}

	redirectURL := h.config.Server.FrontendURL + "/auth/callback?token=" + result.AccessToken
	return c.Redirect(http.StatusFound, redirectURL)
}

func (h *AuthHandler) HandleCallbackJSON(c echo.Context) error {
	providerName := c.Param("provider")
	code := c.QueryParam("code")
	state := c.QueryParam("state")

	if code == "" {
		return BadRequest(c, "Missing authorization code")
	}

	if !h.oauthManager.ValidateState(state) {
		return BadRequest(c, "Invalid state parameter")
	}

	provider, err := h.oauthManager.GetProvider(providerName)
	if err != nil {
		return BadRequest(c, "Unsupported OAuth provider")
	}

	token, err := provider.Exchange(c.Request().Context(), code)
	if err != nil {
		return Unauthorized(c, "Failed to exchange authorization code")
	}

	userInfo, err := provider.GetUserInfo(c.Request().Context(), token)
	if err != nil {
		return Unauthorized(c, "Failed to get user information")
	}

	if userInfo.Email == "" {
		return BadRequest(c, "Email permission is required")
	}

	oauthProvider := models.OAuthProvider(providerName)
	result, err := h.authService.HandleOAuthLogin(
		c.Request().Context(),
		oauthProvider,
		userInfo,
		c.RealIP(),
		c.Request().UserAgent(),
	)
	if err != nil {
		return InternalError(c)
	}

	providers, _ := h.authService.GetLinkedProviders(c.Request().Context(), result.User.ID)

	response := AuthResponse{
		AccessToken: result.AccessToken,
		ExpiresIn:   int(result.ExpiresAt.Sub(result.User.CreatedAt).Seconds()),
		User: UserResponse{
			ID:              result.User.ID.String(),
			Email:           result.User.Email,
			CreatedAt:       result.User.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			LinkedProviders: providers,
		},
	}

	return Success(c, response)
}

func (h *AuthHandler) Logout(c echo.Context) error {
	userID := middleware.MustGetUserID(c)

	if err := h.authService.Logout(
		c.Request().Context(),
		userID,
		c.RealIP(),
		c.Request().UserAgent(),
	); err != nil {
		return InternalError(c)
	}

	return Success(c, map[string]string{"message": "Logged out successfully"})
}

func (h *AuthHandler) GetCurrentUser(c echo.Context) error {
	userID := middleware.MustGetUserID(c)

	user, err := h.authService.GetCurrentUser(c.Request().Context(), userID)
	if err != nil {
		return InternalError(c)
	}

	providers, _ := h.authService.GetLinkedProviders(c.Request().Context(), userID)

	response := UserResponse{
		ID:              user.ID.String(),
		Email:           user.Email,
		CreatedAt:       user.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		LinkedProviders: providers,
	}

	return Success(c, response)
}

type OAuthAccountResponse struct {
	Provider  string `json:"provider"`
	Email     string `json:"email"`
	LinkedAt  string `json:"linkedAt"`
}

func (h *AuthHandler) GetLinkedAccounts(c echo.Context) error {
	userID := middleware.MustGetUserID(c)

	accounts, err := h.authService.GetLinkedAccounts(c.Request().Context(), userID)
	if err != nil {
		return InternalError(c)
	}

	responses := make([]OAuthAccountResponse, len(accounts))
	for i, account := range accounts {
		responses[i] = OAuthAccountResponse{
			Provider: string(account.Provider),
			Email:    account.Email,
			LinkedAt: account.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		}
	}

	return Success(c, map[string]interface{}{
		"accounts": responses,
	})
}

func (h *AuthHandler) UnlinkAccount(c echo.Context) error {
	userID := middleware.MustGetUserID(c)
	providerName := c.Param("provider")

	provider := models.OAuthProvider(providerName)
	if !provider.IsValid() {
		return BadRequest(c, "Invalid OAuth provider")
	}

	if err := h.authService.UnlinkOAuthAccount(
		c.Request().Context(),
		userID,
		provider,
		c.RealIP(),
		c.Request().UserAgent(),
	); err != nil {
		if err == service.ErrCannotUnlinkLastAccount {
			return BadRequest(c, "Cannot unlink your only login method")
		}
		if err == service.ErrAccountNotLinked {
			return NotFound(c, "Account not linked")
		}
		return InternalError(c)
	}

	return Success(c, map[string]string{"message": "Account unlinked successfully"})
}

func (h *AuthHandler) DeleteAccount(c echo.Context) error {
	userID := middleware.MustGetUserID(c)

	if err := h.authService.DeleteAccount(
		c.Request().Context(),
		userID,
		c.RealIP(),
		c.Request().UserAgent(),
	); err != nil {
		return InternalError(c)
	}

	return Success(c, map[string]string{"message": "Account deleted successfully"})
}

func (h *AuthHandler) AnonymousLogin(c echo.Context) error {
	result, err := h.authService.CreateAnonymousUser(
		c.Request().Context(),
		c.RealIP(),
		c.Request().UserAgent(),
	)
	if err != nil {
		return InternalError(c)
	}

	response := AuthResponse{
		AccessToken: result.AccessToken,
		ExpiresIn:   int(result.ExpiresAt.Sub(result.User.CreatedAt).Seconds()),
		User: UserResponse{
			ID:              result.User.ID.String(),
			Email:           result.User.Email,
			CreatedAt:       result.User.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			LinkedProviders: []string{},
		},
	}

	return Success(c, response)
}
