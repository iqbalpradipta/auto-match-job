package repository_test

import (
	"context"
	"testing"
	"time"

	"auto-match-job/internal/domain/users"
	"auto-match-job/internal/domain/users/repository"

	"github.com/stretchr/testify/assert"
)

func TestMemoryUserRepository(t *testing.T) {
	repo := repository.NewMemoryUserRepository()
	ctx := context.Background()

	u := &users.User{
		ID:        "user-1",
		Name:      "Test User",
		Email:     "test@example.com",
		Password:  "hashedpassword",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err := repo.Create(ctx, u)
	assert.NoError(t, err)

	fetched, err := repo.GetByEmail(ctx, "test@example.com")
	assert.NoError(t, err)
	assert.Equal(t, u.ID, fetched.ID)
	assert.Equal(t, u.Name, fetched.Name)

	fetchedByID, err := repo.GetByID(ctx, "user-1")
	assert.NoError(t, err)
	assert.Equal(t, u.Email, fetchedByID.Email)

	_, err = repo.GetByEmail(ctx, "notfound@example.com")
	assert.Error(t, err)
}
