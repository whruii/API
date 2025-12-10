package storage

import (
	"encoding/json"
	"os"
	"sync"
	"todo/internal/models"
)

const usersFile = "users.json"

type JSONStorage struct {
	users map[string]models.User
	mu    sync.RWMutex
}

func NewJSONStorage() (*JSONStorage, error) {
	storage := &JSONStorage{
		users: make(map[string]models.User),
	}
	err := storage.loadUsers()
	return storage, err
}

func (s *JSONStorage) loadUsers() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	file, err := os.Open(usersFile)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer file.Close()

	var users map[string]models.User
	if err := json.NewDecoder(file).Decode(&users); err != nil {
		return err
	}

	for username, user := range users {
		user.NextID = user.CalculateNextID()
		users[username] = user
	}

	s.users = users
	return nil
}

func (s *JSONStorage) SaveUsers() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	file, err := os.Create(usersFile)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(s.users)
}

func (s *JSONStorage) GetUser(username string) (models.User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, exists := s.users[username]
	return user, exists
}

func (s *JSONStorage) CreateUser(username, password string) (models.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.users[username]; exists {
		return models.User{}, os.ErrExist
	}

	user := models.User{
		Username: username,
		Password: password,
		Tasks:    []models.Task{},
		NextID:   1,
	}

	s.users[username] = user
	return user, nil
}

func (s *JSONStorage) UpdateUser(user models.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.users[user.Username] = user
	return nil
}

func (s *JSONStorage) GetAllUsers() map[string]models.User {
	s.mu.RLock()
	defer s.mu.RUnlock()

	usersCopy := make(map[string]models.User)
	for k, v := range s.users {
		usersCopy[k] = v
	}
	return usersCopy
}
