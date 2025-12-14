package http_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	adapterHttp "bitly-lite/internal/adapters/http"
	"bitly-lite/internal/adapters/storage"
	"bitly-lite/internal/core/services"
	"bitly-lite/internal/pkg/snowflake"
)

func TestHandler_Shorten(t *testing.T) {
	repo := storage.NewInMemoryLinkRepository()
	analytics := services.NewSimpleAnalyticsService(repo)
	node, _ := snowflake.NewNode(1)
	service := services.NewShortenerService(repo, analytics, node)
	handler := adapterHttp.NewHandler(service, "http://localhost:8080")

	reqBody := `{"url": "https://google.com"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/shorten", strings.NewReader(reqBody))
	w := httptest.NewRecorder()

	handler.Shorten(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}

	var body map[string]string
	json.NewDecoder(resp.Body).Decode(&body)

	if body["short_code"] == "" {
		t.Error("expected short_code in response")
	}
}

func TestHandler_Redirect(t *testing.T) {
	repo := storage.NewInMemoryLinkRepository()
	analytics := services.NewSimpleAnalyticsService(repo)
	node, _ := snowflake.NewNode(1)
	service := services.NewShortenerService(repo, analytics, node)
	handler := adapterHttp.NewHandler(service, "http://localhost:8080")

	// Setup: Create a link first
	ctx := context.Background() // Fix: import context
	link, _ := service.Shorten(ctx, "https://google.com")

	req := httptest.NewRequest(http.MethodGet, "/"+link.ShortCode, nil)
	req.SetPathValue("short_code", link.ShortCode) // Simulate router param
	w := httptest.NewRecorder()

	handler.Redirect(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusFound {
		t.Errorf("expected status 302, got %d", resp.StatusCode)
	}

	loc := resp.Header.Get("Location")
	if loc != "https://google.com" {
		t.Errorf("expected location https://google.com, got %s", loc)
	}
}
