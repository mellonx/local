package jwt

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testSecret = "test-secret-key"

func newTestManager() *Manager {
	return NewManager(testSecret, time.Hour)
}

func TestGenerate_ReturnsSignedToken(t *testing.T) {
	m := newTestManager()

	token, err := m.Generate(42, "alice")

	require.NoError(t, err)
	assert.NotEmpty(t, token)
	// A JWT has three dot-separated segments: header.payload.signature.
	parts := len(splitDots(token))
	assert.Equal(t, 3, parts, "token should have 3 segments")
}

func TestParse_ValidToken_ReturnsClaims(t *testing.T) {
	m := newTestManager()

	token, err := m.Generate(7, "bob")
	require.NoError(t, err)

	claims, err := m.Parse(token)

	require.NoError(t, err)
	assert.Equal(t, uint(7), claims.UserID)
	assert.Equal(t, "bob", claims.Username)
	// Expiration is carried on the token.
	assert.True(t, claims.ExpiresAt.Time.After(time.Now()))
}

func TestParse_ExpiredToken_Fails(t *testing.T) {
	// Negative TTL yields an already-expired token.
	m := NewManager(testSecret, -time.Minute)

	token, err := m.Generate(1, "carol")
	require.NoError(t, err)

	_, err = m.Parse(token)

	assert.ErrorIs(t, err, ErrExpiredToken)
}

func TestParse_WrongSecret_Fails(t *testing.T) {
	signer := NewManager(testSecret, time.Hour)
	verifier := NewManager("a-different-secret", time.Hour)

	token, err := signer.Generate(1, "dave")
	require.NoError(t, err)

	_, err = verifier.Parse(token)

	assert.ErrorIs(t, err, ErrInvalidToken)
}

func TestParse_MalformedToken_Fails(t *testing.T) {
	m := newTestManager()

	_, err := m.Parse("not-a-real-jwt")

	assert.ErrorIs(t, err, ErrInvalidToken)
}

func TestParse_TamperedToken_Fails(t *testing.T) {
	m := newTestManager()

	token, err := m.Generate(1, "erin")
	require.NoError(t, err)

	// Flip the last character of the signature.
	tampered := token[:len(token)-1]
	if token[len(token)-1] == 'a' {
		tampered += "b"
	} else {
		tampered += "a"
	}

	_, err = m.Parse(tampered)

	assert.ErrorIs(t, err, ErrInvalidToken)
}

func splitDots(s string) []string {
	var parts []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '.' {
			parts = append(parts, s[start:i])
			start = i + 1
		}
	}
	parts = append(parts, s[start:])
	return parts
}
