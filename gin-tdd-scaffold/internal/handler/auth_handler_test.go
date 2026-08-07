package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/mellonx/local/gin-tdd-scaffold/internal/app"
	"github.com/mellonx/local/gin-tdd-scaffold/internal/cache"
	"github.com/mellonx/local/gin-tdd-scaffold/internal/pkg/token"
	"github.com/mellonx/local/gin-tdd-scaffold/internal/repository"
	"github.com/mellonx/local/gin-tdd-scaffold/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newTestRouter builds a router backed entirely by in-memory fakes so the HTTP
// layer can be exercised end-to-end without external services.
func newTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	tokens := token.NewManager("test-secret", time.Hour)
	svc := service.NewAuthService(
		repository.NewMemoryUserRepository(),
		cache.NewMemoryCache(),
		tokens,
	)
	return app.SetupRouter(svc, tokens)
}

func doJSON(r *gin.Engine, method, path string, body interface{}) *httptest.ResponseRecorder {
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(method, path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestRegisterEndpoint(t *testing.T) {
	r := newTestRouter()

	t.Run("valid registration returns 201 with token", func(t *testing.T) {
		w := doJSON(r, http.MethodPost, "/api/v1/auth/register", gin.H{
			"username": "alice",
			"email":    "alice@example.com",
			"password": "secret123",
		})
		require.Equal(t, http.StatusCreated, w.Code)

		var resp struct {
			Data struct {
				Token    string `json:"token"`
				Username string `json:"username"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, "alice", resp.Data.Username)
		assert.NotEmpty(t, resp.Data.Token)
	})

	t.Run("duplicate registration returns 409", func(t *testing.T) {
		body := gin.H{"username": "bob", "email": "bob@example.com", "password": "secret123"}
		doJSON(r, http.MethodPost, "/api/v1/auth/register", body)
		w := doJSON(r, http.MethodPost, "/api/v1/auth/register", body)
		assert.Equal(t, http.StatusConflict, w.Code)
	})

	t.Run("invalid payload returns 400", func(t *testing.T) {
		w := doJSON(r, http.MethodPost, "/api/v1/auth/register", gin.H{
			"username": "x", "email": "bad", "password": "123",
		})
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestLoginEndpoint(t *testing.T) {
	r := newTestRouter()
	doJSON(r, http.MethodPost, "/api/v1/auth/register", gin.H{
		"username": "carol", "email": "carol@example.com", "password": "secret123",
	})

	t.Run("correct credentials return 200", func(t *testing.T) {
		w := doJSON(r, http.MethodPost, "/api/v1/auth/login", gin.H{
			"username": "carol", "password": "secret123",
		})
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("wrong password returns 401", func(t *testing.T) {
		w := doJSON(r, http.MethodPost, "/api/v1/auth/login", gin.H{
			"username": "carol", "password": "wrongpass",
		})
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

func TestProtectedRoute(t *testing.T) {
	r := newTestRouter()
	w := doJSON(r, http.MethodPost, "/api/v1/auth/register", gin.H{
		"username": "dave", "email": "dave@example.com", "password": "secret123",
	})
	var resp struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))

	t.Run("valid token grants access", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
		req.Header.Set("Authorization", "Bearer "+resp.Data.Token)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("missing token is rejected", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})
}
