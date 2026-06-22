package env_test

import (
	"testing"

	"github.com/carvalhosauro/goingcrypt/internal/env"
	"github.com/stretchr/testify/assert"
)

func TestGetString(t *testing.T) {
	t.Setenv("GC_S", "value")
	assert.Equal(t, "value", env.GetString("GC_S", "fb"))
	assert.Equal(t, "fb", env.GetString("GC_MISSING", "fb"))
}

func TestGetInt(t *testing.T) {
	t.Setenv("GC_I", "42")
	t.Setenv("GC_BAD", "notint")
	assert.Equal(t, 42, env.GetInt("GC_I", 7))
	assert.Equal(t, 7, env.GetInt("GC_BAD", 7), "non-numeric falls back")
	assert.Equal(t, 7, env.GetInt("GC_MISSING_I", 7))
}

func TestGetBool(t *testing.T) {
	t.Setenv("GC_B", "true")
	t.Setenv("GC_BB", "notbool")
	assert.True(t, env.GetBool("GC_B", false))
	assert.False(t, env.GetBool("GC_BB", false), "non-bool falls back")
	assert.True(t, env.GetBool("GC_MISSING_B", true))
}
