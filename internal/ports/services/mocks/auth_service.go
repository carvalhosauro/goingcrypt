package mocks

import (
	"context"

	"github.com/carvalhosauro/goingcrypt/internal/ports/services"
	"github.com/stretchr/testify/mock"
)

type AuthService struct {
	mock.Mock
}

func (m *AuthService) SignUp(ctx context.Context, in services.SignUpInput) (services.SignUpOutput, error) {
	args := m.Called(ctx, in)
	return args.Get(0).(services.SignUpOutput), args.Error(1)
}

func (m *AuthService) Login(ctx context.Context, in services.LoginInput) (services.LoginOutput, error) {
	args := m.Called(ctx, in)
	return args.Get(0).(services.LoginOutput), args.Error(1)
}

func (m *AuthService) LoginWithMFA(ctx context.Context, in services.LoginWithMFAInput) (services.LoginWithMFAOutput, error) {
	args := m.Called(ctx, in)
	return args.Get(0).(services.LoginWithMFAOutput), args.Error(1)
}

func (m *AuthService) RefreshTokens(ctx context.Context, in services.RefreshTokensInput) (services.RefreshTokensOutput, error) {
	args := m.Called(ctx, in)
	return args.Get(0).(services.RefreshTokensOutput), args.Error(1)
}

func (m *AuthService) Logout(ctx context.Context, in services.LogoutInput) error {
	return m.Called(ctx, in).Error(0)
}

func (m *AuthService) EnableMFA(ctx context.Context, in services.EnableMFAInput) (services.EnableMFAOutput, error) {
	args := m.Called(ctx, in)
	return args.Get(0).(services.EnableMFAOutput), args.Error(1)
}

func (m *AuthService) ConfirmMFA(ctx context.Context, in services.ConfirmMFAInput) error {
	return m.Called(ctx, in).Error(0)
}

var _ services.AuthService = (*AuthService)(nil)
