package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	httphandlers "github.com/yourusername/todo-app/internal/adapters/http"
	"github.com/yourusername/todo-app/internal/adapters/http/middleware"
	"github.com/yourusername/todo-app/internal/adapters/repositories"
	"github.com/yourusername/todo-app/internal/adapters/services"
	"github.com/yourusername/todo-app/internal/ports"
	"github.com/yourusername/todo-app/internal/usecases"
	"golang.org/x/time/rate"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Initialize loggers (project root storage, not backend folder)
	logsDir := "../storage/api-logs"
	if err := middleware.InitLoggers(logsDir); err != nil {
		log.Fatal("Failed to initialize loggers:", err)
	}
	defer middleware.CloseLoggers()
	log.Println("Loggers initialized successfully")

	// Database connection
	dbURL := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")
	dbSSLMode := os.Getenv("DB_SSLMODE")

	connString := "postgres://" + dbUser + ":" + dbPassword + "@" + dbURL + ":" + dbPort + "/" + dbName + "?sslmode=" + dbSSLMode

	pool, err := pgxpool.New(context.Background(), connString)
	if err != nil {
		log.Fatal("Unable to connect to database:", err)
	}
	defer pool.Close()

	if err := pool.Ping(context.Background()); err != nil {
		log.Fatal("Unable to ping database:", err)
	}
	log.Println("Database connected successfully")

	// Initialize repositories
	userRepo := repositories.NewPostgresUserRepository(pool)
	refreshTokenRepo := repositories.NewPostgresRefreshTokenRepository(pool)
	todoRepo := repositories.NewPostgresTodoRepository(pool)
	categoryRepo := repositories.NewPostgresCategoryRepository(pool)
	attachmentRepo := repositories.NewPostgresAttachmentRepository(pool)

	// Initialize services
	passwordService := services.NewBcryptPasswordService()
	tokenService := services.NewJWTService()

	// Initialize storage service based on environment
	var storageService ports.StorageService
	storageType := os.Getenv("STORAGE_TYPE")
	if storageType == "s3" {
		region := os.Getenv("AWS_REGION")
		bucket := os.Getenv("AWS_BUCKET")
		s3Service, err := services.NewS3StorageService(region, bucket)
		if err != nil {
			log.Fatal("Failed to initialize S3 storage:", err)
		}
		storageService = s3Service
		log.Println("Using S3 storage")
	} else {
		uploadDir := os.Getenv("UPLOAD_DIR")
		if uploadDir == "" {
			uploadDir = "./storage/uploads"
		}
		storageService = services.NewLocalStorageService(uploadDir)
		log.Println("Using local storage")
	}

	// Initialize use cases
	registerUseCase := usecases.NewRegisterUserUseCase(userRepo, passwordService)
	loginUseCase := usecases.NewLoginUserUseCase(userRepo, refreshTokenRepo, passwordService, tokenService)
	refreshTokenUseCase := usecases.NewRefreshTokenUseCase(userRepo, refreshTokenRepo, tokenService)
	logoutUseCase := usecases.NewLogoutUseCase(refreshTokenRepo)

	createTodoUseCase := usecases.NewCreateTodoUseCase(todoRepo)
	getTodoUseCase := usecases.NewGetTodoUseCase(todoRepo)
	listTodosUseCase := usecases.NewListTodosUseCase(todoRepo)
	updateTodoUseCase := usecases.NewUpdateTodoUseCase(todoRepo)
	deleteTodoUseCase := usecases.NewDeleteTodoUseCase(todoRepo)

	createCategoryUseCase := usecases.NewCreateCategoryUseCase(categoryRepo)
	listCategoriesUseCase := usecases.NewListCategoriesUseCase(categoryRepo)
	updateCategoryUseCase := usecases.NewUpdateCategoryUseCase(categoryRepo)
	deleteCategoryUseCase := usecases.NewDeleteCategoryUseCase(categoryRepo)

	uploadAttachmentUseCase := usecases.NewUploadAttachmentUseCase(attachmentRepo, todoRepo, storageService)
	listAttachmentsUseCase := usecases.NewListAttachmentsUseCase(attachmentRepo, todoRepo)
	downloadAttachmentUseCase := usecases.NewDownloadAttachmentUseCase(attachmentRepo, todoRepo, storageService)
	deleteAttachmentUseCase := usecases.NewDeleteAttachmentUseCase(attachmentRepo, todoRepo, storageService)

	// Initialize handlers
	authHandler := httphandlers.NewAuthHandler(registerUseCase, loginUseCase, refreshTokenUseCase, logoutUseCase)
	todoHandler := httphandlers.NewTodoHandler(createTodoUseCase, getTodoUseCase, listTodosUseCase, updateTodoUseCase, deleteTodoUseCase)
	categoryHandler := httphandlers.NewCategoryHandler(createCategoryUseCase, listCategoriesUseCase, updateCategoryUseCase, deleteCategoryUseCase)

	maxUploadSize := int64(10 * 1024 * 1024) // 10MB
	attachmentHandler := httphandlers.NewAttachmentHandler(uploadAttachmentUseCase, listAttachmentsUseCase, downloadAttachmentUseCase, deleteAttachmentUseCase, maxUploadSize)

	// Setup router
	r := gin.New()
	r.Use(middleware.PanicRecovery())
	r.Use(middleware.APILogger())

	// CORS configuration
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Rate limiting: 100 requests per second with burst of 200
	rateLimiter := middleware.NewIPRateLimiter(rate.Limit(100), 200)
	r.Use(middleware.RateLimitMiddleware(rateLimiter))

	api := r.Group("/api")
	{
		api.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{"status": "ok"})
		})

		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/refresh", authHandler.RefreshToken)
			auth.POST("/logout", authHandler.Logout)

			// Protected routes
			protected := auth.Group("")
			protected.Use(middleware.AuthMiddleware(tokenService))
			{
				protected.POST("/logout-all", authHandler.LogoutAll)
			}
		}

		// Todo routes (all protected)
		todos := api.Group("/todos")
		todos.Use(middleware.AuthMiddleware(tokenService))
		{
			todos.POST("", todoHandler.Create)
			todos.GET("", todoHandler.List)
			todos.GET("/:id", todoHandler.Get)
			todos.PUT("/:id", todoHandler.Update)
			todos.DELETE("/:id", todoHandler.Delete)
		}

		// Category routes (all protected)
		categories := api.Group("/categories")
		categories.Use(middleware.AuthMiddleware(tokenService))
		{
			categories.POST("", categoryHandler.Create)
			categories.GET("", categoryHandler.List)
			categories.PUT("/:id", categoryHandler.Update)
			categories.DELETE("/:id", categoryHandler.Delete)
		}

		// Attachment routes (all protected)
		api.POST("/todos/:id/attachments", middleware.AuthMiddleware(tokenService), attachmentHandler.Upload)
		api.GET("/todos/:id/attachments", middleware.AuthMiddleware(tokenService), attachmentHandler.List)
		api.GET("/attachments/:id", middleware.AuthMiddleware(tokenService), attachmentHandler.Download)
		api.DELETE("/attachments/:id", middleware.AuthMiddleware(tokenService), attachmentHandler.Delete)
	}

	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8000"
	}

	// Create HTTP server
	srv := &http.Server{
		Addr:    ":" + port,
		Handler: r,
	}

	// Start server in goroutine
	go func() {
		log.Printf("Server starting on port %s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Server failed to start:", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exited gracefully")
}
