package service

import (
	"testing"
	"time"

	"github.com/mellonx/local/internal/model"
	"github.com/mellonx/local/pkg/jwt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// stubUserRepo is an in-memory UserRepository for testing the service in
// isolation from a real database.
type stubUserRepo struct {
	users  map[string]*model.User
	nextID uint
}

func newStubRepo() *stubUserRepo {
	return &stubUserRepo{users: make(map[string]*model.User), nextID: 1}
}

func (s *stubUserRepo) FindByUsername(username string) (*model.User, error) {
	u, ok := s.users[username]
	if !ok {
		return nil, ErrUserNotFound
	}
	return u, nil
}

func (s *stubUserRepo) Create(u *model.User) error {
	if _, ok := s.users[u.Username]; ok {
		return ErrUserExists
	}
	u.ID = s.nextID
	s.nextID++
	s.users[u.Username] = u
	return nil
}

func newTestService() *AuthService {
	repo := newStubRepo()
	mgr := jwt.NewManager("test-secret", time.Hour)
	return NewAuthService(repo, mgr)
}

func TestRegister_ThenLogin_ReturnsJWT(t *testing.T) {
	svc := newTestService()

	err := svc.Register("alice", "s3cret")
	require.NoError(t, err)

	token, err := svc.Login("alice", "s3cret")

	require.NoError(t, err)
	assert.NotEmpty(t, token)

	// The returned token must be a valid, parseable JWT carrying the user identity.
	mgr := jwt.NewManager("test-secret", time.Hour)
	claims, err := mgr.Parse(token)
	require.NoError(t, err)
	assert.Equal(t, "alice", claims.Username)
	assert.NotZero(t, claims.UserID)
	assert.True(t, claims.ExpiresAt.Time.After(time.Now()))
}

func TestLogin_WrongPassword_Fails(t *testing.T) {
	svc := newTestService()
	require.NoError(t, svc.Register("bob", "correct"))

	_, err := svc.Login("bob", "wrong")

	assert.ErrorIs(t, err, ErrInvalidCredentials)
}

func TestLogin_UnknownUser_Fails(t *testing.T) {
	svc := newTestService()

	_, err := svc.Login("ghost", "whatever")

	assert.ErrorIs(t, err, ErrInvalidCredentials)
}

func TestRegister_DuplicateUsername_Fails(t *testing.T) {
	svc := newTestService()
	require.NoError(t, svc.Register("carol", "pw"))

	err := svc.Register("carol", "pw2")

	assert.ErrorIs(t, err, ErrUserExists)
}

func TestRegister_StoresHashedPassword(t *testing.T) {
	repo := newStubRepo()
	svc := NewAuthService(repo, jwt.NewManager("test-secret", time.Hour))

	require.NoError(t, svc.Register("dave", "plaintext"))

	stored, err := repo.FindByUsername("dave")
	require.NoError(t, err)
	assert.NotEqual(t, "plaintext", stored.Password, "password must be hashed at rest")
}
