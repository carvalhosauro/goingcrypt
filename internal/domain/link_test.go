package domain_test

import (
	"testing"
	"time"

	"github.com/carvalhosauro/goingcrypt/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func ptrTime(t time.Time) *time.Time { return &t }

func TestLink_IsExpired(t *testing.T) {
	past := time.Now().Add(-time.Hour)
	future := time.Now().Add(time.Hour)
	assert.False(t, (&domain.Link{ExpiresAt: nil}).IsExpired(), "nil never expires")
	assert.True(t, (&domain.Link{ExpiresAt: ptrTime(past)}).IsExpired())
	assert.False(t, (&domain.Link{ExpiresAt: ptrTime(future)}).IsExpired())
}

func TestLink_CanAccess(t *testing.T) {
	future := time.Now().Add(time.Hour)
	past := time.Now().Add(-time.Hour)
	assert.True(t, (&domain.Link{Status: domain.StatusWaiting, ExpiresAt: ptrTime(future)}).CanAccess())
	assert.True(t, (&domain.Link{Status: domain.StatusWaiting}).CanAccess(), "no expiry, waiting")
	assert.False(t, (&domain.Link{Status: domain.StatusOpened}).CanAccess())
	assert.False(t, (&domain.Link{Status: domain.StatusExpired}).CanAccess())
	assert.False(t, (&domain.Link{Status: domain.StatusWaiting, ExpiresAt: ptrTime(past)}).CanAccess(), "waiting but expired")
}

func TestLink_Open(t *testing.T) {
	t.Run("success returns text, clears it, marks opened", func(t *testing.T) {
		l := &domain.Link{Status: domain.StatusWaiting, CipheredText: "secret"}
		text, err := l.Open()
		require.NoError(t, err)
		assert.Equal(t, "secret", text)
		assert.Equal(t, domain.StatusOpened, l.Status)
		assert.Empty(t, l.CipheredText)
	})
	t.Run("already opened", func(t *testing.T) {
		_, err := (&domain.Link{Status: domain.StatusOpened}).Open()
		assert.ErrorIs(t, err, domain.ErrLinkAlreadyOpened)
	})
	t.Run("status expired", func(t *testing.T) {
		_, err := (&domain.Link{Status: domain.StatusExpired}).Open()
		assert.ErrorIs(t, err, domain.ErrLinkAlreadyExpired)
	})
	t.Run("waiting but past expiry", func(t *testing.T) {
		_, err := (&domain.Link{Status: domain.StatusWaiting, ExpiresAt: ptrTime(time.Now().Add(-time.Hour))}).Open()
		assert.ErrorIs(t, err, domain.ErrLinkAlreadyExpired)
	})
}

func TestLink_Invalidate(t *testing.T) {
	t.Run("opened cannot be invalidated", func(t *testing.T) {
		l := &domain.Link{Status: domain.StatusOpened}
		assert.ErrorIs(t, l.Invalidate(), domain.ErrLinkAlreadyOpened)
		assert.Equal(t, domain.StatusOpened, l.Status)
	})
	t.Run("waiting becomes expired", func(t *testing.T) {
		l := &domain.Link{Status: domain.StatusWaiting}
		require.NoError(t, l.Invalidate())
		assert.Equal(t, domain.StatusExpired, l.Status)
	})
}
