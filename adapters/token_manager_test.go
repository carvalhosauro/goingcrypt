package adapters_test

import (
	"context"
	"testing"

	"github.com/carvalhosauro/goingcrypt/adapters"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJWTTokenManager_RoundTrip(t *testing.T) {
	tm := adapters.NewJWTTokenManager([]byte("test-secret"), "goingcrypt")
	ctx := context.Background()
	userID := uuid.New()

	token, err := tm.GenerateAccessToken(ctx, userID)
	require.NoError(t, err)

	got, err := tm.ValidateAccessToken(ctx, token)
	require.NoError(t, err)
	assert.Equal(t, userID, got)
}

func TestJWTTokenManager_RejectsGarbage(t *testing.T) {
	tm := adapters.NewJWTTokenManager([]byte("test-secret"), "goingcrypt")
	_, err := tm.ValidateAccessToken(context.Background(), "garbage.token.value")
	assert.Error(t, err)
}

func TestJWTTokenManager_RejectsWrongSecret(t *testing.T) {
	ctx := context.Background()
	signer := adapters.NewJWTTokenManager([]byte("secret-a"), "goingcrypt")
	verifier := adapters.NewJWTTokenManager([]byte("secret-b"), "goingcrypt")
	token, _ := signer.GenerateAccessToken(ctx, uuid.New())
	_, err := verifier.ValidateAccessToken(ctx, token)
	assert.Error(t, err)
}

func TestJWTTokenManager_RejectsWrongIssuer(t *testing.T) {
	ctx := context.Background()
	signer := adapters.NewJWTTokenManager([]byte("secret"), "evil")
	verifier := adapters.NewJWTTokenManager([]byte("secret"), "goingcrypt")
	token, _ := signer.GenerateAccessToken(ctx, uuid.New())
	_, err := verifier.ValidateAccessToken(ctx, token)
	assert.Error(t, err)
}

func TestJWTTokenManager_RejectsNonHMACAlg(t *testing.T) {
	// A token with alg "none" must be rejected by the signing-method guard.
	claims := jwt.RegisteredClaims{Subject: uuid.New().String(), Issuer: "goingcrypt"}
	tok := jwt.NewWithClaims(jwt.SigningMethodNone, claims)
	signed, err := tok.SignedString(jwt.UnsafeAllowNoneSignatureType)
	require.NoError(t, err)

	tm := adapters.NewJWTTokenManager([]byte("secret"), "goingcrypt")
	_, err = tm.ValidateAccessToken(context.Background(), signed)
	assert.Error(t, err)
}
