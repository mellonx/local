package service

import (
	"errors"

	"github.com/mellonx/local/internal/model"
	"github.com/mellonx/local/pkg/jwt"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrUserNotFound       = errors.New("user not found")
	ErrUserExists         = errors.New("user already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
)

// UserRepository abstracts user persistence.
type UserRepository interface {
	FindByUsername(username string) (*model.User, error)
	Create(user *model.User) error
}

// AuthService handles registration and login, issuing JWTs on successful login.
type AuthService struct {
	repo    UserRepository
	jwtMgr  *jwt.Manager
}

func NewAuthService(repo UserRepository, jwtMgr *jwt.Manager) *AuthService {
	return &AuthService{repo: repo, jwtMgr: jwtMgr}
}

// Register creates a new user with a hashed password.
func (s *AuthService) Register(username, password string) error {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user := &model.User{
		Username: username,
		Password: string(hashed),
	}

	return s.repo.Create(user)
}

// Login validates credentials and returns a signed JWT.
func (s *AuthService) Login(username, password string) (string, error) {
	user, err := s.repo.FindByUsername(username)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return "", ErrInvalidCredentials
		}
		return "", err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", ErrInvalidCredentials
	}

	return s.jwtMgr.Generate(user.ID, user.Username)
}
