// Package service holds the application's business logic. It depends only on
// the repository and cache interfaces, which is what makes it unit-testable
// without a live MySQL or Redis instance.
package service

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/mellonx/local/gin-tdd-scaffold/internal/cache"
	"github.com/mellonx/local/gin-tdd-scaffold/internal/model"
	"github.com/mellonx/local/gin-tdd-scaffold/internal/pkg/hash"
	"github.com/mellonx/local/gin-tdd-scaffold/internal/pkg/token"
	"github.com/mellonx/local/gin-tdd-scaffold/internal/repository"
)

// Business errors returned by AuthService. Handlers map these to HTTP statuses.
var (
	ErrValidation        = errors.New("invalid input")
	ErrUserAlreadyExists = errors.New("username or email already registered")
	ErrInvalidCredential = errors.New("invalid username or password")
)

// RegisterInput carries the fields needed to create an account.
type RegisterInput struct {
	Username string
	Email    string
	Password string
}

// LoginInput carries login credentials.
type LoginInput struct {
	Username string
	Password string
}

// AuthResult is returned on successful register/login.
type AuthResult struct {
	User  *model.User
	Token string
}

// AuthService implements registration and login.
type AuthService struct {
	users    repository.UserRepository
	cache    cache.Cache
	tokens   *token.Manager
	cacheTTL time.Duration
}

// NewAuthService wires the service with its dependencies.
func NewAuthService(users repository.UserRepository, c cache.Cache, tokens *token.Manager) *AuthService {
	return &AuthService{
		users:    users,
		cache:    c,
		tokens:   tokens,
		cacheTTL: 30 * time.Minute,
	}
}

// Register validates input, ensures uniqueness, hashes the password, persists
// the user, and returns a freshly issued token.
func (s *AuthService) Register(ctx context.Context, in RegisterInput) (*AuthResult, error) {
	in.Username = strings.TrimSpace(in.Username)
	in.Email = strings.TrimSpace(in.Email)

	if in.Username == "" || in.Email == "" || len(in.Password) < 6 {
		return nil, ErrValidation
	}
	if !strings.Contains(in.Email, "@") {
		return nil, ErrValidation
	}

	exists, err := s.users.ExistsByUsernameOrEmail(ctx, in.Username, in.Email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrUserAlreadyExists
	}

	hashed, err := hash.Hash(in.Password)
	if err != nil {
		return nil, err
	}

	u := &model.User{Username: in.Username, Email: in.Email, Password: hashed}
	if err := s.users.Create(ctx, u); err != nil {
		return nil, err
	}

	return s.issue(ctx, u)
}

// Login verifies credentials and returns a token on success.
func (s *AuthService) Login(ctx context.Context, in LoginInput) (*AuthResult, error) {
	in.Username = strings.TrimSpace(in.Username)
	if in.Username == "" || in.Password == "" {
		return nil, ErrValidation
	}

	u, err := s.users.FindByUsername(ctx, in.Username)
	if errors.Is(err, repository.ErrUserNotFound) {
		return nil, ErrInvalidCredential
	}
	if err != nil {
		return nil, err
	}

	if !hash.Check(in.Password, u.Password) {
		return nil, ErrInvalidCredential
	}

	return s.issue(ctx, u)
}

// issue generates a token and best-effort caches the session. Cache failures
// must not fail the request, so the error is intentionally ignored.
func (s *AuthService) issue(ctx context.Context, u *model.User) (*AuthResult, error) {
	tok, err := s.tokens.Generate(u.ID, u.Username)
	if err != nil {
		return nil, err
	}
	_ = s.cache.Set(ctx, sessionKey(u.ID), tok, s.cacheTTL)
	return &AuthResult{User: u, Token: tok}, nil
}

func sessionKey(id uint) string {
	return "session:user:" + strconv.FormatUint(uint64(id), 10)
}
