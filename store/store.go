package store

import (
	"errors"
	"sync"
)

var ErrUserExists = errors.New("user already exists")
var ErrUserNotFound = errors.New("user not found")

type User struct {
	Email        string
	PasswordHash string
	TOTPSecret   string
}

type Store struct {
	mu    sync.RWMutex
	users map[string]User
}

func New() *Store {
	return &Store{users: make(map[string]User)}
}

func (s *Store) Save(user User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.users[user.Email]; exists {
		return ErrUserExists
	}

	s.users[user.Email] = user
	return nil
}

func (s *Store) Find(email string) (User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, ok := s.users[email]
	if !ok {
		return User{}, ErrUserNotFound
	}

	return user, nil
}

func (s *Store) Update(user User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.users[user.Email]; !exists {
		return ErrUserNotFound
	}

	s.users[user.Email] = user
	return nil
}
