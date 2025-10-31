package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/paulmogo/company-service/internal/config"
	"github.com/paulmogo/company-service/internal/database"
	"github.com/paulmogo/company-service/internal/events"
	"github.com/paulmogo/company-service/internal/handler"
	"github.com/paulmogo/company-service/internal/middleware"
	"github.com/paulmogo/company-service/internal/repository"
	"github.com/paulmogo/company-service/internal/service"
	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg, err := config.Load("config/config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Setup database
	dbConfig := database.Config{
		Host:            cfg.Database.Host,
		Port:            cfg.Database.Port,
		User:            cfg.Database.User,
		Password:        cfg.Database.Password,
		DBName:          cfg.Database.DBName,
		SSLMode:         cfg.Database.SSLMode,
		MaxOpenConns:    cfg.Database.MaxOpenConns,
		MaxIdleConns:    cfg.Database.MaxIdleConns,
		ConnMaxLifetime: cfg.Database.ConnMaxLifetime,
	}

	db, err := database.NewConnection(dbConfig)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Run migrations
	if err := database.RunMigrations(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Setup Kafka producer
	var producer events.KafkaProducer
	if cfg.Kafka.Enabled {
		kafkaProducer := events.NewKafkaProducer(cfg.Kafka.Brokers, cfg.Kafka.Topic, true)
		defer kafkaProducer.Close()
		producer = *kafkaProducer
	} else {
		noOpProducer := events.NewNoOpProducer()
		defer noOpProducer.Close()
		// Type assertion to match the interface
		producer = *events.NewKafkaProducer(nil, "", false)
	}

	// Setup repositories
	companyRepo := repository.NewPostgresCompanyRepository(db)

	// Setup services
	companyService := service.NewCompanyService(companyRepo, &producer)

	// Setup middleware
	authMiddleware := middleware.NewAuthMiddleware(cfg.JWT.Secret)

	// Setup handlers
	companyHandler := handler.NewCompanyHandler(companyService)
	authHandler := handler.NewAuthHandler(authMiddleware)

	// Setup router
	if cfg.Logging.Level == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(middleware.Logger())
	router.Use(middleware.Recovery())
	router.Use(middleware.CORS())

	// Public routes
	router.GET("/health", authHandler.Health)
	router.POST("/auth/login", authHandler.Login)

	// Protected routes
	api := router.Group("/api/v1")
	api.Use(authMiddleware.Authenticate())
	{
		api.POST("/companies", companyHandler.Create)
		api.GET("/companies/:id", companyHandler.GetByID)
		api.PATCH("/companies/:id", companyHandler.Patch)
		api.DELETE("/companies/:id", companyHandler.Delete)
	}

	// Setup server
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	// Start server in goroutine
	go func() {
		log.Printf("Starting server on port %d", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
