package main

import (
	"log"
	"math/rand"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strconv"
)

var (
	monolithURL          string
	moviesSvcURL         string
	eventsSvcURL         string
	moviesMigrationPct   int
	gradualMigration     bool
)

func main() {
	monolithURL = getEnv("MONOLITH_URL", "http://monolith:8080")
	moviesSvcURL = getEnv("MOVIES_SERVICE_URL", "http://movies-service:8081")
	eventsSvcURL = getEnv("EVENTS_SERVICE_URL", "http://events-service:8082")
	moviesMigrationPct = getEnvInt("MOVIES_MIGRATION_PERCENT", 0)
	gradualMigration = getEnv("GRADUAL_MIGRATION", "false") == "true"

	// Health check
	http.HandleFunc("/health", healthHandler)

	// Movies — маршрутизация между монолитом и микросервисом
	http.HandleFunc("/api/movies", moviesHandler)
	http.HandleFunc("/api/movies/", moviesHandler)

	// Users, Payments, Subscriptions — всегда в монолит
	http.HandleFunc("/api/users", proxyTo(monolithURL))
	http.HandleFunc("/api/users/", proxyTo(monolithURL))
	http.HandleFunc("/api/payments", proxyTo(monolithURL))
	http.HandleFunc("/api/payments/", proxyTo(monolithURL))
	http.HandleFunc("/api/subscriptions", proxyTo(monolithURL))
	http.HandleFunc("/api/subscriptions/", proxyTo(monolithURL))

	// Events — всегда в events-service
	http.HandleFunc("/api/events", proxyTo(eventsSvcURL))
	http.HandleFunc("/api/events/", proxyTo(eventsSvcURL))

	port := getEnv("PORT", "8000")
	log.Printf("Proxy Service started on port %s", port)
	log.Printf("Monolith: %s", monolithURL)
	log.Printf("Movies Service: %s", moviesSvcURL)
	log.Printf("Events Service: %s", eventsSvcURL)
	log.Printf("Gradual Migration: %v", gradualMigration)
	log.Printf("Movies Migration: %d%%", moviesMigrationPct)

	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Strangler Fig Proxy is healthy"))
}

func moviesHandler(w http.ResponseWriter, r *http.Request) {
	targetURL := monolithURL

	if gradualMigration && shouldRouteToMoviesService() {
		targetURL = moviesSvcURL
		log.Printf("→ Movies Service (migration: %d%%)", moviesMigrationPct)
	} else {
		log.Printf("→ Monolith (migration: %d%%)", moviesMigrationPct)
	}

	proxyTo(targetURL)(w, r)
}

func shouldRouteToMoviesService() bool {
	if moviesMigrationPct <= 0 {
		return false
	}
	if moviesMigrationPct >= 100 {
		return true
	}
	return rand.Intn(100) < moviesMigrationPct
}

func proxyTo(targetURL string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		target, err := url.Parse(targetURL)
		if err != nil {
			http.Error(w, `{"error":"Invalid target URL"}`, http.StatusInternalServerError)
			return
		}

		proxy := httputil.NewSingleHostReverseProxy(target)

		proxy.ErrorHandler = func(w http.ResponseWriter, req *http.Request, err error) {
			log.Printf("Proxy error: %v", err)
			http.Error(w, `{"error":"Service unavailable"}`, http.StatusBadGateway)
		}

		log.Printf("%s %s → %s%s", r.Method, r.URL.Path, targetURL, r.URL.Path)
		proxy.ServeHTTP(w, r)
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
