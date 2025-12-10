package main

import (
	"log"

	"todo/internal/handlers"
	"todo/internal/storage"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func main() {
	store, err := storage.NewJSONStorage()
	if err != nil {
		log.Fatalf("Ошибка инициализации хранилища: %v", err)
	}

	handler := handlers.NewTaskHandler(store)

	app := fiber.New()

	app.Use(logger.New())

	api := app.Group("/api/v1")

	auth := api.Group("/auth")
	auth.Post("/register", handler.Register)
	auth.Post("/login", handler.Login)

	tasks := api.Group("/tasks")
	tasks.Get("/", handler.GetTasks)
	tasks.Post("/", handler.CreateTask)
	tasks.Put("/:id/status", handler.UpdateTaskStatus)

	api.Get("/notifications", handler.GetNotifications)

	port := ":3000"
	log.Printf("Сервер запущен на порту %s", port)
	log.Fatal(app.Listen(port))
}
