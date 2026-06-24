package adapters_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/carvalhosauro/goingcrypt/adapters"
	"github.com/pquerna/otp/totp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTOTPAdapter_GenerateAndValidate(t *testing.T) {
	a := adapters.NewTOTPAdapter()
	ctx := context.Background()

	secret, err := a.GenerateSecret(ctx)
	require.NoError(t, err)
	assert.NotEmpty(t, secret)

	code, err := totp.GenerateCode(secret, time.Now())
	require.NoError(t, err)
	assert.True(t, a.Validate(ctx, secret, code))
	assert.False(t, a.Validate(ctx, secret, "000000"))
}

func TestTOTPAdapter_ProvisioningURI(t *testing.T) {
	a := adapters.NewTOTPAdapter()
	ctx := context.Background()
	secret, _ := a.GenerateSecret(ctx)
	uri := a.GenerateProvisioningURI(ctx, secret, "alice", "goingcrypt")
	assert.True(t, strings.HasPrefix(uri, "otpauth://totp/"))
	assert.Contains(t, uri, "issuer=goingcrypt")
}
