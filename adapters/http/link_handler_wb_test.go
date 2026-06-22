package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/carvalhosauro/goingcrypt/internal/domain"
	"github.com/carvalhosauro/goingcrypt/internal/ports/services"
	"github.com/carvalhosauro/goingcrypt/internal/ports/services/mocks"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestDelete_Unauthorized(t *testing.T) {
	h := NewLinkHandler(&mocks.LinkService{})
	r := chi.NewRouter()
	r.Route("/api/v1/links", h.RegisterRoutes)
	req := httptest.NewRequest("DELETE", "/api/v1/links/abc", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	assert.Equal(t, 401, rec.Code)
}

func TestDelete_HappyPath(t *testing.T) {
	svc := &mocks.LinkService{}
	svc.On("DeleteLink", mock.Anything, mock.AnythingOfType("services.DeleteLinkInput")).Return(nil)
	h := NewLinkHandler(svc)

	r := chi.NewRouter()
	uid := uuid.New()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			next.ServeHTTP(w, req.WithContext(context.WithValue(req.Context(), userIDKey, uid)))
		})
	})
	r.Route("/api/v1/links", h.RegisterRoutes)

	req := httptest.NewRequest("DELETE", "/api/v1/links/abc", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	assert.Equal(t, 204, rec.Code)
	svc.AssertExpectations(t)
	_ = services.DeleteLinkInput{} // ensure import used
}

func TestDelete_NotFound(t *testing.T) {
	svc := &mocks.LinkService{}
	svc.On("DeleteLink", mock.Anything, mock.Anything).Return(domain.ErrLinkNotFound)
	h := NewLinkHandler(svc)

	r := chi.NewRouter()
	uid := uuid.New()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			next.ServeHTTP(w, req.WithContext(context.WithValue(req.Context(), userIDKey, uid)))
		})
	})
	r.Route("/api/v1/links", h.RegisterRoutes)

	req := httptest.NewRequest("DELETE", "/api/v1/links/missing", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	assert.Equal(t, 404, rec.Code)
	svc.AssertExpectations(t)
}

func TestDelete_ServiceError(t *testing.T) {
	svc := &mocks.LinkService{}
	svc.On("DeleteLink", mock.Anything, mock.Anything).Return(assert.AnError)
	h := NewLinkHandler(svc)

	r := chi.NewRouter()
	uid := uuid.New()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			next.ServeHTTP(w, req.WithContext(context.WithValue(req.Context(), userIDKey, uid)))
		})
	})
	r.Route("/api/v1/links", h.RegisterRoutes)

	req := httptest.NewRequest("DELETE", "/api/v1/links/abc", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	assert.Equal(t, 500, rec.Code)
	svc.AssertExpectations(t)
}
