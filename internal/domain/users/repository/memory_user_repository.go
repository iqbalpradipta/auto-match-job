package repository

import (
	"context"
	"errors"
	"sync"

	"auto-match-job/internal/domain/users"
)

type MemoryUserRepository struct {
	mu    sync.RWMutex
	store map[string]*users.User
}

func NewMemoryUserRepository() *MemoryUserRepository {
	return &MemoryUserRepository{
		store: make(map[string]*users.User),
	}
}

func (r *MemoryUserRepository) Create(ctx context.Context, user *users.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, u := range r.store {
		if u.Email == user.Email {
			return errors.New("user with this email already exists")
		}
	}

	r.store[user.ID] = user
	return nil
}

func (r *MemoryUserRepository) GetByEmail(ctx context.Context, email string) (*users.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, u := range r.store {
		if u.Email == email {
			return u, nil
		}
	}
	return nil, errors.New("user not found")
}

func (r *MemoryUserRepository) GetByID(ctx context.Context, id string) (*users.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	u, exists := r.store[id]
	if !exists {
		return nil, errors.New("user not found")
	}
	return u, nil
}
