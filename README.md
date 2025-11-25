# Reddit Clone Payment Service

A Go-based microservice for managing user subscriptions and payments for a Reddit clone.

## Features
- **Authentication**: JWT-based auth and Google OAuth2.
- **Subscriptions**: Manage user subscriptions to subreddits.
- **Payments**: Mock payment processing.
- **Database**: MySQL storage.

## Project Structure
- `cmd/api`: Application entry point.
- `internal/`: Core application logic (auth, service, store, handler).
- `migrations/`: SQL migration files.
- `tests/`: Unit, integration, and functional tests.

## Getting Started

### Prerequisites
- Go 1.23+
- Docker & Docker Compose
- Make

### Running Locally
1. **Start Infrastructure**:
   ```bash
   make docker-run
   ```
   This starts the MySQL database and the API service.

2. **Run Tests**:
   ```bash
   make test
   ```

### Configuration
Environment variables are defined in `.env`.

## API Endpoints
- `POST /auth/register`: Register a new user.
- `POST /auth/login`: Login and get JWT.
- `GET /auth/google/login`: Start Google OAuth flow.
- `POST /api/subscriptions`: Create a subscription.
- `GET /api/subscriptions`: List subscriptions.
- `POST /api/payments`: Process a payment.
