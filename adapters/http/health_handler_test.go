package http_test

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	adapthttp "github.com/carvalhosauro/goingcrypt/adapters/http"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHealthHandler(t *testing.T) {
	r := chi.NewRouter()
	r.Route("/health", adapthttp.NewHealthHandler().RegisterRoutes)

	req := httptest.NewRequest("GET", "/health/", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	require.Equal(t, 200, rec.Code)
	var body map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "ok", body["status"])
	assert.NotEmpty(t, body["go_version"])
	assert.NotEmpty(t, body["uptime"])
}
