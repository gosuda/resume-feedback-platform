package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/resume-feedback-platform/backend/internal/config"
	"github.com/resume-feedback-platform/backend/internal/models"
	"gorm.io/gorm"
)

func main() {
	_ = godotenv.Load()

	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]
	flag.CommandLine.Parse(os.Args[2:])

	cfg := config.NewDatabaseConfig()
	db, err := config.ConnectDatabase(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	switch command {
	case "up":
		if err := migrateUp(db); err != nil {
			log.Fatalf("Migration up failed: %v", err)
		}
		log.Println("Migration up completed successfully")
	case "down":
		if err := migrateDown(db); err != nil {
			log.Fatalf("Migration down failed: %v", err)
		}
		log.Println("Migration down completed successfully")
	case "status":
		if err := migrateStatus(db); err != nil {
			log.Fatalf("Migration status failed: %v", err)
		}
	default:
		fmt.Printf("Unknown command: %s\n", command)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("Usage: migrate <command>")
	fmt.Println("")
	fmt.Println("Commands:")
	fmt.Println("  up      Run all pending migrations")
	fmt.Println("  down    Rollback all migrations (WARNING: destructive)")
	fmt.Println("  status  Show migration status")
}

func migrateUp(db *gorm.DB) error {
	allModels := []interface{}{
		// Phase 2: Foundational
		&models.User{},
		&models.OAuthAccount{},
		&models.AuditLog{},
		// Phase 4: US1 - Application Packages
		&models.ApplicationPackage{},
		&models.Resume{},
		&models.CoverLetter{},
		&models.Portfolio{},
		&models.Paragraph{},
		&models.ConsentRecord{},
		// Phase 5: US2 - Comments and Feedback
		&models.Comment{},
		&models.OverallFeedback{},
		// Phase 6: US3 - Reports
		&models.Report{},
	}

	for _, model := range allModels {
		if err := db.AutoMigrate(model); err != nil {
			return fmt.Errorf("failed to migrate %T: %w", model, err)
		}
		log.Printf("Migrated: %T", model)
	}

	if err := createIndexes(db); err != nil {
		return fmt.Errorf("failed to create indexes: %w", err)
	}

	return nil
}

func migrateDown(db *gorm.DB) error {
	tables := []string{
		// Reverse order of dependencies
		"reports",
		"overall_feedbacks",
		"comments",
		"consent_records",
		"paragraphs",
		"portfolios",
		"cover_letters",
		"resumes",
		"application_packages",
		"audit_logs",
		"oauth_accounts",
		"users",
	}

	for _, table := range tables {
		if err := db.Migrator().DropTable(table); err != nil {
			log.Printf("Warning: failed to drop table %s: %v", table, err)
		} else {
			log.Printf("Dropped table: %s", table)
		}
	}

	return nil
}

func migrateStatus(db *gorm.DB) error {
	tables := []string{
		"users",
		"oauth_accounts",
		"audit_logs",
		"application_packages",
		"resumes",
		"cover_letters",
		"portfolios",
		"paragraphs",
		"consent_records",
		"comments",
		"overall_feedbacks",
		"reports",
	}

	fmt.Println("\nMigration Status:")
	fmt.Println("=================")

	for _, table := range tables {
		exists := db.Migrator().HasTable(table)
		status := "NOT EXISTS"
		if exists {
			status = "EXISTS"
		}
		fmt.Printf("  %-20s %s\n", table, status)
	}

	return nil
}

func createIndexes(db *gorm.DB) error {
	indexes := []struct {
		table   string
		name    string
		columns string
		unique  bool
	}{
		{"oauth_accounts", "idx_oauth_accounts_provider_user", "provider, provider_user_id", true},
		{"paragraphs", "idx_paragraphs_doc_order", "document_type, document_id, order_index", true},
		{"application_packages", "idx_packages_user_status", "user_id, status", false},
		{"application_packages", "idx_packages_expires", "expires_at", false},
		{"comments", "idx_comments_paragraph", "paragraph_id", false},
		{"comments", "idx_comments_author", "author_id", false},
		{"overall_feedbacks", "idx_feedbacks_package", "package_id", false},
		{"overall_feedbacks", "idx_feedbacks_author", "author_id", false},
		{"reports", "idx_reports_target", "target_type, target_id", false},
		{"reports", "idx_reports_reporter", "reporter_id", false},
	}

	for _, idx := range indexes {
		var sql string
		if idx.unique {
			sql = fmt.Sprintf("CREATE UNIQUE INDEX IF NOT EXISTS %s ON %s (%s)", idx.name, idx.table, idx.columns)
		} else {
			sql = fmt.Sprintf("CREATE INDEX IF NOT EXISTS %s ON %s (%s)", idx.name, idx.table, idx.columns)
		}

		if err := db.Exec(sql).Error; err != nil {
			return fmt.Errorf("failed to create index %s: %w", idx.name, err)
		}
		log.Printf("Created index: %s", idx.name)
	}

	return nil
}
