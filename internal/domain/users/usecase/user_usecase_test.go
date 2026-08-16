package usecase_test

import (
	"context"
	"testing"

	"auto-match-job/internal/domain/users"
	"auto-match-job/internal/domain/users/repository"
	"auto-match-job/internal/domain/users/usecase"

	"github.com/stretchr/testify/assert"
)

func TestUserUsecase_RegisterAndLogin(t *testing.T) {
	repo := repository.NewMemoryUserRepository()
	jwtSecret := "test-secret"
	uc := usecase.NewUserUsecase(repo, jwtSecret)
	ctx := context.Background()

	regInput := users.RegisterInput{
		Name:     "Jane Doe",
		Email:    "jane@example.com",
		Password: "password123",
	}

	res, err := uc.Register(ctx, regInput)
	assert.NoError(t, err)
	assert.NotEmpty(t, res.Token)
	assert.Equal(t, "Jane Doe", res.User.Name)
	assert.Equal(t, "jane@example.com", res.User.Email)
	assert.Empty(t, res.User.Password)

	// Duplicate register should fail
	_, err = uc.Register(ctx, regInput)
	assert.Error(t, err)

	// Login with correct credentials
	loginRes, err := uc.Login(ctx, users.LoginInput{
		Email:    "jane@example.com",
		Password: "password123",
	})
	assert.NoError(t, err)
	assert.NotEmpty(t, loginRes.Token)

	// Login with wrong password
	_, err = uc.Login(ctx, users.LoginInput{
		Email:    "jane@example.com",
		Password: "wrongpassword",
	})
	assert.Error(t, err)
}
