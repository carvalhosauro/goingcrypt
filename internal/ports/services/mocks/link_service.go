package mocks

import (
	"context"

	"github.com/carvalhosauro/goingcrypt/internal/ports/services"
	"github.com/stretchr/testify/mock"
)

type LinkService struct {
	mock.Mock
}

func (m *LinkService) CreateLink(ctx context.Context, in services.CreateLinkInput) (services.CreateLinkOutput, error) {
	args := m.Called(ctx, in)
	return args.Get(0).(services.CreateLinkOutput), args.Error(1)
}

func (m *LinkService) AccessLink(ctx context.Context, in services.AccessLinkInput) (services.AccessLinkOutput, error) {
	args := m.Called(ctx, in)
	return args.Get(0).(services.AccessLinkOutput), args.Error(1)
}

func (m *LinkService) DeleteLink(ctx context.Context, in services.DeleteLinkInput) error {
	return m.Called(ctx, in).Error(0)
}

var _ services.LinkService = (*LinkService)(nil)
