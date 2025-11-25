package functional

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"
)

func TestHealthCheck(t *testing.T) {
	resp, err := http.Get("http://localhost:8080/health")
	if err != nil {
		t.Skip("Skipping functional test: server not running")
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}
}

func TestRegisterAndLogin(t *testing.T) {
	// This test assumes the server is running and DB is clean-ish
	// In a real CI, we'd spin up the stack first.

	// Register
	registerPayload := map[string]string{
		"email":    "func_test@example.com",
		"password": "password123",
	}
	body, _ := json.Marshal(registerPayload)
	resp, err := http.Post("http://localhost:8080/auth/register", "application/json", bytes.NewBuffer(body))
	if err != nil {
		t.Skip("Skipping functional test: server not running")
	}
	defer resp.Body.Close()

	// It might be 201 or 500 if exists.
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusInternalServerError {
		t.Logf("Register status: %d", resp.StatusCode)
	}

	// Login
	loginPayload := map[string]string{
		"email":    "func_test@example.com",
		"password": "password123",
	}
	body, _ = json.Marshal(loginPayload)
	resp, err = http.Post("http://localhost:8080/auth/login", "application/json", bytes.NewBuffer(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Login failed, status: %d", resp.StatusCode)
	}
}
