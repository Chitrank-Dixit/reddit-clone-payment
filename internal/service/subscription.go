package service

import (
	"context"
	"time"

	"github.com/antigravity/reddit-clone-payments/internal/models"
	"github.com/antigravity/reddit-clone-payments/internal/store"
)

type SubscriptionService struct {
	store store.Store
}

func NewSubscriptionService(store store.Store) *SubscriptionService {
	return &SubscriptionService{store: store}
}

func (s *SubscriptionService) CreateSubscription(ctx context.Context, userID int64, subreddit string) (*models.Subscription, error) {
	sub := &models.Subscription{
		UserID:    userID,
		Subreddit: subreddit,
		Status:    "active",
		ExpiresAt: time.Now().Add(30 * 24 * time.Hour), // 30 days
	}

	if err := s.store.CreateSubscription(ctx, sub); err != nil {
		return nil, err
	}

	return sub, nil
}

func (s *SubscriptionService) GetUserSubscriptions(ctx context.Context, userID int64) ([]*models.Subscription, error) {
	return s.store.GetSubscriptionsByUserID(ctx, userID)
}
