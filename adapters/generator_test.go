package adapters_test

import (
	"context"
	"testing"

	"github.com/carvalhosauro/goingcrypt/adapters"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerator_GenerateUUID(t *testing.T) {
	g := adapters.NewGenerator()
	id, err := g.GenerateUUID(context.Background())
	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, id)
	assert.Equal(t, uuid.Version(7), id.Version())
}

func TestGenerator_GenerateSlug(t *testing.T) {
	g := adapters.NewGenerator()
	id := uuid.New()
	slug, err := g.GenerateSlug(context.Background(), id.String())
	require.NoError(t, err)
	assert.Len(t, slug, 22, "base64url no-pad of 16 bytes = 22 chars")

	_, err = g.GenerateSlug(context.Background(), "not-a-uuid")
	assert.Error(t, err)
}
