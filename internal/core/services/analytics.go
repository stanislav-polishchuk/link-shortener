package services

import (
	"context"
	"log"

	"bitly-lite/internal/core/domain"
	"bitly-lite/internal/core/ports"
)

type SimpleAnalyticsService struct {
	repo ports.LinkRepository
}

func NewSimpleAnalyticsService(repo ports.LinkRepository) *SimpleAnalyticsService {
	return &SimpleAnalyticsService{
		repo: repo,
	}
}

func (s *SimpleAnalyticsService) TrackClick(event domain.ClickEvent) {
	// In a real system, this would push to Kafka/SQS.
	// Here we just log it and update the stats in the repo directly.
	
	log.Printf("Analytics Event: Link %s clicked from IP %s at %s", event.ShortCode, event.IP, event.Timestamp)

	// We use a background context because the original request context might be cancelled
	ctx := context.Background()
	if err := s.repo.IncrementStats(ctx, event.ShortCode); err != nil {
		log.Printf("Failed to update stats for %s: %v", event.ShortCode, err)
	}
}
