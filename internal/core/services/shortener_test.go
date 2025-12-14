package services_test

import (
	"context"
	"testing"

	"bitly-lite/internal/adapters/storage"
	"bitly-lite/internal/core/services"
	"bitly-lite/internal/pkg/snowflake"
)

func TestShortenerService_Shorten(t *testing.T) {
	repo := storage.NewInMemoryLinkRepository()
	analytics := services.NewSimpleAnalyticsService(repo)
	node, _ := snowflake.NewNode(1)
	service := services.NewShortenerService(repo, analytics, node)

	ctx := context.Background()
	originalURL := "https://example.com"

	link, err := service.Shorten(ctx, originalURL)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if link.ShortCode == "" {
		t.Error("expected short code to be generated")
	}

	if link.OriginalURL != originalURL {
		t.Errorf("expected original URL %s, got %s", originalURL, link.OriginalURL)
	}
}

func TestShortenerService_Resolve(t *testing.T) {
	repo := storage.NewInMemoryLinkRepository()
	analytics := services.NewSimpleAnalyticsService(repo)
	node, _ := snowflake.NewNode(1)
	service := services.NewShortenerService(repo, analytics, node)

	ctx := context.Background()
	originalURL := "https://example.com"

	link, _ := service.Shorten(ctx, originalURL)

	resolvedURL, err := service.Resolve(ctx, link.ShortCode, "test-agent", "127.0.0.1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if resolvedURL != originalURL {
		t.Errorf("expected %s, got %s", originalURL, resolvedURL)
	}
}
