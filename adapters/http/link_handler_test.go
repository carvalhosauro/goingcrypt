package http_test

import (
	"bytes"
	"net/http/httptest"
	"testing"

	adapthttp "github.com/carvalhosauro/goingcrypt/adapters/http"
	"github.com/carvalhosauro/goingcrypt/internal/domain"
	"github.com/carvalhosauro/goingcrypt/internal/ports/services"
	"github.com/carvalhosauro/goingcrypt/internal/ports/services/mocks"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func linkRouter(svc services.LinkService) *chi.Mux {
	r := chi.NewRouter()
	r.Route("/api/v1/links", adapthttp.NewLinkHandler(svc).RegisterRoutes)
	return r
}

// --- Create ---

func TestCreate_HappyPath(t *testing.T) {
	svc := &mocks.LinkService{}
	svc.On("CreateLink", mock.Anything, mock.AnythingOfType("services.CreateLinkInput")).
		Return(services.CreateLinkOutput{Slug: "abc123"}, nil)

	req := httptest.NewRequest("POST", "/api/v1/links/",
		bytes.NewBufferString(`{"key":"mykey","ciphered_text":"cipherdata"}`))
	rec := httptest.NewRecorder()
	linkRouter(svc).ServeHTTP(rec, req)

	assert.Equal(t, 201, rec.Code)
	assert.Contains(t, rec.Body.String(), `"slug":"abc123"`)
	svc.AssertExpectations(t)
}

func TestCreate_InvalidBody(t *testing.T) {
	svc := &mocks.LinkService{}
	req := httptest.NewRequest("POST", "/api/v1/links/", bytes.NewBufferString(`{bad`))
	rec := httptest.NewRecorder()
	linkRouter(svc).ServeHTTP(rec, req)
	assert.Equal(t, 400, rec.Code)
}

func TestCreate_ValidationError_MissingKey(t *testing.T) {
	svc := &mocks.LinkService{}
	req := httptest.NewRequest("POST", "/api/v1/links/",
		bytes.NewBufferString(`{"ciphered_text":"cipherdata"}`))
	rec := httptest.NewRecorder()
	linkRouter(svc).ServeHTTP(rec, req)
	assert.Equal(t, 400, rec.Code)
	assert.Contains(t, rec.Body.String(), "errors")
}

func TestCreate_ValidationError_MissingCipheredText(t *testing.T) {
	svc := &mocks.LinkService{}
	req := httptest.NewRequest("POST", "/api/v1/links/",
		bytes.NewBufferString(`{"key":"mykey"}`))
	rec := httptest.NewRecorder()
	linkRouter(svc).ServeHTTP(rec, req)
	assert.Equal(t, 400, rec.Code)
	assert.Contains(t, rec.Body.String(), "errors")
}

func TestCreate_InvalidExpiresIn(t *testing.T) {
	svc := &mocks.LinkService{}
	req := httptest.NewRequest("POST", "/api/v1/links/",
		bytes.NewBufferString(`{"key":"mykey","ciphered_text":"cipherdata","expires_in":"banana"}`))
	rec := httptest.NewRecorder()
	linkRouter(svc).ServeHTTP(rec, req)
	assert.Equal(t, 400, rec.Code)
}

func TestCreate_ServiceError(t *testing.T) {
	svc := &mocks.LinkService{}
	svc.On("CreateLink", mock.Anything, mock.Anything).
		Return(services.CreateLinkOutput{}, assert.AnError)

	req := httptest.NewRequest("POST", "/api/v1/links/",
		bytes.NewBufferString(`{"key":"mykey","ciphered_text":"cipherdata"}`))
	rec := httptest.NewRecorder()
	linkRouter(svc).ServeHTTP(rec, req)

	assert.Equal(t, 500, rec.Code)
	svc.AssertExpectations(t)
}

// --- Access ---

func TestAccess_HappyPath(t *testing.T) {
	svc := &mocks.LinkService{}
	svc.On("AccessLink", mock.Anything, mock.AnythingOfType("services.AccessLinkInput")).
		Return(services.AccessLinkOutput{CipheredText: "secret"}, nil)

	req := httptest.NewRequest("GET", "/api/v1/links/myslug",
		bytes.NewBufferString(`{"key":"mykey"}`))
	rec := httptest.NewRecorder()
	linkRouter(svc).ServeHTTP(rec, req)

	assert.Equal(t, 200, rec.Code)
	assert.Contains(t, rec.Body.String(), `"ciphered_text":"secret"`)
	svc.AssertExpectations(t)
}

func TestAccess_InvalidBody(t *testing.T) {
	svc := &mocks.LinkService{}
	req := httptest.NewRequest("GET", "/api/v1/links/myslug", bytes.NewBufferString(`{bad`))
	rec := httptest.NewRecorder()
	linkRouter(svc).ServeHTTP(rec, req)
	assert.Equal(t, 400, rec.Code)
}

func TestAccess_ValidationError_MissingKey(t *testing.T) {
	svc := &mocks.LinkService{}
	req := httptest.NewRequest("GET", "/api/v1/links/myslug",
		bytes.NewBufferString(`{}`))
	rec := httptest.NewRecorder()
	linkRouter(svc).ServeHTTP(rec, req)
	assert.Equal(t, 400, rec.Code)
	assert.Contains(t, rec.Body.String(), "errors")
}

func TestAccess_NotFound(t *testing.T) {
	svc := &mocks.LinkService{}
	svc.On("AccessLink", mock.Anything, mock.Anything).
		Return(services.AccessLinkOutput{}, domain.ErrLinkNotFound)

	req := httptest.NewRequest("GET", "/api/v1/links/missing",
		bytes.NewBufferString(`{"key":"mykey"}`))
	rec := httptest.NewRecorder()
	linkRouter(svc).ServeHTTP(rec, req)

	assert.Equal(t, 404, rec.Code)
	svc.AssertExpectations(t)
}

func TestAccess_ServiceError(t *testing.T) {
	svc := &mocks.LinkService{}
	svc.On("AccessLink", mock.Anything, mock.Anything).
		Return(services.AccessLinkOutput{}, assert.AnError)

	req := httptest.NewRequest("GET", "/api/v1/links/myslug",
		bytes.NewBufferString(`{"key":"mykey"}`))
	rec := httptest.NewRecorder()
	linkRouter(svc).ServeHTTP(rec, req)

	assert.Equal(t, 500, rec.Code)
	svc.AssertExpectations(t)
}
