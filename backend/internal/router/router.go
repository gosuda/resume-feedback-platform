package router

import (
	"github.com/labstack/echo/v4"
	"github.com/resume-feedback-platform/backend/internal/handler"
	"github.com/resume-feedback-platform/backend/internal/middleware"
	"github.com/resume-feedback-platform/backend/internal/service"
)

type Handlers struct {
	Auth     *handler.AuthHandler
	Package  *handler.PackageHandler
	Feed     *handler.FeedHandler
	Comment  *handler.CommentHandler
	Feedback *handler.FeedbackHandler
	Report   *handler.ReportHandler
	Profile  *handler.ProfileHandler
}

func SetupRoutes(e *echo.Echo, handlers *Handlers, tokenService *service.TokenService) {
	authMiddleware := middleware.NewAuthMiddleware(tokenService)

	api := e.Group("/api/v1")

	SetupAuthRoutes(api, handlers.Auth, authMiddleware)
	SetupPackageRoutes(api, handlers.Package, authMiddleware)
	SetupFeedRoutes(api, handlers.Feed, authMiddleware)
	SetupCommentRoutes(api, handlers.Comment, authMiddleware)
	SetupFeedbackRoutes(api, handlers.Feedback, authMiddleware)
	SetupReportRoutes(api, handlers.Report, authMiddleware)
	SetupProfileRoutes(api, handlers.Profile, authMiddleware)
}

func SetupAuthRoutes(api *echo.Group, authHandler *handler.AuthHandler, authMiddleware *middleware.AuthMiddleware) {
	auth := api.Group("/auth")

	auth.GET("/:provider", authHandler.InitiateOAuth)
	auth.GET("/:provider/callback", authHandler.HandleCallback)
	auth.POST("/anonymous", authHandler.AnonymousLogin)

	auth.POST("/logout", authHandler.Logout, authMiddleware.Authenticate())
	auth.GET("/me", authHandler.GetCurrentUser, authMiddleware.Authenticate())

	// Account management
	auth.GET("/accounts", authHandler.GetLinkedAccounts, authMiddleware.Authenticate())
	auth.DELETE("/accounts/:provider", authHandler.UnlinkAccount, authMiddleware.Authenticate())
	auth.DELETE("/account", authHandler.DeleteAccount, authMiddleware.Authenticate())
}

func SetupPackageRoutes(api *echo.Group, packageHandler *handler.PackageHandler, authMiddleware *middleware.AuthMiddleware) {
	packages := api.Group("/packages", authMiddleware.Authenticate())

	packages.POST("", packageHandler.Create)
	packages.GET("", packageHandler.List)
	packages.GET("/:packageId", packageHandler.Get)
	packages.DELETE("/:packageId", packageHandler.Delete)
}

func SetupFeedRoutes(api *echo.Group, feedHandler *handler.FeedHandler, authMiddleware *middleware.AuthMiddleware) {
	api.GET("/feed", feedHandler.GetFeed, authMiddleware.Authenticate())
}

func SetupCommentRoutes(api *echo.Group, commentHandler *handler.CommentHandler, authMiddleware *middleware.AuthMiddleware) {
	comments := api.Group("/packages/:packageId/paragraphs/:paragraphId/comments", authMiddleware.Authenticate())

	comments.POST("", commentHandler.Create)
	comments.GET("", commentHandler.List)
}

func SetupFeedbackRoutes(api *echo.Group, feedbackHandler *handler.FeedbackHandler, authMiddleware *middleware.AuthMiddleware) {
	feedback := api.Group("/packages/:packageId/feedback", authMiddleware.Authenticate())

	feedback.POST("", feedbackHandler.Create)
	feedback.GET("", feedbackHandler.List)
}

func SetupReportRoutes(api *echo.Group, reportHandler *handler.ReportHandler, authMiddleware *middleware.AuthMiddleware) {
	reports := api.Group("/reports", authMiddleware.Authenticate())

	reports.POST("", reportHandler.Create)
}

func SetupProfileRoutes(api *echo.Group, profileHandler *handler.ProfileHandler, authMiddleware *middleware.AuthMiddleware) {
	profile := api.Group("/profile", authMiddleware.Authenticate())

	profile.GET("/feedback/received", profileHandler.GetReceivedFeedback)
	profile.GET("/feedback/given", profileHandler.GetGivenFeedback)
}
