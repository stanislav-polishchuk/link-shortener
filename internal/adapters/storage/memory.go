package storage

import (
	"context"
	"errors"
	"sync"

	"bitly-lite/internal/core/domain"
)

type InMemoryLinkRepository struct {
	mu    sync.RWMutex
	links map[string]*domain.Link
	stats map[string]int64
}

func NewInMemoryLinkRepository() *InMemoryLinkRepository {
	return &InMemoryLinkRepository{
		links: make(map[string]*domain.Link),
		stats: make(map[string]int64),
	}
}

func (r *InMemoryLinkRepository) Save(ctx context.Context, link *domain.Link) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.links[link.ShortCode]; exists {
		return errors.New("short code already exists")
	}

	r.links[link.ShortCode] = link
	r.stats[link.ShortCode] = 0
	return nil
}

func (r *InMemoryLinkRepository) FindByCode(ctx context.Context, code string) (*domain.Link, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	link, exists := r.links[code]
	if !exists {
		return nil, errors.New("link not found")
	}
	return link, nil
}

func (r *InMemoryLinkRepository) IncrementStats(ctx context.Context, code string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.links[code]; !exists {
		return errors.New("link not found")
	}

	r.stats[code]++
	return nil
}

func (r *InMemoryLinkRepository) GetStats(ctx context.Context, code string) (*domain.LinkStats, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if _, exists := r.links[code]; !exists {
		return nil, errors.New("link not found")
	}

	return &domain.LinkStats{
		ShortCode: code,
		Clicks:    r.stats[code],
	}, nil
}
