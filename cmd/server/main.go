package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"rbac5/internal/domain"
	"rbac5/internal/handler"
	"rbac5/internal/repository"
	"rbac5/internal/service"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	// Config constants (Or load from env)
	mongoURI := "mongodb://localhost:27017"
	dbName := "rbac5"
	// redisAddr := "localhost:6379"

	// Connect to MongoDB
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoURI))
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	defer func() {
		if err := client.Disconnect(context.Background()); err != nil {
			log.Printf("Failed to disconnect MongoDB: %v", err)
		}
	}()

	db := client.Database(dbName)

	// Repositories
	userRoleRepo := repository.NewMongoUserRoleRepository(db)
	metaRepo := repository.NewMongoMetadataRepository(db)
	// redisRepo := repository.NewRedisCacheRepository(redisAddr) // Optional

	// Strategies
	strategies := map[string]domain.ResourceStrategy{
		domain.ResourceDashboard: service.NewDashboardStrategy(),
	}

	// Service
	// Note: We are mocking/skipping Redis caching for now as we didn't update Service constructor
	// If we want to add Redis, we need to update NewRBACService to accept it.
	// For now, we stick to the Service signature we implemented.
	svc := service.NewRBACService(userRoleRepo, metaRepo, strategies, nil)

	// Echo
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	// Hander
	apiGroup := e.Group("/api/v1")
	handler.NewRBACHandler(apiGroup, svc)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	if err := e.Start(":" + port); err != nil && err != http.ErrServerClosed {
		e.Logger.Fatal("shutting down the server")
	}
}
