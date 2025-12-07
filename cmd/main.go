package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"fertirice/internal/config"
	"fertirice/internal/database"
	"fertirice/internal/handler"
	"fertirice/internal/middleware"
	"fertirice/internal/repository"
	"fertirice/internal/service"
	"fertirice/pkg/response"
	"fertirice/pkg/router"
)

// ============ PURE CONFIGURATION ============

func loadConfiguration() *config.Config {
	return config.LoadConfig()
}

func createDatabaseConfig() database.ConnectionConfig {
	return database.CreateConnectionConfig(
		getEnvOrDefault("DB_HOST", "localhost"),
		getEnvOrDefault("DB_PORT", "3306"),
		getEnvOrDefault("DB_USER", "root"),
		getEnvOrDefault("DB_PASSWORD", ""),
		getEnvOrDefault("DB_NAME", "fertirice_db"),
	)
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// ============ DATABASE INITIALIZATION ============

func initializeDatabase() (*sql.DB, error) {
	dbConfig := createDatabaseConfig()
	
	log.Println("🔌 Connecting to MySQL database...")
	db, err := database.Connect(dbConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}
	
	if err := database.TestConnection(db); err != nil {
		return nil, fmt.Errorf("database connection test failed: %w", err)
	}
	log.Println("✅ Database connected successfully!")
	
	log.Println("🚀 Running database migrations...")
	if err := database.RunMigrations(db); err != nil {
		return nil, fmt.Errorf("migration failed: %w", err)
	}
	log.Println("✅ Migrations completed successfully!")
	
	return db, nil
}

// ============ DEPENDENCY INJECTION ============

type Dependencies struct {
	UserRepo           repository.UserRepository
	FertilizerRepo     repository.FertilizerRepository
	RecommendationRepo repository.RecommendationRepository
	UserService        *service.UserService
	AuthHandler        *handler.AuthHandler
	UserHandler        *handler.UserHandler
}

func initializeDependencies(db *sql.DB) *Dependencies {
	userRepo := repository.NewUserRepository(db)
	fertilizerRepo := repository.NewFertilizerRepository(db)
	recommendationRepo := repository.NewRecommendationRepository(db)
	
	userService := service.NewUserService(userRepo)
	
	authHandler := handler.NewAuthHandler(userService)
	userHandler := handler.NewUserHandler(userService)
	
	return &Dependencies{
		UserRepo:           userRepo,
		FertilizerRepo:     fertilizerRepo,
		RecommendationRepo: recommendationRepo,
		UserService:        userService,
		AuthHandler:        authHandler,
		UserHandler:        userHandler,
	}
}

// ============ ROUTER SETUP ============

func setupRoutes(deps *Dependencies) *router.Router {
	r := router.New()
	
	// ⚠️ TIDAK PAKAI middleware.CORS() lagi karena sudah di router.ServeHTTP
	r.Use(middleware.Logger())
	
	// Public routes
	r.POST("/api/auth/register", deps.AuthHandler.Register)
	r.POST("/api/auth/login", deps.AuthHandler.Login)
	
	// Protected routes - User
	r.GET("/api/users/:id", middleware.JWTAuth()(deps.UserHandler.GetUser))
	r.PUT("/api/users/:id", middleware.JWTAuth()(deps.UserHandler.UpdateUser))
	r.DELETE("/api/users/:id", middleware.JWTAuth()(deps.UserHandler.DeleteUser))
	r.GET("/api/users/:id/profile", middleware.JWTAuth()(deps.UserHandler.GetUserProfile))
	
	// Fertilizer routes
	r.GET("/api/fertilizers", middleware.JWTAuth()(createGetFertilizersHandler(deps.FertilizerRepo)))
	r.GET("/api/fertilizers/:id", middleware.JWTAuth()(createGetFertilizerHandler(deps.FertilizerRepo)))
	
	// Recommendation routes
	r.POST("/api/recommendations", middleware.JWTAuth()(handler.CreateRecommendation))
	r.GET("/api/recommendations/:id", middleware.JWTAuth()(handler.GetRecommendation))
	r.GET("/api/recommendations/user/:userId", middleware.JWTAuth()(handler.GetRecommendationHistory))
	
	// Soil analysis route
	r.POST("/api/soil/analyze", middleware.JWTAuth()(handler.AnalyzeSoil))
	
	// Cost estimation route
	r.POST("/api/cost/estimate", middleware.JWTAuth()(handler.EstimateCost))
	
	// Health check
	r.GET("/health", healthCheckHandler)
	
	return r
}

// ============ HANDLER CREATORS ============

func createGetFertilizersHandler(repo repository.FertilizerRepository) router.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		result := repo.FindAll()
		
		if result.IsError() {
			response.Error(w, http.StatusInternalServerError, result.Error.Error())
			return
		}
		
		response.Success(w, result.Value, "Fertilizers retrieved successfully")
	}
}

func createGetFertilizerHandler(repo repository.FertilizerRepository) router.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := router.Param(r, "id")
		
		result := repo.FindByID(id)
		
		if result.IsError() {
			if repository.IsNotFoundError(result.Error) {
				response.Error(w, http.StatusNotFound, "Fertilizer not found")
				return
			}
			response.Error(w, http.StatusInternalServerError, result.Error.Error())
			return
		}
		
		response.Success(w, result.Value, "Fertilizer found")
	}
}

func healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"healthy","service":"fertirice-api"}`))
}

// ============ SERVER INITIALIZATION ============

func startServer(port string, handler http.Handler) error {
	addr := ":" + port
	
	log.Println("============================================================")
	log.Println("🌾 FertiRice API - Functional Programming Edition")
	log.Println("============================================================")
	log.Printf("🚀 Server running on http://localhost%s\n", addr)
	log.Println("📚 Endpoints: /api/auth/register, /api/auth/login, /health")
	log.Println("============================================================")
	
	return http.ListenAndServe(addr, handler)
}

func cleanup(db *sql.DB) {
	log.Println("🧹 Cleaning up resources...")
	if err := database.CloseConnection(db); err != nil {
		log.Printf("⚠️  Error closing database: %v\n", err)
	}
	log.Println("✅ Cleanup completed")
}

// ============ MAIN APPLICATION ============

func main() {
	cfg := loadConfiguration()
	
	db, err := initializeDatabase()
	if err != nil {
		log.Fatalf("❌ Database initialization failed: %v", err)
	}
	defer cleanup(db)
	
	deps := initializeDependencies(db)
	routes := setupRoutes(deps)
	
	if err := startServer(cfg.Port, routes); err != nil {
		log.Fatalf("❌ Server failed to start: %v", err)
	}
}