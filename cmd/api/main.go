package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/antigravity/reddit-clone-payments/internal/config"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	dbStore, err := store.NewMySQLStore(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Services
	subService := service.NewSubscriptionService(dbStore)
	paymentService := service.NewPaymentService(dbStore)

	// Handlers
	authHandler := handler.NewAuthHandler(dbStore, cfg)
	subHandler := handler.NewSubscriptionHandler(subService)
	paymentHandler := handler.NewPaymentHandler(paymentService)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	r.Route("/auth", func(r chi.Router) {
		authHandler.RegisterRoutes(r)
	})

	r.Route("/api", func(r chi.Router) {
		r.Use(handler.AuthMiddleware(cfg))
		r.Post("/subscriptions", subHandler.Create)
		r.Get("/subscriptions", subHandler.List)
		r.Post("/payments", paymentHandler.Process)
	})

	log.Printf("Starting server on port %s", cfg.Port)
	if err := http.ListenAndServe(fmt.Sprintf(":%s", cfg.Port), r); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
