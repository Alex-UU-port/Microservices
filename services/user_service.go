package services

import (
	"errors"
	"fmt"
	"sync"

	"go-microservice/models"
)

var (
	ErrUserNotFound = errors.New("user not found")
	ErrInvalidUser  = errors.New("invalid user data")
)

// UserService — интерфейс для работы с пользователями.
// Позволяет легко подменить реализацию (in-memory, Postgres, Redis и т.п.).
type UserService interface {
	GetAll() []models.User
	GetByID(id int) (models.User, bool)
	Create(user models.User) (models.User, error)
	Update(id int, user models.User) (models.User, error)
	Delete(id int) error
}

// InMemoryUserService — потокобезопасная реализация в памяти.
type InMemoryUserService struct {
	mu     sync.RWMutex
	users  map[int]models.User
	nextID int
}

// NewInMemoryUserService создаёт пустой in-memory сервис.
func NewInMemoryUserService() *InMemoryUserService {
	return &InMemoryUserService{
		users:  make(map[int]models.User),
		nextID: 1,
	}
}

func (s *InMemoryUserService) GetAll() []models.User {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]models.User, 0, len(s.users))
	for _, u := range s.users {
		result = append(result, u)
	}
	return result
}

func (s *InMemoryUserService) GetByID(id int) (models.User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	u, ok := s.users[id]
	return u, ok
}

func (s *InMemoryUserService) Create(user models.User) (models.User, error) {
	if err := user.Validate(); err != nil {
		return models.User{}, fmt.Errorf("%w: %v", ErrInvalidUser, err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	user.ID = s.nextID
	s.nextID++
	s.users[user.ID] = user

	return user, nil
}

func (s *InMemoryUserService) Update(id int, user models.User) (models.User, error) {
	if err := user.Validate(); err != nil {
		return models.User{}, fmt.Errorf("%w: %v", ErrInvalidUser, err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.users[id]; !ok {
		return models.User{}, ErrUserNotFound
	}

	user.ID = id
	s.users[id] = user

	return user, nil
}

func (s *InMemoryUserService) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.users[id]; !ok {
		return ErrUserNotFound
	}

	delete(s.users, id)
	return nil
}
