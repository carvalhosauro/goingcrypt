package http

import (
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExtractIP(t *testing.T) {
	t.Run("from RemoteAddr host:port", func(t *testing.T) {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = "203.0.113.5:54321"
		assert.Equal(t, "203.0.113.5", extractIP(r))
	})
	t.Run("XFF fallback when RemoteAddr has no port", func(t *testing.T) {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = "bad"
		r.Header.Set("X-Forwarded-For", "198.51.100.7, 10.0.0.1")
		assert.Equal(t, "198.51.100.7", extractIP(r))
	})
	t.Run("X-Real-IP fallback", func(t *testing.T) {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = "bad"
		r.Header.Set("X-Real-IP", "192.0.2.9")
		assert.Equal(t, "192.0.2.9", extractIP(r))
	})
	t.Run("falls back to RemoteAddr when no headers", func(t *testing.T) {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = "bare-addr"
		assert.Equal(t, "bare-addr", extractIP(r))
	})
}

type sample struct {
	Name string `json:"name" validate:"required"`
}

func TestValidateStruct(t *testing.T) {
	assert.Nil(t, validateStruct(&sample{Name: "ok"}))
	errs := validateStruct(&sample{})
	assert.Contains(t, errs, "name")
}
