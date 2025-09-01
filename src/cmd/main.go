package main

import (
	"context"
	"encoding/gob"
	"fmt"
	"hackathon-unn/src/config"
	"hackathon-unn/src/internal/auth"
	"hackathon-unn/src/internal/db"
	"hackathon-unn/src/internal/docs"
	"hackathon-unn/src/internal/tasks"
	"hackathon-unn/src/internal/user"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func main() {
	// Load config (.env)
	if err := config.Init(); err != nil {
		log.Fatalf("Failed to initialize config: %v", err)
	}

	// Init Redis (shared for sessions, users, tasks)
	db.InitRedisFromConfig()
	if err := db.PingRedis(context.Background()); err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	log.Println("Connected to Redis")

	// Init session store (Redis-backed)
	auth.InitSessionStore()

	app := fiber.New()
	// Register Swagger docs
	docs.Register(app)

	gob.Register(uuid.UUID{})

	// User + Auth wiring
	userRepo := user.NewUserRepository()
	userService := user.NewUserService(userRepo)
	authService := auth.NewAuthService(userService)
	authHandler := auth.NewAuthHandler(authService)
	authGroup := app.Group("/auth")
	authGroup.Post("/register", authHandler.Register)
	authGroup.Post("/login", authHandler.Login)
	authGroup.Post("/logout", auth.RequireAuth(), authHandler.Logout)

	// Tasks wiring
	taskRepo := tasks.NewTaskRepository()
	taskService := tasks.NewTaskService(taskRepo)
	taskHandler := tasks.NewTaskHandler(taskService)
	taskGroup := app.Group("/tasks", auth.RequireAuth())
	taskGroup.Post("/", taskHandler.CreateTask)
	taskGroup.Get("/", taskHandler.ListTasks)
	taskGroup.Get("/:id", taskHandler.GetTask)
	taskGroup.Put("/:id", taskHandler.UpdateTask)
	taskGroup.Delete("/:id", taskHandler.DeleteTask)

	port := "5000"
	if err := app.Listen(fmt.Sprintf(":%s", port)); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
	log.Printf("Server started on port %s", port)
}
