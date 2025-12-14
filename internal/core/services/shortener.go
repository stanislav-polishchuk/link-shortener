package services

import (
	"context"
	"time"

	"bitly-lite/internal/core/domain"
	"bitly-lite/internal/core/ports"
	"bitly-lite/internal/pkg/base62"
	"bitly-lite/internal/pkg/snowflake"
)

type ShortenerService struct {
	repo          ports.LinkRepository
	analytics     ports.AnalyticsService
	snowflakeNode *snowflake.Node
}

func NewShortenerService(repo ports.LinkRepository, analytics ports.AnalyticsService, node *snowflake.Node) *ShortenerService {
	return &ShortenerService{
		repo:          repo,
		analytics:     analytics,
		snowflakeNode: node,
	}
}

func (s *ShortenerService) Shorten(ctx context.Context, originalURL string) (*domain.Link, error) {
	id := s.snowflakeNode.Generate()
	shortCode := base62.Encode(id)

	link := &domain.Link{
		ID:          id,
		OriginalURL: originalURL,
		ShortCode:   shortCode,
		CreatedAt:   time.Now(),
	}

	if err := s.repo.Save(ctx, link); err != nil {
		return nil, err
	}

	return link, nil
}

func (s *ShortenerService) Resolve(ctx context.Context, shortCode string, userAgent, ip string) (string, error) {
	link, err := s.repo.FindByCode(ctx, shortCode)
	if err != nil {
		return "", err
	}

	// Async analytics
	go func() {
		s.analytics.TrackClick(domain.ClickEvent{
			ShortCode: shortCode,
			Timestamp: time.Now(),
			UserAgent: userAgent,
			IP:        ip,
		})
	}()

	return link.OriginalURL, nil
}

func (s *ShortenerService) GetStats(ctx context.Context, shortCode string) (*domain.LinkStats, error) {
	return s.repo.GetStats(ctx, shortCode)
}
