package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/carvalhosauro/goingcrypt/internal/core/mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestAuthMiddleware_InjectsUserID(t *testing.T) {
	uid := uuid.New()
	tm := &mocks.TokenManager{}
	tm.On("ValidateAccessToken", mock.Anything, "good").Return(uid, nil)

	var seen any
	h := AuthMiddleware(tm)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = r.Context().Value(userIDKey)
	}))
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Authorization", "Bearer good")
	h.ServeHTTP(httptest.NewRecorder(), req)
	assert.Equal(t, uid, seen)
	tm.AssertExpectations(t)
}

func TestAuthMiddleware_NoHeaderNoInjection(t *testing.T) {
	tm := &mocks.TokenManager{}
	var seen any = "untouched"
	h := AuthMiddleware(tm)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = r.Context().Value(userIDKey)
	}))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
	assert.Nil(t, seen)
	_ = context.Background()
}

func TestAuthMiddleware_InvalidToken_NoInjection(t *testing.T) {
	tm := &mocks.TokenManager{}
	tm.On("ValidateAccessToken", mock.Anything, "badtoken").Return(uuid.UUID{}, assert.AnError)

	var seen any = "untouched"
	h := AuthMiddleware(tm)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = r.Context().Value(userIDKey)
	}))
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Authorization", "Bearer badtoken")
	h.ServeHTTP(httptest.NewRecorder(), req)
	assert.Nil(t, seen)
	tm.AssertExpectations(t)
}

func TestAuthMiddleware_MalformedHeader_NoInjection(t *testing.T) {
	tm := &mocks.TokenManager{}
	var seen any = "untouched"
	h := AuthMiddleware(tm)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = r.Context().Value(userIDKey)
	}))
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Authorization", "Basic abc123")
	h.ServeHTTP(httptest.NewRecorder(), req)
	assert.Nil(t, seen)
}
