package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/mellonx/local/internal/model"
	"github.com/mellonx/local/internal/service"
	"github.com/mellonx/local/pkg/jwt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubRepo struct {
	users  map[string]*model.User
	nextID uint
}

func (s *stubRepo) FindByUsername(username string) (*model.User, error) {
	u, ok := s.users[username]
	if !ok {
		return nil, service.ErrUserNotFound
	}
	return u, nil
}

func (s *stubRepo) Create(u *model.User) error {
	if _, ok := s.users[u.Username]; ok {
		return service.ErrUserExists
	}
	u.ID = s.nextID
	s.nextID++
	s.users[u.Username] = u
	return nil
}

func setupRouter() (*gin.Engine, *jwt.Manager) {
	gin.SetMode(gin.TestMode)
	repo := &stubRepo{users: make(map[string]*model.User), nextID: 1}
	mgr := jwt.NewManager("test-secret", time.Hour)
	svc := service.NewAuthService(repo, mgr)
	h := NewAuthHandler(svc)

	r := gin.New()
	r.POST("/register", h.Register)
	r.POST("/login", h.Login)
	return r, mgr
}

func doJSON(r *gin.Engine, method, path string, body any) *httptest.ResponseRecorder {
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(method, path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestLoginEndpoint_ReturnsJWT(t *testing.T) {
	r, mgr := setupRouter()

	regResp := doJSON(r, http.MethodPost, "/register", gin.H{"username": "alice", "password": "pw123"})
	require.Equal(t, http.StatusCreated, regResp.Code)

	loginResp := doJSON(r, http.MethodPost, "/login", gin.H{"username": "alice", "password": "pw123"})
	require.Equal(t, http.StatusOK, loginResp.Code)

	var out map[string]string
	require.NoError(t, json.Unmarshal(loginResp.Body.Bytes(), &out))

	token := out["token"]
	require.NotEmpty(t, token, "login response must carry a token")

	// The token must be a valid JWT with the user identity and an expiration.
	claims, err := mgr.Parse(token)
	require.NoError(t, err)
	assert.Equal(t, "alice", claims.Username)
	assert.NotZero(t, claims.UserID)
	assert.True(t, claims.ExpiresAt.Time.After(time.Now()))
}

func TestLoginEndpoint_WrongPassword_Returns401(t *testing.T) {
	r, _ := setupRouter()
	doJSON(r, http.MethodPost, "/register", gin.H{"username": "bob", "password": "right"})

	resp := doJSON(r, http.MethodPost, "/login", gin.H{"username": "bob", "password": "wrong"})

	assert.Equal(t, http.StatusUnauthorized, resp.Code)
}

func TestLoginEndpoint_BadRequest_Returns400(t *testing.T) {
	r, _ := setupRouter()

	resp := doJSON(r, http.MethodPost, "/login", gin.H{"username": ""})

	assert.Equal(t, http.StatusBadRequest, resp.Code)
}
