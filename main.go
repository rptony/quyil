package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rptony/quyil/internal/auth"
	"github.com/rptony/quyil/internal/config"
	"github.com/rptony/quyil/internal/content"
	"github.com/rptony/quyil/internal/database"
	"github.com/rptony/quyil/internal/embedding"
	"github.com/rptony/quyil/internal/server"
	"github.com/rptony/quyil/internal/settings"
)

var (
	configFile       = flag.String("config", "config.yaml", "Path to configuration file")
	templateDir      = flag.String("template", "", "Path to external template directory (deprecated - use --set-template)")
	setTemplate      = flag.String("set-template", "", "Set active template permanently in database")
	getTemplate      = flag.Bool("get-template", false, "Get current active template")
	runMigration     = flag.Bool("migrate", false, "Run database migrations")
	createUser       = flag.String("create-user", "", "Create user (email)")
	userPassword     = flag.String("user-password", "", "Password for new user")
	userRole         = flag.String("user-role", "subscriber", "Role for new user (administrator, editor, subscriber)")
	createToken      = flag.String("create-token", "", "Create API token for user (email)")
	tokenName        = flag.String("token-name", "CLI Token", "Name for the API token")
	listTokens       = flag.String("list-tokens", "", "List API tokens for user (email)")
	revokeToken      = flag.String("revoke-token", "", "Revoke API token by ID")
	reprocessHTML    = flag.Bool("reprocess-html", false, "Regenerate HTML for all content from markdown")
	regenerateEmbeds = flag.Bool("regenerate-embeddings", false, "Regenerate embeddings for all published content")
	showHelp         = flag.Bool("help", false, "Show help message")
	showVersion      = flag.Bool("version", false, "Show version information")
)

const version = "0.1.0"

func main() {
	flag.Parse()

	if *showHelp {
		showUsage()
		os.Exit(0)
	}

	if *showVersion {
		fmt.Printf("Quyil CMS v%s\n", version)
		os.Exit(0)
	}

	cfg, err := config.Load(*configFile)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	if *templateDir != "" {
		cfg.TemplateDir = *templateDir
	}

	db, err := database.Connect(cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	if *runMigration {
		if err := database.Migrate(db, cfg.Database); err != nil {
			log.Fatalf("Failed to run migrations: %v", err)
		}
		fmt.Println("Migrations completed successfully")
		os.Exit(0)
	}

	// Handle user and token management commands
	authService, err := auth.NewService(db, cfg.Auth)
	if err != nil {
		log.Fatalf("Failed to create auth service: %v", err)
	}
	settingsService := settings.NewService(db)

	if *setTemplate != "" {
		handleSetTemplate(settingsService, *setTemplate)
		os.Exit(0)
	}

	if *getTemplate {
		handleGetTemplate(settingsService)
		os.Exit(0)
	}

	if *createUser != "" {
		handleCreateUser(authService, *createUser, *userPassword, *userRole)
		os.Exit(0)
	}

	if *createToken != "" {
		handleCreateToken(authService, *createToken, *tokenName)
		os.Exit(0)
	}

	if *listTokens != "" {
		handleListTokens(authService, *listTokens)
		os.Exit(0)
	}

	if *revokeToken != "" {
		handleRevokeToken(authService, *revokeToken)
		os.Exit(0)
	}

	if *reprocessHTML {
		embeddingService, err := embedding.NewService(db, cfg.Embedding)
		if err != nil {
			log.Fatalf("Failed to create embedding service: %v", err)
		}
		contentService, err := content.NewService(db, embeddingService)
		if err != nil {
			log.Fatalf("Failed to create content service: %v", err)
		}
		handleReprocessHTML(contentService)
		os.Exit(0)
	}

	if *regenerateEmbeds {
		embeddingService, err := embedding.NewService(db, cfg.Embedding)
		if err != nil {
			log.Fatalf("Failed to create embedding service: %v", err)
		}
		handleRegenerateEmbeddings(embeddingService)
		os.Exit(0)
	}

	srv, err := server.New(cfg, db)
	if err != nil {
		log.Fatalf("Failed to create server: %v", err)
	}

	// Set up signal handling for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// Start server in a goroutine
	serverErrors := make(chan error, 1)
	go func() {
		log.Printf("Starting Quyil CMS on %s", cfg.Server.Address)
		if cfg.Server.TLS.Enabled {
			log.Printf("TLS enabled, HTTPS on %s", cfg.Server.TLSAddress)
		}
		serverErrors <- srv.Start()
	}()

	// Wait for interrupt signal or server error
	select {
	case err := <-serverErrors:
		log.Fatalf("Server failed: %v", err)
	case sig := <-sigChan:
		log.Printf("Received signal: %v", sig)

		// Create shutdown context with timeout
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		// Gracefully shutdown the server
		if err := srv.Shutdown(ctx); err != nil {
			log.Printf("Server shutdown error: %v", err)
		} else {
			log.Println("Server shutdown complete")
		}
	}
}

func handleCreateUser(authService *auth.Service, email, password, role string) {
	// Validate password
	if password == "" {
		log.Fatalf("Password is required for user creation")
	}

	// Validate role
	validRoles := []string{"administrator", "editor", "subscriber"}
	roleValid := false
	for _, validRole := range validRoles {
		if role == validRole {
			roleValid = true
			break
		}
	}
	if !roleValid {
		log.Fatalf("Invalid role. Must be one of: %v", validRoles)
	}

	// Create the user
	userID, err := authService.CreateUser(email, password, role)
	if err != nil {
		log.Fatalf("Failed to create user: %v", err)
	}

	fmt.Printf("✅ User created successfully!\n\n")
	fmt.Printf("User ID: %s\n", userID)
	fmt.Printf("Email: %s\n", email)
	fmt.Printf("Role: %s\n", role)
	fmt.Printf("\n💡 Next step: Create an API token for this user:\n")
	fmt.Printf("   quyil --create-token %s --token-name \"MCP Token\"\n", email)
}

func handleCreateToken(authService *auth.Service, email, name string) {
	// First, find the user by email
	userID, err := authService.GetUserIDByEmail(email)
	if err != nil {
		log.Fatalf("Failed to find user: %v", err)
	}

	// Generate the token
	token, tokenData, err := authService.GenerateAPIToken(userID, name)
	if err != nil {
		log.Fatalf("Failed to create API token: %v", err)
	}

	fmt.Printf("✅ API Token created successfully!\n\n")
	fmt.Printf("Token ID: %s\n", tokenData.ID)
	fmt.Printf("Name: %s\n", tokenData.Name)
	fmt.Printf("Created: %s\n", tokenData.CreatedAt.Format("2006-01-02 15:04:05"))
	if tokenData.ExpiresAt != nil {
		fmt.Printf("Expires: %s\n", tokenData.ExpiresAt.Format("2006-01-02 15:04:05"))
	} else {
		fmt.Printf("Expires: Never\n")
	}
	fmt.Printf("\n🔑 Token: %s\n\n", token)
	fmt.Printf("⚠️  IMPORTANT: Store this token securely. It cannot be retrieved again!\n")
	fmt.Printf("   Use this token in your MCP configuration or API requests.\n")
}

func handleListTokens(authService *auth.Service, email string) {
	userID, err := authService.GetUserIDByEmail(email)
	if err != nil {
		log.Fatalf("Failed to find user: %v", err)
	}

	tokens, err := authService.ListAPITokens(userID)
	if err != nil {
		log.Fatalf("Failed to list tokens: %v", err)
	}

	if len(tokens) == 0 {
		fmt.Printf("No API tokens found for user: %s\n", email)
		return
	}

	fmt.Printf("API Tokens for %s:\n\n", email)
	for _, token := range tokens {
		fmt.Printf("ID: %s\n", token.ID)
		fmt.Printf("Name: %s\n", token.Name)
		fmt.Printf("Created: %s\n", token.CreatedAt.Format("2006-01-02 15:04:05"))
		if token.LastUsedAt != nil {
			fmt.Printf("Last Used: %s\n", token.LastUsedAt.Format("2006-01-02 15:04:05"))
		} else {
			fmt.Printf("Last Used: Never\n")
		}
		if token.ExpiresAt != nil {
			fmt.Printf("Expires: %s\n", token.ExpiresAt.Format("2006-01-02 15:04:05"))
		} else {
			fmt.Printf("Expires: Never\n")
		}
		fmt.Println("---")
	}
}

func handleRevokeToken(authService *auth.Service, tokenID string) {
	// Since we don't have user context in CLI, we'll need to look up the token
	err := authService.RevokeAPITokenByID(tokenID)
	if err != nil {
		log.Fatalf("Failed to revoke token: %v", err)
	}

	fmt.Printf("✅ API Token %s revoked successfully!\n", tokenID)
}

func handleSetTemplate(settingsService *settings.Service, templateName string) {
	err := settingsService.SetActiveTemplate(templateName)
	if err != nil {
		log.Fatalf("Failed to set active template: %v", err)
	}
	
	fmt.Printf("✅ Active template set to '%s' successfully!\n", templateName)
	fmt.Printf("💡 Restart the server to load the new template.\n")
}

func handleGetTemplate(settingsService *settings.Service) {
	activeTemplate, err := settingsService.GetActiveTemplate()
	if err != nil {
		log.Fatalf("Failed to get active template: %v", err)
	}
	
	fmt.Printf("Current active template: %s\n", activeTemplate)
	
	// Also show template mappings
	mappings, err := settingsService.GetTemplateMappings()
	if err != nil {
		fmt.Printf("Warning: Failed to get template mappings: %v\n", err)
	} else {
		fmt.Printf("\nTemplate mappings:\n")
		for key, value := range mappings {
			fmt.Printf("  %s -> %s\n", key, value)
		}
	}
}

func handleReprocessHTML(contentService *content.Service) {
	fmt.Println("Starting HTML reprocessing...")

	processed, err := contentService.ReprocessAllHTML()
	if err != nil {
		log.Fatalf("Failed to reprocess HTML: %v", err)
	}

	fmt.Printf("✅ Successfully reprocessed HTML for %d content items!\n", processed)
}

func handleRegenerateEmbeddings(embeddingService *embedding.Service) {
	if !embeddingService.IsEnabled() {
		log.Fatalf("Embedding service is not enabled. Please configure EMBEDDING_ENABLED=true and EMBEDDING_API_KEY")
	}

	fmt.Println("Starting embedding regeneration...")
	fmt.Println("⚠️  This will use OpenAI API calls and may incur costs.")

	ctx := context.Background()
	processed, err := embeddingService.RegenerateAllEmbeddings(ctx)
	if err != nil {
		log.Fatalf("Failed to regenerate embeddings: %v", err)
	}

	fmt.Printf("✅ Successfully regenerated embeddings for %d content items!\n", processed)
}

func showUsage() {
	fmt.Println("Quyil - Headless CMS with AI Integration")
	fmt.Println("\nUsage:")
	fmt.Printf("  %s [options]\n", os.Args[0])
	fmt.Println("\nOptions:")
	flag.PrintDefaults()
	fmt.Println("\nExamples:")
	fmt.Println("  # Server operations")
	fmt.Println("  quyil                                        # Start server")
	fmt.Println("  quyil --migrate                              # Run database migrations")
	fmt.Println("  quyil --config custom.yaml                  # Use custom config")
	fmt.Println("  quyil --reprocess-html                       # Regenerate HTML for all content")
	fmt.Println("  quyil --regenerate-embeddings                # Regenerate vector embeddings (requires API key)")
	fmt.Println("")
	fmt.Println("  # Template management")
	fmt.Println("  quyil --set-template geeky-quyil-1.0.0      # Set active template permanently")
	fmt.Println("  quyil --get-template                         # Get current active template and mappings")
	fmt.Println("")
	fmt.Println("  # User management")
	fmt.Println("  quyil --create-user admin@example.com --user-password secret123 --user-role administrator")
	fmt.Println("  quyil --create-user editor@example.com --user-password pass456 --user-role editor")
	fmt.Println("")
	fmt.Println("  # API Token management")
	fmt.Println("  quyil --create-token admin@example.com --token-name \"MCP Token\"")
	fmt.Println("  quyil --list-tokens admin@example.com       # List user's tokens")
	fmt.Println("  quyil --revoke-token <token-id>             # Revoke a token")
}
