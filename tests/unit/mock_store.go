package unit

import (
	"context"
	"github.com/antigravity/reddit-clone-payments/internal/models"
)

type MockStore struct {
	CreateUserFunc               func(ctx context.Context, user *models.User) error
	GetUserByEmailFunc           func(ctx context.Context, email string) (*models.User, error)
	CreateSubscriptionFunc       func(ctx context.Context, sub *models.Subscription) error
	GetSubscriptionsByUserIDFunc func(ctx context.Context, userID int64) ([]*models.Subscription, error)
	CreatePaymentFunc            func(ctx context.Context, payment *models.Payment) error
}

func (m *MockStore) CreateUser(ctx context.Context, user *models.User) error {
	return m.CreateUserFunc(ctx, user)
}

func (m *MockStore) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	return m.GetUserByEmailFunc(ctx, email)
}

func (m *MockStore) CreateSubscription(ctx context.Context, sub *models.Subscription) error {
	return m.CreateSubscriptionFunc(ctx, sub)
}

func (m *MockStore) GetSubscriptionsByUserID(ctx context.Context, userID int64) ([]*models.Subscription, error) {
	return m.GetSubscriptionsByUserIDFunc(ctx, userID)
}

func (m *MockStore) CreatePayment(ctx context.Context, payment *models.Payment) error {
	return m.CreatePaymentFunc(ctx, payment)
}
