package handlers

import (
	"sort"
	"time"

	"todo/internal/models"
	"todo/internal/storage"

	"github.com/gofiber/fiber/v2"
)

type TaskHandler struct {
	store *storage.JSONStorage
}

func NewTaskHandler(store *storage.JSONStorage) *TaskHandler {
	return &TaskHandler{store: store}
}

func (h *TaskHandler) Register(c *fiber.Ctx) error {
	var req models.UserAuthRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Неверный формат запроса",
		})
	}

	if req.Username == "" || req.Password == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "Имя пользователя и пароль обязательны",
		})
	}

	user, err := h.store.CreateUser(req.Username, req.Password)
	if err != nil {
		return c.Status(409).JSON(fiber.Map{
			"error": "Пользователь уже существует",
		})
	}

	return c.Status(201).JSON(fiber.Map{
		"message":  "Пользователь создан",
		"username": user.Username,
	})
}

func (h *TaskHandler) Login(c *fiber.Ctx) error {
	var req models.UserAuthRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Неверный формат запроса",
		})
	}

	user, exists := h.store.GetUser(req.Username)
	if !exists || user.Password != req.Password {
		return c.Status(401).JSON(fiber.Map{
			"error": "Неверное имя пользователя или пароль",
		})
	}

	user.NextID = user.CalculateNextID()

	return c.JSON(fiber.Map{
		"message":  "Вход выполнен",
		"username": user.Username,
		"next_id":  user.NextID,
	})
}

func (h *TaskHandler) GetTasks(c *fiber.Ctx) error {
	username := c.Query("username")
	if username == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "Имя пользователя обязательно",
		})
	}

	user, exists := h.store.GetUser(username)
	if !exists {
		return c.Status(404).JSON(fiber.Map{
			"error": "Пользователь не найден",
		})
	}

	tasks := make([]models.Task, len(user.Tasks))
	copy(tasks, user.Tasks)

	sort.Slice(tasks, func(i, j int) bool {
		return tasks[i].Deadline.Before(tasks[j].Deadline)
	})

	return c.JSON(fiber.Map{
		"tasks":   tasks,
		"next_id": user.NextID,
		"total":   len(tasks),
	})
}

func (h *TaskHandler) CreateTask(c *fiber.Ctx) error {
	username := c.Query("username")
	if username == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "Имя пользователя обязательно",
		})
	}

	user, exists := h.store.GetUser(username)
	if !exists {
		return c.Status(404).JSON(fiber.Map{
			"error": "Пользователь не найден",
		})
	}

	var req models.TaskRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Неверный формат запроса",
		})
	}

	category := req.Category
	if category == "" {
		category = models.CategoryWork
	}

	priority := req.Priority
	if priority == "" {
		priority = models.PriorityMedium
	}

	task := models.Task{
		ID:        user.NextID,
		Title:     req.Title,
		Category:  category,
		Status:    models.StatusPending,
		CreatedAt: time.Now().UTC(),
		Deadline:  req.Deadline,
		Priority:  priority,
	}

	user.Tasks = append(user.Tasks, task)
	user.NextID++

	if err := h.store.UpdateUser(user); err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Ошибка сохранения",
		})
	}

	h.store.SaveUsers()

	return c.Status(201).JSON(task)
}

func (h *TaskHandler) UpdateTaskStatus(c *fiber.Ctx) error {
	username := c.Query("username")
	if username == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "Имя пользователя обязательно",
		})
	}

	taskID, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Неверный ID задачи",
		})
	}

	user, exists := h.store.GetUser(username)
	if !exists {
		return c.Status(404).JSON(fiber.Map{
			"error": "Пользователь не найден",
		})
	}

	var req models.StatusUpdateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Неверный формат запроса",
		})
	}

	validStatus := false
	for _, s := range models.ValidStatuses {
		if s == req.Status {
			validStatus = true
			break
		}
	}
	if !validStatus {
		return c.Status(400).JSON(fiber.Map{
			"error": "Неверный статус",
		})
	}

	taskUpdated := false
	for i := range user.Tasks {
		if user.Tasks[i].ID == taskID {
			user.Tasks[i].Status = req.Status
			taskUpdated = true
			break
		}
	}

	if !taskUpdated {
		return c.Status(404).JSON(fiber.Map{
			"error": "Задача не найдена",
		})
	}

	if err := h.store.UpdateUser(user); err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Ошибка сохранения",
		})
	}

	h.store.SaveUsers()

	var updatedTask models.Task
	for _, t := range user.Tasks {
		if t.ID == taskID {
			updatedTask = t
			break
		}
	}

	return c.JSON(fiber.Map{
		"message": "Статус обновлен",
		"task":    updatedTask,
	})
}

func (h *TaskHandler) GetNotifications(c *fiber.Ctx) error {
	username := c.Query("username")
	if username == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "Имя пользователя обязательно",
		})
	}

	user, exists := h.store.GetUser(username)
	if !exists {
		return c.Status(404).JSON(fiber.Map{
			"error": "Пользователь не найден",
		})
	}

	now := time.Now().UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	var overdue, upcoming []models.Task

	for _, t := range user.Tasks {
		if t.Status == models.StatusCompleted {
			continue
		}

		deadlineDay := time.Date(t.Deadline.Year(), t.Deadline.Month(), t.Deadline.Day(), 0, 0, 0, 0, time.UTC)

		if deadlineDay.Before(today) {
			overdue = append(overdue, t)
		} else if deadlineDay.Equal(today) {
			upcoming = append(upcoming, t)
		}
	}

	return c.JSON(fiber.Map{
		"overdue":     overdue,
		"upcoming":    upcoming,
		"user":        username,
		"total_tasks": len(user.Tasks),
	})
}
