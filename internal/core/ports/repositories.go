package ports

import (
	"context"
	"bitly-lite/internal/core/domain"
)

// LinkRepository defines the interface for link storage.
type LinkRepository interface {
	Save(ctx context.Context, link *domain.Link) error
	FindByCode(ctx context.Context, code string) (*domain.Link, error)
	IncrementStats(ctx context.Context, code string) error
	GetStats(ctx context.Context, code string) (*domain.LinkStats, error)
}

// AnalyticsService defines the interface for processing analytics.
type AnalyticsService interface {
	TrackClick(event domain.ClickEvent)
}
