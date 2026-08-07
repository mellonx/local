package service

import (
	"context"
	"testing"

	"github.com/mellonx/local/gin-tdd-scaffold/internal/cache"
	"github.com/mellonx/local/gin-tdd-scaffold/internal/pkg/token"
	"github.com/mellonx/local/gin-tdd-scaffold/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestAuthService_Register verifies the full registration flow using in-memory
// fakes for both the database and cache. No MySQL or Redis instance is required.
func TestAuthService_Register(t *testing.T) {
	ctx := context.Background()
	svc := NewAuthService(
		repository.NewMemoryUserRepository(),
		cache.NewMemoryCache(),
		token.NewManager("test-secret", 3600),
	)

	t.Run("success creates user and returns token", func(t *testing.T) {
		res, err := svc.Register(ctx, RegisterInput{
			Username: "alice",
			Email:    "alice@example.com",
			Password: "secret123",
		})
		require.NoError(t, err)
		assert.Equal(t, "alice", res.User.Username)
		assert.Equal(t, "alice@example.com", res.User.Email)
		assert.NotEmpty(t, res.Token)
		assert.NotZero(t, res.User.ID)
	})

	t.Run("duplicate username is rejected", func(t *testing.T) {
		_, err := svc.Register(ctx, RegisterInput{
			Username: "bob",
			Email:    "bob1@example.com",
			Password: "pass123",
		})
		require.NoError(t, err)

		_, err = svc.Register(ctx, RegisterInput{
			Username: "bob",
			Email:    "bob2@example.com",
			Password: "pass456",
		})
		assert.ErrorIs(t, err, ErrUserAlreadyExists)
	})

	t.Run("duplicate email is rejected", func(t *testing.T) {
		_, err := svc.Register(ctx, RegisterInput{
			Username: "charlie1",
			Email:    "charlie@example.com",
			Password: "pass123",
		})
		require.NoError(t, err)

		_, err = svc.Register(ctx, RegisterInput{
			Username: "charlie2",
			Email:    "charlie@example.com",
			Password: "pass456",
		})
		assert.ErrorIs(t, err, ErrUserAlreadyExists)
	})

	t.Run("validation rejects empty fields", func(t *testing.T) {
		_, err := svc.Register(ctx, RegisterInput{Username: "", Email: "a@b.com", Password: "123456"})
		assert.ErrorIs(t, err, ErrValidation)

		_, err = svc.Register(ctx, RegisterInput{Username: "dave", Email: "", Password: "123456"})
		assert.ErrorIs(t, err, ErrValidation)

		_, err = svc.Register(ctx, RegisterInput{Username: "dave", Email: "dave@b.com", Password: "12345"})
		assert.ErrorIs(t, err, ErrValidation)
	})

	t.Run("validation rejects malformed email", func(t *testing.T) {
		_, err := svc.Register(ctx, RegisterInput{Username: "eve", Email: "notanemail", Password: "123456"})
		assert.ErrorIs(t, err, ErrValidation)
	})
}

// TestAuthService_Login validates the login flow against an in-memory user repo.
func TestAuthService_Login(t *testing.T) {
	ctx := context.Background()
	svc := NewAuthService(
		repository.NewMemoryUserRepository(),
		cache.NewMemoryCache(),
		token.NewManager("test-secret", 3600),
	)

	// Pre-register a user
	_, err := svc.Register(ctx, RegisterInput{
		Username: "frank",
		Email:    "frank@example.com",
		Password: "correctpass",
	})
	require.NoError(t, err)

	t.Run("correct credentials return token", func(t *testing.T) {
		res, err := svc.Login(ctx, LoginInput{Username: "frank", Password: "correctpass"})
		require.NoError(t, err)
		assert.Equal(t, "frank", res.User.Username)
		assert.NotEmpty(t, res.Token)
	})

	t.Run("wrong password is rejected", func(t *testing.T) {
		_, err := svc.Login(ctx, LoginInput{Username: "frank", Password: "wrongpass"})
		assert.ErrorIs(t, err, ErrInvalidCredential)
	})

	t.Run("nonexistent user is rejected", func(t *testing.T) {
		_, err := svc.Login(ctx, LoginInput{Username: "nobody", Password: "pass"})
		assert.ErrorIs(t, err, ErrInvalidCredential)
	})

	t.Run("empty fields fail validation", func(t *testing.T) {
		_, err := svc.Login(ctx, LoginInput{Username: "", Password: "pass"})
		assert.ErrorIs(t, err, ErrValidation)

		_, err = svc.Login(ctx, LoginInput{Username: "frank", Password: ""})
		assert.ErrorIs(t, err, ErrValidation)
	})
}
