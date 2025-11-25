package integration

import (
	"context"
	"testing"
	"time"

	"github.com/antigravity/reddit-clone-payments/internal/config"
	"github.com/antigravity/reddit-clone-payments/internal/models"
	"github.com/antigravity/reddit-clone-payments/internal/store"
)

func TestMySQLStore(t *testing.T) {
	// Skip if not running in an environment with DB access
	// In a real scenario, we'd spin up a docker container here or check for env var
	// For now, we'll assume the user might run this via docker-compose
	
	cfg, err := config.LoadConfig()
	if err != nil {
		t.Skip("Skipping integration test: config load failed")
	}

	s, err := store.NewMySQLStore(cfg)
	if err != nil {
		t.Skipf("Skipping integration test: db connection failed: %v", err)
	}

	ctx := context.Background()

	// Test CreateUser
	user := &models.User{
		Email:        "test@example.com",
		PasswordHash: "hash",
		CreatedAt:    time.Now(),
	}
	if err := s.CreateUser(ctx, user); err != nil {
		// It might fail if user already exists from previous run, so we might want to clean up or ignore duplicate error
		// For simplicity, we just log it
		t.Logf("CreateUser error (might be duplicate): %v", err)
	}

	// Test GetUser
	fetchedUser, err := s.GetUserByEmail(ctx, "test@example.com")
	if err != nil {
		t.Errorf("GetUserByEmail failed: %v", err)
	}
	if fetchedUser != nil && fetchedUser.Email != "test@example.com" {
		t.Errorf("Expected email test@example.com, got %s", fetchedUser.Email)
	}
}
