package repository

import (
	"context"
	"time"

	lru "github.com/hashicorp/golang-lru/v2/expirable"
	"github.com/z9905080/go-clean-arch-of-echo-calendar/internal/api/domain/entity"
	"github.com/z9905080/go-clean-arch-of-echo-calendar/internal/api/domain/repository"
)

// cachedEventImpl is a decorator that adds caching to EventRepository
type cachedEventImpl struct {
	repo  repository.EventRepository
	cache *lru.LRU[string, *entity.Event]
}

// NewCachedEventImpl creates a new cached event repository decorator
// size: maximum number of items in cache
// ttl: time to live for each cache entry
func NewCachedEventImpl(repo repository.EventRepository, size int, ttl time.Duration) repository.EventRepository {
	cache := lru.NewLRU[string, *entity.Event](size, nil, ttl)
	return &cachedEventImpl{
		repo:  repo,
		cache: cache,
	}
}

func (r *cachedEventImpl) Create(ctx context.Context, event *entity.Event) error {
	if err := r.repo.Create(ctx, event); err != nil {
		return err
	}

	// Cache the created event
	r.cache.Add(event.ID, event)
	return nil
}

func (r *cachedEventImpl) GetByID(ctx context.Context, id string) (*entity.Event, error) {
	// Try to get from cache first
	if event, ok := r.cache.Get(id); ok {
		return event, nil
	}

	// Cache miss, get from repository
	event, err := r.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Store in cache
	r.cache.Add(id, event)
	return event, nil
}

func (r *cachedEventImpl) List(ctx context.Context) ([]*entity.Event, error) {
	// For list operations, we don't cache the entire list
	// but we do cache individual items
	events, err := r.repo.List(ctx)
	if err != nil {
		return nil, err
	}

	// Cache individual events
	for _, event := range events {
		r.cache.Add(event.ID, event)
	}

	return events, nil
}

func (r *cachedEventImpl) Update(ctx context.Context, event *entity.Event) error {
	if err := r.repo.Update(ctx, event); err != nil {
		return err
	}

	// Invalidate cache for this event
	r.cache.Remove(event.ID)
	return nil
}

func (r *cachedEventImpl) Delete(ctx context.Context, id string) error {
	if err := r.repo.Delete(ctx, id); err != nil {
		return err
	}

	// Invalidate cache for this event
	r.cache.Remove(id)
	return nil
}
