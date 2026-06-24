package domain_test

import (
	"testing"
	"time"

	"github.com/carvalhosauro/goingcrypt/internal/domain"
	"github.com/stretchr/testify/assert"
)

func TestUser_DeleteLifecycle(t *testing.T) {
	u := &domain.User{}
	assert.False(t, u.IsDeleted())
	u.Delete()
	assert.True(t, u.IsDeleted())
	assert.NotNil(t, u.DeletedAt)
	u.UnDelete()
	assert.False(t, u.IsDeleted())
	assert.Nil(t, u.DeletedAt)
}

func TestRefreshToken_IsValid(t *testing.T) {
	future := time.Now().Add(time.Hour)
	past := time.Now().Add(-time.Hour)
	assert.True(t, (&domain.RefreshToken{ExpiresAt: future}).IsValid())
	assert.False(t, (&domain.RefreshToken{ExpiresAt: past}).IsValid(), "expired")
	assert.False(t, (&domain.RefreshToken{ExpiresAt: future, RevokedAt: &past}).IsValid(), "revoked")
}

func TestRefreshToken_Revoke(t *testing.T) {
	rt := &domain.RefreshToken{ExpiresAt: time.Now().Add(time.Hour)}
	assert.True(t, rt.IsValid())
	rt.Revoke()
	assert.NotNil(t, rt.RevokedAt)
	assert.False(t, rt.IsValid())
}
