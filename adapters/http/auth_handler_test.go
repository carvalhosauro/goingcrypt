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
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func authRouter(svc services.AuthService) *chi.Mux {
	r := chi.NewRouter()
	r.Route("/api/v1/auth", adapthttp.NewAuthHandler(svc).RegisterRoutes)
	return r
}

// --- SignUp ---

func TestSignUp_HappyPath(t *testing.T) {
	svc := &mocks.AuthService{}
	svc.On("SignUp", mock.Anything, mock.AnythingOfType("services.SignUpInput")).
		Return(services.SignUpOutput{UserID: uuid.New(), AccessToken: "at", RefreshToken: "rt"}, nil)

	req := httptest.NewRequest("POST", "/api/v1/auth/signup",
		bytes.NewBufferString(`{"username":"alice","password":"password123"}`))
	rec := httptest.NewRecorder()
	authRouter(svc).ServeHTTP(rec, req)

	assert.Equal(t, 201, rec.Code)
	assert.Contains(t, rec.Body.String(), `"access_token":"at"`)
	assert.Contains(t, rec.Body.String(), `"refresh_token":"rt"`)
	svc.AssertExpectations(t)
}

func TestSignUp_InvalidBody(t *testing.T) {
	svc := &mocks.AuthService{}
	req := httptest.NewRequest("POST", "/api/v1/auth/signup", bytes.NewBufferString(`{bad`))
	rec := httptest.NewRecorder()
	authRouter(svc).ServeHTTP(rec, req)
	assert.Equal(t, 400, rec.Code)
}

func TestSignUp_ValidationError_MissingUsername(t *testing.T) {
	svc := &mocks.AuthService{}
	req := httptest.NewRequest("POST", "/api/v1/auth/signup",
		bytes.NewBufferString(`{"password":"password123"}`))
	rec := httptest.NewRecorder()
	authRouter(svc).ServeHTTP(rec, req)
	assert.Equal(t, 400, rec.Code)
	assert.Contains(t, rec.Body.String(), "errors")
}

func TestSignUp_UsernameTaken(t *testing.T) {
	svc := &mocks.AuthService{}
	svc.On("SignUp", mock.Anything, mock.Anything).
		Return(services.SignUpOutput{}, domain.ErrUsernameTaken)
	req := httptest.NewRequest("POST", "/api/v1/auth/signup",
		bytes.NewBufferString(`{"username":"alice","password":"password123"}`))
	rec := httptest.NewRecorder()
	authRouter(svc).ServeHTTP(rec, req)
	assert.Equal(t, 409, rec.Code)
	svc.AssertExpectations(t)
}

func TestSignUp_ServiceError(t *testing.T) {
	svc := &mocks.AuthService{}
	svc.On("SignUp", mock.Anything, mock.Anything).
		Return(services.SignUpOutput{}, assert.AnError)
	req := httptest.NewRequest("POST", "/api/v1/auth/signup",
		bytes.NewBufferString(`{"username":"alice","password":"password123"}`))
	rec := httptest.NewRecorder()
	authRouter(svc).ServeHTTP(rec, req)
	assert.Equal(t, 500, rec.Code)
	svc.AssertExpectations(t)
}

// --- Login ---

func TestLogin_HappyPath_NoMFA(t *testing.T) {
	svc := &mocks.AuthService{}
	svc.On("Login", mock.Anything, mock.AnythingOfType("services.LoginInput")).
		Return(services.LoginOutput{AccessToken: "at", RefreshToken: "rt"}, nil)

	req := httptest.NewRequest("POST", "/api/v1/auth/login",
		bytes.NewBufferString(`{"username":"alice","password":"password123"}`))
	rec := httptest.NewRecorder()
	authRouter(svc).ServeHTTP(rec, req)

	assert.Equal(t, 200, rec.Code)
	assert.Contains(t, rec.Body.String(), `"access_token":"at"`)
	svc.AssertExpectations(t)
}

func TestLogin_MFARequired(t *testing.T) {
	svc := &mocks.AuthService{}
	svc.On("Login", mock.Anything, mock.AnythingOfType("services.LoginInput")).
		Return(services.LoginOutput{MFARequired: true, UserID: uuid.New()}, nil)

	req := httptest.NewRequest("POST", "/api/v1/auth/login",
		bytes.NewBufferString(`{"username":"alice","password":"password123"}`))
	rec := httptest.NewRecorder()
	authRouter(svc).ServeHTTP(rec, req)

	assert.Equal(t, 200, rec.Code)
	assert.Contains(t, rec.Body.String(), `"mfa_required":true`)
	svc.AssertExpectations(t)
}

func TestLogin_WithMFACode_CallsLoginWithMFA(t *testing.T) {
	svc := &mocks.AuthService{}
	svc.On("LoginWithMFA", mock.Anything, mock.AnythingOfType("services.LoginWithMFAInput")).
		Return(services.LoginWithMFAOutput{AccessToken: "at2", RefreshToken: "rt2"}, nil)

	req := httptest.NewRequest("POST", "/api/v1/auth/login",
		bytes.NewBufferString(`{"username":"alice","password":"password123","mfa_code":"123456"}`))
	rec := httptest.NewRecorder()
	authRouter(svc).ServeHTTP(rec, req)

	assert.Equal(t, 200, rec.Code)
	assert.Contains(t, rec.Body.String(), `"access_token":"at2"`)
	svc.AssertExpectations(t)
}

func TestLogin_InvalidCredentials(t *testing.T) {
	svc := &mocks.AuthService{}
	svc.On("Login", mock.Anything, mock.Anything).
		Return(services.LoginOutput{}, domain.ErrInvalidCredentials)

	req := httptest.NewRequest("POST", "/api/v1/auth/login",
		bytes.NewBufferString(`{"username":"alice","password":"wrongpass"}`))
	rec := httptest.NewRecorder()
	authRouter(svc).ServeHTTP(rec, req)

	assert.Equal(t, 401, rec.Code)
	svc.AssertExpectations(t)
}

func TestLogin_InvalidBody(t *testing.T) {
	svc := &mocks.AuthService{}
	req := httptest.NewRequest("POST", "/api/v1/auth/login", bytes.NewBufferString(`{bad`))
	rec := httptest.NewRecorder()
	authRouter(svc).ServeHTTP(rec, req)
	assert.Equal(t, 400, rec.Code)
}

func TestLogin_ValidationError(t *testing.T) {
	svc := &mocks.AuthService{}
	req := httptest.NewRequest("POST", "/api/v1/auth/login",
		bytes.NewBufferString(`{"username":"alice"}`))
	rec := httptest.NewRecorder()
	authRouter(svc).ServeHTTP(rec, req)
	assert.Equal(t, 400, rec.Code)
	assert.Contains(t, rec.Body.String(), "errors")
}

func TestLogin_WithMFACode_InvalidMFA(t *testing.T) {
	svc := &mocks.AuthService{}
	svc.On("LoginWithMFA", mock.Anything, mock.Anything).
		Return(services.LoginWithMFAOutput{}, domain.ErrInvalidMFACode)

	req := httptest.NewRequest("POST", "/api/v1/auth/login",
		bytes.NewBufferString(`{"username":"alice","password":"password123","mfa_code":"000000"}`))
	rec := httptest.NewRecorder()
	authRouter(svc).ServeHTTP(rec, req)

	assert.Equal(t, 401, rec.Code)
	svc.AssertExpectations(t)
}

func TestLogin_MFANotEnabled(t *testing.T) {
	svc := &mocks.AuthService{}
	svc.On("LoginWithMFA", mock.Anything, mock.Anything).
		Return(services.LoginWithMFAOutput{}, domain.ErrMFANotEnabled)

	req := httptest.NewRequest("POST", "/api/v1/auth/login",
		bytes.NewBufferString(`{"username":"alice","password":"password123","mfa_code":"123456"}`))
	rec := httptest.NewRecorder()
	authRouter(svc).ServeHTTP(rec, req)

	assert.Equal(t, 400, rec.Code)
	svc.AssertExpectations(t)
}

func TestLogin_ServiceError(t *testing.T) {
	svc := &mocks.AuthService{}
	svc.On("Login", mock.Anything, mock.Anything).
		Return(services.LoginOutput{}, assert.AnError)

	req := httptest.NewRequest("POST", "/api/v1/auth/login",
		bytes.NewBufferString(`{"username":"alice","password":"password123"}`))
	rec := httptest.NewRecorder()
	authRouter(svc).ServeHTTP(rec, req)

	assert.Equal(t, 500, rec.Code)
	svc.AssertExpectations(t)
}

// --- Recovery (501) ---

func TestRecovery_NotImplemented(t *testing.T) {
	svc := &mocks.AuthService{}
	req := httptest.NewRequest("POST", "/api/v1/auth/recovery", nil)
	rec := httptest.NewRecorder()
	authRouter(svc).ServeHTTP(rec, req)
	assert.Equal(t, 501, rec.Code)
}

func TestRecoveryConfirm_NotImplemented(t *testing.T) {
	svc := &mocks.AuthService{}
	req := httptest.NewRequest("POST", "/api/v1/auth/recovery/confirm", nil)
	rec := httptest.NewRecorder()
	authRouter(svc).ServeHTTP(rec, req)
	assert.Equal(t, 501, rec.Code)
}
