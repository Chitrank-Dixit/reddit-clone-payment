package service

import (
	"context"
	"time"

	"github.com/antigravity/reddit-clone-payments/internal/models"
	"github.com/antigravity/reddit-clone-payments/internal/store"
)

type PaymentService struct {
	store store.Store
}

func NewPaymentService(store store.Store) *PaymentService {
	return &PaymentService{store: store}
}

func (s *PaymentService) ProcessPayment(ctx context.Context, userID, subscriptionID int64, amount float64, currency string) (*models.Payment, error) {
	// Mock payment processing
	// In a real app, this would call Stripe/PayPal API

	payment := &models.Payment{
		UserID:         userID,
		SubscriptionID: subscriptionID,
		Amount:         amount,
		Currency:       currency,
		Status:         "completed",
		TransactionID:  "mock_txn_" + time.Now().Format("20060102150405"),
		CreatedAt:      time.Now(),
	}

	if err := s.store.CreatePayment(ctx, payment); err != nil {
		return nil, err
	}

	return payment, nil
}
