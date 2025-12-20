package storage

import (
	"backend/models"
	"fmt"
	"sync"
)

type UserStorage interface {
	GetAll() ([]models.User, error)
	Create(user models.User) (*models.User, error)
	Delete(id int) error
	GetByID(id int) (*models.User, error)
	Update(id int, updateUser models.User) error
}

type MemoryStorage struct {
	users     []models.User
	currentID int
	mutex     sync.RWMutex
}

func NewMemoryStorage() *MemoryStorage {
	// Инициализация тестовыми данными
	return &MemoryStorage{
		users: []models.User{
			{ID: 1, Email: "test@example.com", Password: "password123"},
		},
		currentID: 2,
	}
}

func (s *MemoryStorage) GetAll() ([]models.User, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.users, nil
}

func (s *MemoryStorage) Create(user models.User) (*models.User, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	user.ID = s.currentID
	s.currentID++
	s.users = append(s.users, user)

	return &user, nil
}

func (s *MemoryStorage) Delete(id int) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	for i, user := range s.users {
		if user.ID == id {
			s.users = append(s.users[:i], s.users[i+1:]...)
			return nil
		}
	}

	return ErrUserNotFound
}

func (s *MemoryStorage) GetByID(id int) (*models.User, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	for _, user := range s.users {
		if user.ID == id {
			return &user, nil
		}
	}

	return nil, ErrUserNotFound
}

func (s *MemoryStorage) Update(id int, updateUser models.User) error {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	for i, user := range s.users {
		if user.ID == id {
			updateUser.ID = id
			s.users[i] = updateUser
			return nil
		}
	}

	return ErrUserNotFound
}

// Ошибки хранилища
var (
	ErrUserNotFound = fmt.Errorf("user not found")
	ErrInvalidData  = fmt.Errorf("invalid user data")
)

func init() {
	// Инициализация глобального хранилища
	Storage = NewMemoryStorage()
}

// Глобальная переменная хранилища (в реальном приложении лучше использовать dependency injection)
var Storage UserStorage
