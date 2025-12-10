package models

import "time"

const (
	CategoryWork      = "работа"
	CategoryShopping  = "покупки"
	CategoryHousehold = "дела по дому"
	CategoryMeetings  = "встречи"
)

var ValidCategories = []string{
	CategoryWork,
	CategoryShopping,
	CategoryHousehold,
	CategoryMeetings,
}

const (
	PriorityLow    = "низкий"
	PriorityMedium = "средний"
	PriorityHigh   = "высокий"
)

var ValidPriorities = []string{
	PriorityLow,
	PriorityMedium,
	PriorityHigh,
}

const (
	StatusPending   = "в ожидании"
	StatusProgress  = "выполняется"
	StatusCompleted = "завершена"
)

var ValidStatuses = []string{
	StatusPending,
	StatusProgress,
	StatusCompleted,
}

type Task struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Category  string    `json:"category"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	Deadline  time.Time `json:"deadline"`
	Priority  string    `json:"priority"`
}

type User struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Tasks    []Task `json:"tasks"`
	NextID   int    `json:"next_id"`
}

func (u *User) CalculateNextID() int {
	maxID := 0
	for _, task := range u.Tasks {
		if task.ID > maxID {
			maxID = task.ID
		}
	}
	return maxID + 1
}

type TaskRequest struct {
	Title    string    `json:"title"`
	Category string    `json:"category"`
	Priority string    `json:"priority"`
	Deadline time.Time `json:"deadline"`
}

type StatusUpdateRequest struct {
	Status string `json:"status"`
}

type UserAuthRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}
