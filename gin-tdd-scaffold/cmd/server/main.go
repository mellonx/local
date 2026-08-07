// Package main is the server entry point. It connects to MySQL and Redis,
// auto-migrates the schema, wires the service graph, and starts the HTTP server.
package main

import (
	"context"
	"log"
	"time"

	"github.com/mellonx/local/gin-tdd-scaffold/config"
	"github.com/mellonx/local/gin-tdd-scaffold/internal/app"
	"github.com/mellonx/local/gin-tdd-scaffold/internal/cache"
	"github.com/mellonx/local/gin-tdd-scaffold/internal/model"
	"github.com/mellonx/local/gin-tdd-scaffold/internal/pkg/token"
	"github.com/mellonx/local/gin-tdd-scaffold/internal/repository"
	"github.com/mellonx/local/gin-tdd-scaffold/internal/service"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	cfg := config.Load()

	// Connect to MySQL
	db, err := gorm.Open(mysql.Open(cfg.DSN), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to MySQL: %v", err)
	}
	log.Println("Connected to MySQL")

	// Auto-migrate schema
	if err := db.AutoMigrate(&model.User{}); err != nil {
		log.Fatalf("Failed to migrate schema: %v", err)
	}
	log.Println("Schema migrated")

	// Connect to Redis
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	log.Println("Connected to Redis")

	// Wire the service layer
	userRepo := repository.NewGormUserRepository(db)
	cacheLayer := cache.NewRedisCache(rdb)
	tokens := token.NewManager(cfg.JWTSecret, cfg.JWTExpiration)
	authSvc := service.NewAuthService(userRepo, cacheLayer, tokens)

	// Start the HTTP server
	r := app.SetupRouter(authSvc, tokens)
	addr := ":" + cfg.HTTPPort
	log.Printf("Starting server on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
