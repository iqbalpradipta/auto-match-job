package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"auto-match-job/internal/domain/users"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type UserUsecase struct {
	repo      users.UserRepository
	jwtSecret string
}

func NewUserUsecase(repo users.UserRepository, jwtSecret string) *UserUsecase {
	return &UserUsecase{
		repo:      repo,
		jwtSecret: jwtSecret,
	}
}

func (u *UserUsecase) Register(ctx context.Context, input users.RegisterInput) (*users.AuthResponse, error) {
	if input.Email == "" || input.Password == "" || input.Name == "" {
		return nil, errors.New("name, email, and password are required")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	now := time.Now()
	user := &users.User{
		ID:        uuid.New().String(),
		Name:      input.Name,
		Email:     input.Email,
		Password:  string(hashedPassword),
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := u.repo.Create(ctx, user); err != nil {
		return nil, err
	}

	token, err := u.generateJWT(user.ID, user.Email)
	if err != nil {
		return nil, err
	}

	sanitized := *user
	sanitized.Password = ""

	return &users.AuthResponse{
		Token: token,
		User:  sanitized,
	}, nil
}

func (u *UserUsecase) Login(ctx context.Context, input users.LoginInput) (*users.AuthResponse, error) {
	if input.Email == "" || input.Password == "" {
		return nil, errors.New("email and password are required")
	}

	user, err := u.repo.GetByEmail(ctx, input.Email)
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		return nil, errors.New("invalid email or password")
	}

	token, err := u.generateJWT(user.ID, user.Email)
	if err != nil {
		return nil, err
	}

	sanitized := *user
	sanitized.Password = ""

	return &users.AuthResponse{
		Token: token,
		User:  sanitized,
	}, nil
}

func (u *UserUsecase) generateJWT(userID, email string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"email":   email,
		"exp":     time.Now().Add(time.Hour * 24 * 7).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(u.jwtSecret))
	if err != nil {
		return "", fmt.Errorf("failed to sign JWT: %w", err)
	}

	return tokenString, nil
}
