package adapters_test

import (
	"context"
	"strings"
	"testing"

	"github.com/carvalhosauro/goingcrypt/adapters"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestArgon2idHasher_HashVerifyRoundTrip(t *testing.T) {
	h := adapters.NewArgon2idHasher()
	ctx := context.Background()

	encoded, err := h.Hash(ctx, "correct horse")
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(encoded, "$argon2id$v="))

	ok, err := h.Verify(ctx, "correct horse", encoded)
	require.NoError(t, err)
	assert.True(t, ok)

	ok, err = h.Verify(ctx, "wrong", encoded)
	require.NoError(t, err)
	assert.False(t, ok)
}

func TestArgon2idHasher_VerifyMalformed(t *testing.T) {
	h := adapters.NewArgon2idHasher()
	_, err := h.Verify(context.Background(), "x", "not-a-valid-hash")
	assert.Error(t, err)
}

func TestArgon2idHasher_HashIsSalted(t *testing.T) {
	h := adapters.NewArgon2idHasher()
	a, _ := h.Hash(context.Background(), "same")
	b, _ := h.Hash(context.Background(), "same")
	assert.NotEqual(t, a, b, "random salt → different encodings")
}
