package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"auto-match-job/internal/domain/users"
	"auto-match-job/internal/domain/users/handler"
	"auto-match-job/internal/domain/users/repository"
	"auto-match-job/internal/domain/users/usecase"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
)

func TestUserHandler(t *testing.T) {
	e := echo.New()
	repo := repository.NewMemoryUserRepository()
	uc := usecase.NewUserUsecase(repo, "secret")
	h := handler.NewUserHandler(uc)

	// Test Register
	regInput := users.RegisterInput{
		Name:     "John Handler",
		Email:    "john@example.com",
		Password: "password123",
	}
	body, _ := json.Marshal(regInput)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := h.Register(c)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, rec.Code)

	// Test Login
	loginInput := users.LoginInput{
		Email:    "john@example.com",
		Password: "password123",
	}
	loginBody, _ := json.Marshal(loginInput)
	loginReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(loginBody))
	loginReq.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	loginRec := httptest.NewRecorder()
	cLogin := e.NewContext(loginReq, loginRec)

	err = h.Login(cLogin)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, loginRec.Code)
}
