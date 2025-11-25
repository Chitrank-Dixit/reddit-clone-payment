package store

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/antigravity/reddit-clone-payments/internal/config"
	"github.com/antigravity/reddit-clone-payments/internal/models"
	_ "github.com/go-sql-driver/mysql"
)

type Store interface {
	CreateUser(ctx context.Context, user *models.User) error
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	CreateSubscription(ctx context.Context, sub *models.Subscription) error
	GetSubscriptionsByUserID(ctx context.Context, userID int64) ([]*models.Subscription, error)
	CreatePayment(ctx context.Context, payment *models.Payment) error
}

type MySQLStore struct {
	db *sql.DB
}

func NewMySQLStore(cfg *config.Config) (*MySQLStore, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	return &MySQLStore{db: db}, nil
}

func (s *MySQLStore) CreateUser(ctx context.Context, user *models.User) error {
	query := `INSERT INTO users (email, password_hash, provider, provider_id, created_at) VALUES (?, ?, ?, ?, ?)`
	result, err := s.db.ExecContext(ctx, query, user.Email, user.PasswordHash, user.Provider, user.ProviderID, user.CreatedAt)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	user.ID = id
	return nil
}

func (s *MySQLStore) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	query := `SELECT id, email, password_hash, provider, provider_id, created_at FROM users WHERE email = ?`
	row := s.db.QueryRowContext(ctx, query, email)
	user := &models.User{}
	err := row.Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Provider, &user.ProviderID, &user.CreatedAt)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (s *MySQLStore) CreateSubscription(ctx context.Context, sub *models.Subscription) error {
	query := `INSERT INTO subscriptions (user_id, subreddit, status, expires_at) VALUES (?, ?, ?, ?)`
	result, err := s.db.ExecContext(ctx, query, sub.UserID, sub.Subreddit, sub.Status, sub.ExpiresAt)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	sub.ID = id
	return nil
}

func (s *MySQLStore) GetSubscriptionsByUserID(ctx context.Context, userID int64) ([]*models.Subscription, error) {
	query := `SELECT id, user_id, subreddit, status, expires_at FROM subscriptions WHERE user_id = ?`
	rows, err := s.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subs []*models.Subscription
	for rows.Next() {
		sub := &models.Subscription{}
		if err := rows.Scan(&sub.ID, &sub.UserID, &sub.Subreddit, &sub.Status, &sub.ExpiresAt); err != nil {
			return nil, err
		}
		subs = append(subs, sub)
	}
	return subs, nil
}

func (s *MySQLStore) CreatePayment(ctx context.Context, payment *models.Payment) error {
	query := `INSERT INTO payments (user_id, subscription_id, amount, currency, status, transaction_id, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)`
	result, err := s.db.ExecContext(ctx, query, payment.UserID, payment.SubscriptionID, payment.Amount, payment.Currency, payment.Status, payment.TransactionID, payment.CreatedAt)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	payment.ID = id
	return nil
}
