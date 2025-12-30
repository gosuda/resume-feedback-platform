package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/resume-feedback-platform/backend/internal/config"
	"github.com/resume-feedback-platform/backend/internal/handler"
	"github.com/resume-feedback-platform/backend/internal/oauth"
	intMiddleware "github.com/resume-feedback-platform/backend/internal/middleware"
	"github.com/resume-feedback-platform/backend/internal/repository"
	"github.com/resume-feedback-platform/backend/internal/router"
	"github.com/resume-feedback-platform/backend/internal/service"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	cfg := config.Load()

	db, err := config.ConnectDatabase(cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	e := echo.New()
	e.HideBanner = true

	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.RequestID())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins:     []string{cfg.Server.FrontendURL},
		AllowMethods:     []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions},
		AllowHeaders:     []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization},
		AllowCredentials: true,
	}))

	// Rate limiting
	rateLimiter := intMiddleware.NewStandardRateLimiter()
	e.Use(rateLimiter.Middleware())

	oauthManager := oauth.NewManager(cfg)

	// Repositories
	userRepo := repository.NewUserRepository(db)
	oauthAccountRepo := repository.NewOAuthAccountRepository(db)
	auditRepo := repository.NewAuditLogRepository(db)
	packageRepo := repository.NewPackageRepository(db)
	consentRepo := repository.NewConsentRepository(db)
	commentRepo := repository.NewCommentRepository(db)
	feedbackRepo := repository.NewFeedbackRepository(db)
	reportRepo := repository.NewReportRepository(db)

	// Services
	tokenService := service.NewTokenService(cfg.JWT.Secret, cfg.JWTExpiration())
	auditService := service.NewAuditService(auditRepo)
	authService := service.NewAuthService(userRepo, oauthAccountRepo, tokenService, auditService)
	packageService := service.NewPackageService(packageRepo, consentRepo, auditService)
	feedService := service.NewFeedService(packageRepo)
	commentService := service.NewCommentService(commentRepo, packageRepo, auditService)
	feedbackService := service.NewFeedbackService(feedbackRepo, packageRepo, auditService)
	reportService := service.NewReportService(reportRepo, commentRepo, feedbackRepo, auditService)

	// Handlers
	authHandler := handler.NewAuthHandler(authService, oauthManager, cfg)
	packageHandler := handler.NewPackageHandler(packageService, commentService)
	feedHandler := handler.NewFeedHandler(feedService)
	commentHandler := handler.NewCommentHandler(commentService)
	feedbackHandler := handler.NewFeedbackHandler(feedbackService)
	reportHandler := handler.NewReportHandler(reportService)
	profileHandler := handler.NewProfileHandler(packageService, commentService, feedbackService)

	handlers := &router.Handlers{
		Auth:     authHandler,
		Package:  packageHandler,
		Feed:     feedHandler,
		Comment:  commentHandler,
		Feedback: feedbackHandler,
		Report:   reportHandler,
		Profile:  profileHandler,
	}

	router.SetupRoutes(e, handlers, tokenService)

	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	go func() {
		addr := ":" + cfg.Server.Port
		log.Printf("Starting server on %s", addr)
		if err := e.Start(addr); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := e.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited properly")
}
