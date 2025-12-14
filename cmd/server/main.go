package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/joho/godotenv"

	adapterHttp "bitly-lite/internal/adapters/http"
	"bitly-lite/internal/adapters/storage"
	"bitly-lite/internal/core/services"
	"bitly-lite/internal/pkg/snowflake"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using defaults/environment variables")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	baseURL := os.Getenv("BASE_URL")
	if baseURL == "" {
		baseURL = fmt.Sprintf("http://localhost:%s", port)
	}

	nodeIDStr := os.Getenv("SNOWFLAKE_NODE_ID")
	nodeID := int64(1) // Default
	if nodeIDStr != "" {
		var err error
		nodeID, err = strconv.ParseInt(nodeIDStr, 10, 64)
		if err != nil {
			log.Fatalf("Invalid SNOWFLAKE_NODE_ID: %v", err)
		}
	}

	// 1. Initialize Adapters
	repo := storage.NewInMemoryLinkRepository()

	// 2. Initialize Services (Ports)
	analyticsService := services.NewSimpleAnalyticsService(repo)

	node, err := snowflake.NewNode(nodeID)
	if err != nil {
		log.Fatalf("Failed to initialize snowflake node: %v", err)
	}

	shortenerService := services.NewShortenerService(repo, analyticsService, node)

	// 3. Initialize HTTP Handlers
	handler := adapterHttp.NewHandler(shortenerService, baseURL)

	// 4. Setup Router
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/shorten", handler.Shorten)
	mux.HandleFunc("GET /api/v1/stats/{short_code}", handler.GetStats)
	mux.HandleFunc("GET /{short_code}", handler.Redirect)

	// 5. Start Server
	log.Printf("Starting server on port %s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
