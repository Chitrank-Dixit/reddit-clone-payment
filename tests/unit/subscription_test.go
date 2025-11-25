package unit

import (
	"context"
	"testing"

	"github.com/antigravity/reddit-clone-payments/internal/models"
	"github.com/antigravity/reddit-clone-payments/internal/service"
)

func TestCreateSubscription(t *testing.T) {
	mockStore := &MockStore{
		CreateSubscriptionFunc: func(ctx context.Context, sub *models.Subscription) error {
			sub.ID = 1
			return nil
		},
	}

	svc := service.NewSubscriptionService(mockStore)

	sub, err := svc.CreateSubscription(context.Background(), 1, "golang")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if sub.ID != 1 {
		t.Errorf("expected ID 1, got %d", sub.ID)
	}
	if sub.Status != "active" {
		t.Errorf("expected status active, got %s", sub.Status)
	}
}
